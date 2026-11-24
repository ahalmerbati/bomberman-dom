package model

type PlayerInfo struct {
	ID       string `json:"id"`
	Nickname string `json:"nickname"`
}

type StartPlayer struct {
	PlayerInfo
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Lives int     `json:"lives"`
}

type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}