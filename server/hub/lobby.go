package hub

import (
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"bomberman-dom/errs"
	"bomberman-dom/model"
)

const (
	maxNicknameLen = 15
	maxChatLen     = 300
)

func cleanNickname(raw string) (string, bool) {
	name := strings.TrimSpace(raw)
	n := utf8.RuneCountInString(name)
	if n < 1 || n > maxNicknameLen {
		return "", false
	}
	for _, r := range name {
		if !unicode.IsPrint(r) {
			return "", false
		}
	}
	return name, true
}

func cleanChat(raw string) (string, error) {
	text := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, raw)
	text = strings.TrimSpace(text)
	n := utf8.RuneCountInString(text)
	if n < 1 {
		return "", errs.ChatEmpty
	}
	if n > maxChatLen {
		return "", errs.ChatTooLong
	}
	return text, nil
}

func nicknameKey(nickname string) string {
	return strings.ToLower(nickname)
}

func (h *Hub) join(c *client, rawNickname string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	p, err := h.admitLocked(c, rawNickname)
	if err != nil {
		h.sendLocked(c, MsgJoinError, JoinErrorMsg{Reason: errs.Reason(err)})
		return
	}

	h.sendLocked(c, MsgJoinOK, JoinOKMsg{PlayerID: p.ID})
	for _, line := range h.chatLog { // replay recent chat to the newcomer
		h.sendLocked(c, "chat", line)
	}
	h.broadcastLobbyLocked()

	if h.phase == PhaseIdle && len(h.players) >= minPlayers {
		h.startTimerLocked(PhaseWaiting, h.cfg.WaitTime)
	}
	if h.phase == PhaseWaiting && len(h.players) == maxPlayers {
		h.startTimerLocked(PhaseCountdown, h.cfg.CountdownTime)
	}
}

// admitLocked checks every join rule and, if they all pass, registers the
// player. It returns one of the errs sentinels when the join is refused.
func (h *Hub) admitLocked(c *client, rawNickname string) (*player, error) {
	nickname, ok := cleanNickname(rawNickname)
	switch {
	case c.player != nil:
		return nil, errs.AlreadyJoined
	case !ok:
		return nil, errs.NicknameInvalid
	case h.phase == PhaseGame || h.phase == PhaseReset:
		return nil, errs.GameInProgress
	case len(h.players) >= maxPlayers:
		return nil, errs.RoomFull
	}
	key := nicknameKey(nickname)
	if _, taken := h.nickKeys[key]; taken {
		return nil, errs.NicknameTaken
	}

	h.nextID++
	p := &player{
		PlayerInfo: model.PlayerInfo{ID: "p" + strconv.FormatUint(h.nextID, 10), Nickname: nickname},
		client:     c,
	}
	h.players = append(h.players, p)
	h.nicknames[p.ID] = p.Nickname
	h.nickKeys[key] = struct{}{}
	c.player = p
	return p, nil
}

func (h *Hub) chat(c *client, raw string) {
	text, err := cleanChat(raw)

	h.mu.Lock()
	defer h.mu.Unlock()
	if c.player == nil {
		h.sendLocked(c, MsgChatError, ChatErrorMsg{Reason: errs.ReasonNotJoined})
		return
	}
	if err != nil {
		h.sendLocked(c, MsgChatError, ChatErrorMsg{Reason: errs.Reason(err)})
		return
	}
	line := ChatMsg{From: c.player.Nickname, Text: text}
	h.chatLog = append(h.chatLog, line)
	if len(h.chatLog) > chatHistory {
		h.chatLog = h.chatLog[len(h.chatLog)-chatHistory:]
	}
	h.broadcastLocked("chat", line)
}

func (h *Hub) input(c *client, action string) {
	switch action {
	case ActionUp, ActionDown, ActionLeft, ActionRight, ActionStop, ActionBomb:
	default:
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if c.player != nil && h.phase == PhaseGame && h.game != nil {
		id := c.player.ID
		if !h.guard("HandleInput", func() { h.game.HandleInput(id, action) }) {
			h.abortGameLocked()
		}
	}
}

func (h *Hub) disconnect(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, open := h.clients[c]; !open {
		return
	}
	delete(h.clients, c)
	close(c.send) // makes writePump send a close frame and exit

	p := c.player
	c.player = nil
	if p == nil {
		return
	}
	delete(h.nickKeys, nicknameKey(p.Nickname)) // the name is free again
	for i, existing := range h.players {
		if existing == p {
			h.players = append(h.players[:i], h.players[i+1:]...)
			break
		}
	}

	switch h.phase {
	case PhaseGame:
		if h.game != nil && !h.guard("RemovePlayer", func() { h.game.RemovePlayer(p.ID) }) { // disconnect counts as dead
			h.abortGameLocked()
			return
		}
		if len(h.players) == 0 {
			h.resetLocked() // nobody left to play or watch
			return
		}
		h.finishIfOverLocked()
	case PhaseReset:
		// The room resets on its own timer.
	default:
		h.broadcastLobbyLocked()
		if len(h.players) < minPlayers && (h.phase == PhaseWaiting || h.phase == PhaseCountdown) {
			h.cancelTimerLocked()
		}
	}
}

// startTimerLocked begins a lobby timer and announces it immediately.
func (h *Hub) startTimerLocked(phase Phase, d time.Duration) {
	h.phase = phase
	h.endsAt = time.Now().Add(d)
	h.lastLeft = ceilSeconds(d)
	h.broadcastLocked(MsgTimer, TimerMsg{Phase: phase.Name(), SecondsLeft: h.lastLeft})
}

func (h *Hub) cancelTimerLocked() {
	h.phase = PhaseIdle
	h.endsAt = time.Time{}
	h.broadcastLocked(MsgTimer, TimerMsg{Phase: "cancelled", SecondsLeft: 0})
}