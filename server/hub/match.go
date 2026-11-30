package hub

import (
	"log"
	"math"
	"time"

	"bomberman-dom/model"
)

func ceilSeconds(d time.Duration) int {
	if d <= 0 {
		return 0
	}
	return int(math.Ceil(d.Seconds()))
}

func (h *Hub) clockLoop() {
	ticker := time.NewTicker(time.Second / time.Duration(h.cfg.TickRate))
	defer ticker.Stop()
	last := time.Now()
	for {
		select {
		case now := <-ticker.C:
			dt := now.Sub(last).Seconds()
			last = now
			if dt > maxDT {
				dt = maxDT // never let a stall teleport players
			}
			h.onTick(now, dt)
		case <-h.done:
			return
		}
	}
}

func (h *Hub) onTick(now time.Time, dt float64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	switch h.phase {
	case PhaseWaiting, PhaseCountdown:
		h.tickLobbyLocked(now)
	case PhaseGame:
		h.tickGameLocked(dt)
	case PhaseReset:
		if !now.Before(h.resetAt) {
			h.resetLocked()
		}
	}
}

func (h *Hub) tickLobbyLocked(now time.Time) {
	if len(h.players) < minPlayers {
		h.cancelTimerLocked()
		return
	}

	if left := ceilSeconds(h.endsAt.Sub(now)); left != h.lastLeft {
		h.lastLeft = left
		h.broadcastLocked(MsgTimer, TimerMsg{Phase: h.phase.Name(), SecondsLeft: left})
	}
	if now.Before(h.endsAt) {
		return
	}
	if h.phase == PhaseWaiting {
		h.startTimerLocked(PhaseCountdown, h.cfg.CountdownTime)
		return
	}
	h.beginGameLocked()
}

func (h *Hub) beginGameLocked() {
	if h.factory == nil {
		log.Print("cannot start game: no game factory configured")
		h.cancelTimerLocked()
		return
	}
	infos := make([]model.PlayerInfo, 0, len(h.players))
	for _, p := range h.players {
		infos = append(infos, p.PlayerInfo)
	}

	var start GameStartMsg
	ok := h.guard("start", func() {
		h.game = h.factory(infos)
		if h.game == nil {
			return
		}
		start = GameStartMsg{
			TickRate: h.cfg.TickRate,
			TileSize: TileSize,
			Map:      h.game.Map(),
			Players:  h.game.Players(),
		}
	})
	if !ok || h.game == nil {
		log.Print("cannot start game: engine failed to start")
		h.game = nil
		h.cancelTimerLocked()
		return
	}
	h.phase = PhaseGame
	h.endsAt = time.Time{}
	h.seq = 0
	h.metrics = metrics{}

	for _, p := range h.players {
		start.PlayerID = p.ID
		h.sendLocked(p.client, MsgGameStart, start)
	}
}

func (h *Hub) tickGameLocked(dt float64) {
	began := time.Now()

	var events []model.Event
	var snapshot any
	if !h.guard("Tick/State", func() {
		events = h.game.Tick(dt)
		snapshot = h.game.State()
	}) {
		h.abortGameLocked()
		return
	}
	for _, ev := range events {
		if ev.Type != "" {
			h.broadcastLocked(ev.Type, ev.Data)
		}
	}
	h.broadcastStateLocked(snapshot)
	h.recordTickLocked(time.Since(began))
	h.finishIfOverLocked()
}

func (h *Hub) finishIfOverLocked() {
	if h.game == nil || h.phase != PhaseGame {
		return
	}
	var over bool
	var winnerID string
	if !h.guard("Result", func() { over, winnerID = h.game.Result() }) {
		h.abortGameLocked()
		return
	}
	if !over {
		return
	}
	msg := GameOverMsg{}
	if winnerID != "" {
		id := winnerID
		msg.WinnerID = &id
		if nick, ok := h.nicknames[winnerID]; ok { // survives a disconnect
			msg.WinnerNickname = &nick
		}
	}
	h.broadcastLocked(MsgGameOver, msg)
	h.phase = PhaseReset
	h.resetAt = time.Now().Add(h.cfg.ResetDelay)
}

func (h *Hub) resetLocked() {
	h.phase = PhaseIdle
	h.game = nil
	h.endsAt = time.Time{}
	h.resetAt = time.Time{}
	h.players = nil
	h.nicknames = make(map[string]string)
	h.nickKeys = make(map[string]struct{})
	h.chatLog = nil
	for c := range h.clients {
		c.player = nil
	}
}