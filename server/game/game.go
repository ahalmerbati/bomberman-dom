package game

import (
	"math/rand/v2"

	"bomberman-dom/model"
)

// ---------- Settings ----------

const cols, rows = 15, 13
const blockChance = 0.7

// Spawn corners as (x, y), in join order.
var spawns = [4][2]float64{{1, 1}, {13, 1}, {1, 11}, {13, 11}}

// ---------- Types ----------

type Game struct {
	grid       [][]int
	players    []*Player
	bombs      []*Bomb
	explosions []*Explosion
}

type Player struct {
	// who
	id       string
	nickname string

	// position and movement
	x, y           float64
	dirX, dirY     float64
	spawnX, spawnY float64

	// health
	lives      int
	alive      bool
	invincible float64 // seconds left

	// stats (power-ups change these)
	maxBombs   int
	flameRange int
	speed      float64
}

type Bomb struct {
	x, y    int
	ownerId string
	fuse    float64 // seconds left
}

type Explosion struct {
	x, y     int
	timeLeft float64 // seconds left
}

// ---------- Setup ----------

func New(infos []model.PlayerInfo) *Game {
	game := &Game{
		grid: generateMap(),
	}

	for i, info := range infos {
		player := &Player{
			id:         info.ID,
			nickname:   info.Nickname,
			x:          spawns[i][0],
			y:          spawns[i][1],
			spawnX:     spawns[i][0],
			spawnY:     spawns[i][1],
			lives:      3,
			alive:      true,
			maxBombs:   1,
			flameRange: 1,
			speed:      3,
		}
		game.players = append(game.players, player)
	}

	return game
}

// ---------- Methods the hub calls ----------
func (g *Game) Map() [][]int {
	return g.grid
}

func (g *Game) Players() []model.StartPlayer {
	var result []model.StartPlayer

	for _, p := range g.players {
		player := model.StartPlayer{
			PlayerInfo: model.PlayerInfo{ID: p.id, Nickname: p.nickname},
			X:          p.x,
			Y:          p.y,
			Lives:      p.lives,
		}
		result = append(result, player)
	}

	return result
}

func (g *Game) HandleInput(playerID, action string) {

}

func (g *Game) Tick(dt float64) []model.Event {
	return nil
}

func (g *Game) State() any {
	return nil
}

func (g *Game) RemovePlayer(playerID string) {

}

func (g *Game) Result() (over bool, winnerID string) {
	return
}

// ---------- Map ----------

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
