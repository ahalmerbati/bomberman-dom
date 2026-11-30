package game

type playerState struct {
	ID         string  `json:"id"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Lives      int     `json:"lives"`
	Alive      bool    `json:"alive"`
	Invincible bool    `json:"invincible"`
	Bombs      int     `json:"bombs"`
	Range      int     `json:"range"`
	Speed      float64 `json:"speed"`
}

type bombState struct {
	X       int    `json:"x"`
	Y       int    `json:"y"`
	OwnerID string `json:"ownerId"`
}

type explosionState struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type stateMsg struct {
	Players    []playerState    `json:"players"`
	Bombs      []bombState      `json:"bombs"`
	Explosions []explosionState `json:"explosions"`
}

type mapUpdate struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	Tile int `json:"tile"`
}

type lifeLost struct {
	ID    string `json:"id"`
	LivesLeft int    `json:"livesLeft"`
}

func (g *Game) State() any {
	msg := stateMsg{
		Players:    []playerState{},
		Bombs:      []bombState{},
		Explosions: []explosionState{},
	}
	for _, p := range g.players {
		player := playerState{
			ID:         p.id,
			X:          p.x,
			Y:          p.y,
			Lives:      p.lives,
			Alive:      p.alive,
			Invincible: p.invincible > 0,
			Bombs:      p.maxBombs,
			Range:      p.flameRange,
			Speed:      p.speed,
		}
		msg.Players = append(msg.Players, player)
	}

	for _, b := range g.bombs {
		bomb := bombState{
			X:       b.x,
			Y:       b.y,
			OwnerID: b.ownerId,
		}
		msg.Bombs = append(msg.Bombs, bomb)
	}

	for _, e := range g.explosions {
		explosion := explosionState{
			X: e.x,
			Y: e.y,
		}
		msg.Explosions = append(msg.Explosions, explosion)
	}

	return msg
}
