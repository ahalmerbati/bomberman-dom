package game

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
