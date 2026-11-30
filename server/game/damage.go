package game

import (
	"bomberman-dom/model"
	"math"
)

func (g *Game) inFlame(p *Player) bool {
	px := int(math.Round(p.x))
	py := int(math.Round(p.y))

	for _, e := range g.explosions {
		if e.x == px && e.y == py {
			return true
		}
	}

	return false
}

func (g *Game) hitPlayer(p *Player) {
	p.lives = p.lives - 1
	g.events = append(g.events, model.Event{
		Type: "life_lost",
		Data: lifeLost{
			ID:        p.id,
			LivesLeft: p.lives,
		},
	})
	if p.lives <= 0 {
		p.alive = false
	} else {
		p.x = p.spawnX
		p.y = p.spawnY
		p.dirX, p.dirY = 0, 0
		p.invincible = 2
	}
}
