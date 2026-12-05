package game

import (
	"bomberman-dom/model"
	"math"
	"math/rand/v2"
)

func (g *Game) explode(b *Bomb) {
	g.explosions = append(g.explosions, &Explosion{
		x:        b.x,
		y:        b.y,
		timeLeft: 0.5,
	})

	for _, d := range dirs {
		for i := 1; i <= b.flameRange; i++ {
			x := b.x + d[0]*i
			y := b.y + d[1]*i
			tile := g.grid[y][x]
			if tile == 1 {
				break
			}
			explosion := Explosion{
				x:        x,
				y:        y,
				timeLeft: 0.5,
			}
			g.explosions = append(g.explosions, &explosion)
			g.triggerBombAt(x, y)

			if tile >= 3 && tile <= 5 {
				g.grid[y][x] = 0
				g.events = append(g.events, model.Event{
					Type: "map_update",
					Data: mapUpdate{
						X:    x,
						Y:    y,
						Tile: 0,
					},
				})
			}
			if tile == 2 {
				newTile := 0
				if rand.Float64() < powerUpChance {
					newTile = rand.IntN(3) + 3
				}
				g.grid[y][x] = newTile
				g.events = append(g.events, model.Event{
					Type: "map_update",
					Data: mapUpdate{
						X:    x,
						Y:    y,
						Tile: newTile,
					},
				})
				break
			}
		}
	}
}

func (g *Game) placeBomb(player *Player) {
	bx := int(math.Round(player.x))
	by := int(math.Round(player.y))

	placed := 0
	occupied := false
	for _, b := range g.bombs {
		if b.ownerId == player.id {
			placed++
		}
		if b.x == bx && b.y == by {
			occupied = true
		}
	}

	if (placed < player.maxBombs) && !occupied {
		bomb := &Bomb{
			x:          bx,
			y:          by,
			ownerId:    player.id,
			fuse:       3,
			flameRange: player.flameRange,
		}
		g.bombs = append(g.bombs, bomb)
	}
}

func (g *Game) bombBlocks(p *Player, nextX, nextY float64) bool {
	for _, b := range g.bombs {
		if touches(nextX, nextY, b.x, b.y) && !(touches(p.x, p.y, b.x, b.y)) {
			return true
		}
	}
	return false
}

func (g *Game) triggerBombAt(x, y int) {
	for _, b := range g.bombs {
		if b.x == x && b.y == y {
			b.fuse = 0
		}
	}
}

func (g *Game) bombAt(x, y int) bool {
	for _, b := range g.bombs {
		if b.x == x && b.y == y {
			return true
		}
	}
	return false
}
