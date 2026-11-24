package hub

import (
	"encoding/json"

	"bomberman-dom/model"
)

const TileSize = 48

type Phase int

const (
	PhaseIdle      Phase = iota // fewer than 2 players, nothing running
	PhaseWaiting                // 20s timer, waiting for more players
	PhaseCountdown              // 10s timer, game is about to start
	PhaseGame                   // game running
	PhaseReset                  // game over, room resets after a short delay
)

func (p Phase) Name() string {
	switch p {
	case PhaseWaiting:
		return "waiting"
	case PhaseCountdown:
		return "countdown"
	default:
		return "cancelled"
	}
}

// client to server
const (
	MsgJoin  = "join"
	MsgChat  = "chat"
	MsgInput = "input"
)

// server to client.
const (
	MsgJoinOK      = "join_ok"
	MsgJoinError   = "join_error"
	MsgChatError   = "chat_error"
	MsgLobbyUpdate = "lobby_update"
	MsgTimer       = "timer"
	MsgGameStart   = "game_start"
	MsgState       = "state"
	MsgGameOver    = "game_over"
)

// Actions accepted in an "input" message
const (
	ActionUp    = "up"
	ActionDown  = "down"
	ActionLeft  = "left"
	ActionRight = "right"
	ActionStop  = "stop"
	ActionBomb  = "bomb"
)

// wireMessage is what clients send us
type wireMessage struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// envelope is what we send to clients
type envelope struct {
	Type string `json:"type"`
	Data any    `json:"data"`
	Seq  uint64 `json:"seq,omitempty"`
}

// client to server.

type joinPayload struct {
	Nickname string `json:"nickname"`
}

type chatPayload struct {
	Text string `json:"text"`
}

type inputPayload struct {
	Action string `json:"action"`
}

// server to client.

type JoinOKMsg struct {
	PlayerID string `json:"playerId"`
}

type JoinErrorMsg struct {
	Reason string `json:"reason"`
}

type ChatErrorMsg struct {
	Reason string `json:"reason"`
}

type LobbyUpdateMsg struct {
	Players []model.PlayerInfo `json:"players"`
}

type TimerMsg struct {
	Phase       string `json:"phase"`
	SecondsLeft int    `json:"secondsLeft"`
}

type ChatMsg struct {
	From string `json:"from"`
	Text string `json:"text"`
}

type GameStartMsg struct {
	PlayerID string              `json:"playerId"`
	TickRate int                 `json:"tickRate"`
	TileSize int                 `json:"tileSize"`
	Map      [][]int             `json:"map"`
	Players  []model.StartPlayer `json:"players"`
}

type GameOverMsg struct {
	WinnerID       *string `json:"winnerId"`
	WinnerNickname *string `json:"winnerNickname"`
}