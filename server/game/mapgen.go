package game

import "math/rand/v2"

func generateMap() [][]int {
	grid := make([][]int, rows)

	for y := range grid {
		grid[y] = make([]int, cols)
		for x := range grid[y] {
			border := x == 0 || x == cols-1 || y == 0 || y == rows-1
			pillar := x%2 == 0 && y%2 == 0

			switch {
			case border || pillar:
				grid[y][x] = 1 // wall
			case isSafeTile(x, y):
				// spawn area, leave it empty
			case rand.Float64() < blockChance:
				grid[y][x] = 2 // block
			}
		}
	}

	return grid
}

// isSafeTile reports whether (x, y) is a spawn tile or right next to one.
func isSafeTile(x, y int) bool {
	for _, s := range spawns {
		dx := x - int(s[0])
		dy := y - int(s[1])
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		if dx+dy <= 1 {
			return true
		}
	}
	return false
}
