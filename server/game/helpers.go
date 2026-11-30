package game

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

func touches(x, y float64, tx, ty int) bool {
	left := int(x)
	right := int(x + 1 - 0.001)
	top := int(y)
	bottom := int(y + 1 - 0.001)

	return (left <= tx && tx <= right) && (top <= ty && ty <= bottom)
}
