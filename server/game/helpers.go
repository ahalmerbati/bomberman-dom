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
	if isSolid(g.grid[top][left]) || isSolid(g.grid[top][right]) || isSolid(g.grid[bottom][right]) || isSolid(g.grid[bottom][left]) {
		return false
	}

	return true
}

func touches(x, y float64, tx, ty int) bool {
	left := int(x)
	right := int(x + 1 - 0.001)
	top := int(y)
	bottom := int(y + 1 - 0.001)

	return (left <= tx && tx <= right) && (top <= ty && ty <= bottom)
}

func isSolid(tile int) bool {
	return tile == 1 || tile == 2
}

func approach(current, target, step float64) float64 {
	if step > math.Abs(target-current) {
		return target
	}

	if target > current {
		return current + step
	}

	return current - step
}
