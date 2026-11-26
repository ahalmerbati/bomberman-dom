package game

import (
	"bomberman-dom/model"
	"math/rand/v2"
)

type Player struct {
	id             string
	spawnX, spawnY float64
	flameRange     int
	speed          float64
	nickname       string
	x              float64
	y              float64
	dirX           float64
	dirY           float64
	lives          int
	alive          bool
	invincible     float64
	maxBombs       int
}

type Bomb struct {
	x, y    int
	ownerId string
	fuse    float64
}

type Explosion struct {
	x, y     int
	timeLeft float64
}

type Game struct {
	bombs      []*Bomb
	explosions []*Explosion
	players    []*Player
	grid       [][]int
}

const cols, rows = 15, 13
const blockChance = 0.7

var spawns = [4][2]float64{{1, 1}, {13, 1}, {1, 11}, {13, 11}}

func New(infos []model.PlayerInfo) *Game {
	game := &Game{
		grid: generateMap(),
	}

	for i, info := range infos {
		player := &Player{
			id:         info.ID,
			spawnX:     spawns[i][0],
			spawnY:     spawns[i][1],
			flameRange: 1,
			speed:      3,
			nickname:   info.Nickname,
			x:          spawns[i][0],
			y:          spawns[i][1],
			lives:      3,
			alive:      true,
			maxBombs:   1,
		}
		game.players = append(game.players, player)
	}

	return game
}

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
