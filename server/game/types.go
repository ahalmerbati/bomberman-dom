package game

import "bomberman-dom/model"

// ---------- Settings ----------
const cols, rows = 15, 13
const blockChance = 0.7
const powerUpChance = 0.3

// Spawn corners as (x, y), in join order.
var spawns = [4][2]float64{{1, 1}, {13, 1}, {1, 11}, {13, 11}}

// The 4 directions as (dx, dy): up, down, left, right.
var dirs = [4][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

// ---------- Types ----------
type Game struct {
	grid       [][]int
	players    []*Player
	bombs      []*Bomb
	explosions []*Explosion
	events     []model.Event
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
	x, y       int
	ownerId    string
	fuse       float64 // seconds left
	flameRange int
}

type Explosion struct {
	x, y     int
	timeLeft float64 // seconds left
}
