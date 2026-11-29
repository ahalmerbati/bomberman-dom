package game

import "math"

func (g *Game) findPlayer(id string) *Player {
	for _, p := range g.players {
		if p.id == id {
			return p
		}
	}
	return nil
}

func (g *Game) canMoveTo(x, y float64) bool {
	left := int(x)
	right := int(x + 1 - 0.001)
	top := int(y)
	bottom := int(y + 1 - 0.001)
	if g.grid[top][left] != 0 || g.grid[top][right] != 0 || g.grid[bottom][right] != 0 || g.grid[bottom][left] != 0 {
		return false
	}

	return true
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
			x:       bx,
			y:       by,
			ownerId: player.id,
			fuse:    3,
		}
		g.bombs = append(g.bombs, bomb)
	}
}
