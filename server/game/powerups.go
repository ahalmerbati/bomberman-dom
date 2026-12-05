package game

import (
	"bomberman-dom/model"
	"math"
)

func (g *Game) pickUp(p *Player) {
	px := int(math.Round(p.x))
	py := int(math.Round(p.y))

	tile := g.grid[py][px]

	switch tile {
	case 3:
		p.maxBombs = p.maxBombs + 1
	case 4:
		p.flameRange = p.flameRange + 1
	case 5:
		if p.speed <= 4.5 {
			p.speed = p.speed + 0.5
		}
	default:
		return
	}

	g.grid[py][px] = 0
	g.events = append(g.events, model.Event{
		Type: "map_update",
		Data: mapUpdate{
			X:    px,
			Y:    py,
			Tile: 0,
		},
	})
}
