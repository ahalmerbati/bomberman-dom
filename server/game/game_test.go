package game

import (
	"math"
	"testing"

	"bomberman-dom/model"
)

// ---------- Helpers for the tests ----------

// newTestGame makes a game with n players and no blocks or power-ups,
// so every test starts from the same, predictable map.
func newTestGame(n int) *Game {
	ids := []string{"p1", "p2", "p3", "p4"}
	var infos []model.PlayerInfo
	for i := 0; i < n; i++ {
		infos = append(infos, model.PlayerInfo{ID: ids[i], Nickname: ids[i]})
	}

	g := New(infos)
	for y := range g.grid {
		for x := range g.grid[y] {
			if g.grid[y][x] != 1 {
				g.grid[y][x] = 0 // keep walls, clear everything else
			}
		}
	}
	return g
}

// tickFor runs the game for the given number of seconds, 30 ticks per second,
// like Marwa's server does.
func tickFor(g *Game, seconds float64) []model.Event {
	var events []model.Event
	dt := 1.0 / 30
	for t := 0.0; t < seconds; t += dt {
		events = append(events, g.Tick(dt)...)
	}
	return events
}

func hasFlameAt(g *Game, x, y int) bool {
	for _, e := range g.explosions {
		if e.x == x && e.y == y {
			return true
		}
	}
	return false
}

func hasEvent(events []model.Event, eventType string) bool {
	for _, e := range events {
		if e.Type == eventType {
			return true
		}
	}
	return false
}

// ---------- Map ----------

func TestMapHasWallsAndPillars(t *testing.T) {
	grid := generateMap()

	if len(grid) != rows || len(grid[0]) != cols {
		t.Fatalf("map should be %dx%d, got %dx%d", cols, rows, len(grid[0]), len(grid))
	}
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			border := x == 0 || x == cols-1 || y == 0 || y == rows-1
			pillar := x%2 == 0 && y%2 == 0
			if (border || pillar) && grid[y][x] != 1 {
				t.Errorf("tile (%d, %d) should be a wall, got %d", x, y, grid[y][x])
			}
		}
	}
}

func TestSpawnsAreAlwaysSafe(t *testing.T) {
	// Blocks are random, so check lots of maps, not just one.
	for i := 0; i < 200; i++ {
		grid := generateMap()
		for _, s := range spawns {
			sx, sy := int(s[0]), int(s[1])
			if grid[sy][sx] != 0 {
				t.Fatalf("spawn (%d, %d) should be empty, got %d", sx, sy, grid[sy][sx])
			}
			for _, d := range dirs {
				nx, ny := sx+d[0], sy+d[1]
				if grid[ny][nx] == 2 {
					t.Fatalf("tile (%d, %d) next to spawn (%d, %d) has a block", nx, ny, sx, sy)
				}
			}
		}
	}
}

// ---------- Movement ----------

func TestPlayerMoves(t *testing.T) {
	g := newTestGame(1)
	p := g.players[0] // starts at (1, 1)

	g.HandleInput("p1", "right")
	tickFor(g, 0.2)

	if p.x <= 1 {
		t.Errorf("player should have moved right, x is still %v", p.x)
	}
	if p.y != 1 {
		t.Errorf("player should stay on row 1, y is %v", p.y)
	}

	g.HandleInput("p1", "stop")
	before := p.x
	tickFor(g, 0.2)
	if p.x != before {
		t.Errorf("player should stop, x went from %v to %v", before, p.x)
	}
}

func TestWallsBlockMovement(t *testing.T) {
	g := newTestGame(1)
	p := g.players[0] // (1, 1), with walls above and to the left

	g.HandleInput("p1", "up")
	tickFor(g, 1)
	if p.y < 1 {
		t.Errorf("player walked into the top wall, y is %v", p.y)
	}

	g.HandleInput("p1", "left")
	tickFor(g, 1)
	if p.x < 1 {
		t.Errorf("player walked into the left wall, x is %v", p.x)
	}
}

func TestBlocksBlockMovement(t *testing.T) {
	g := newTestGame(1)
	p := g.players[0]
	g.grid[1][3] = 2 // block two tiles to the right

	g.HandleInput("p1", "right")
	tickFor(g, 1)

	if p.x > 2+1e-9 {
		t.Errorf("player walked into the block at x=3, x is %v", p.x)
	}
}

func TestCornerSlidingLinesUpThePlayer(t *testing.T) {
	g := newTestGame(1)
	p := g.players[0]
	p.y = 1.05 // slightly off the row, like after stopping near a wall

	g.HandleInput("p1", "right")
	tickFor(g, 0.2)

	if p.y != 1 {
		t.Errorf("player should be pulled back onto row 1, y is %v", p.y)
	}
}

// ---------- Bombs ----------

func TestBombLimit(t *testing.T) {
	g := newTestGame(1)

	g.HandleInput("p1", "bomb")
	g.HandleInput("p1", "right")
	tickFor(g, 0.4)
	g.HandleInput("p1", "bomb") // second bomb, but the limit is 1

	if len(g.bombs) != 1 {
		t.Errorf("player with maxBombs 1 should only have 1 bomb, has %d", len(g.bombs))
	}
}

func TestCanWalkOffOwnBombButNotBack(t *testing.T) {
	g := newTestGame(1)
	p := g.players[0]

	g.HandleInput("p1", "bomb") // bomb at (1, 1), under the player
	g.HandleInput("p1", "right")
	tickFor(g, 0.5)

	if p.x <= 1 {
		t.Fatalf("player should be able to walk off their own bomb, x is %v", p.x)
	}

	g.HandleInput("p1", "left")
	tickFor(g, 0.5)

	if p.x < 2-1e-9 {
		t.Errorf("player walked back onto the bomb, x is %v", p.x)
	}
}

// ---------- Explosions ----------

func TestExplosionShape(t *testing.T) {
	g := newTestGame(0)
	g.grid[1][3] = 2 // block 2 tiles right of the bomb

	g.explode(&Bomb{x: 1, y: 1, flameRange: 3})

	// center, and to the right up to and including the block
	for _, tile := range [][2]int{{1, 1}, {2, 1}, {3, 1}} {
		if !hasFlameAt(g, tile[0], tile[1]) {
			t.Errorf("expected a flame at (%d, %d)", tile[0], tile[1])
		}
	}
	// the block stops the flame
	if hasFlameAt(g, 4, 1) {
		t.Errorf("flame should stop at the block, but reached (4, 1)")
	}
	// walls stop flames: above and left of (1, 1) are border walls
	if hasFlameAt(g, 1, 0) || hasFlameAt(g, 0, 1) {
		t.Errorf("flames should not go into walls")
	}
	// the block is gone (empty or a power-up)
	if g.grid[1][3] == 2 {
		t.Errorf("block at (3, 1) should be destroyed")
	}
	if !hasEvent(g.events, "map_update") {
		t.Errorf("breaking a block should send a map_update")
	}
}

func TestBombExplodesAfterFuse(t *testing.T) {
	g := newTestGame(0)
	g.bombs = append(g.bombs, &Bomb{x: 3, y: 1, fuse: 3, flameRange: 1})

	tickFor(g, 2.9)
	if len(g.bombs) != 1 {
		t.Fatalf("bomb exploded too early")
	}

	tickFor(g, 0.2)
	if len(g.bombs) != 0 {
		t.Errorf("bomb should have exploded after 3s")
	}
}

func TestFlamesDisappear(t *testing.T) {
	g := newTestGame(0)
	g.explode(&Bomb{x: 3, y: 1, flameRange: 1})

	tickFor(g, 0.6)
	if len(g.explosions) != 0 {
		t.Errorf("flames should be gone after 0.5s, %d left", len(g.explosions))
	}
}

func TestChainReaction(t *testing.T) {
	g := newTestGame(0)
	second := &Bomb{x: 3, y: 1, fuse: 3, flameRange: 1}
	g.bombs = append(g.bombs, second)

	g.explode(&Bomb{x: 1, y: 1, flameRange: 2}) // reaches (3, 1)

	if second.fuse != 0 {
		t.Errorf("bomb hit by a flame should go off, fuse is %v", second.fuse)
	}
}

// ---------- Getting hit ----------

func TestPlayerInFlameLosesLifeAndRespawns(t *testing.T) {
	g := newTestGame(1)
	p := g.players[0]
	p.x = 3 // move away from spawn

	g.explosions = append(g.explosions, &Explosion{x: 3, y: 1, timeLeft: 0.5})
	events := g.Tick(1.0 / 30)

	if p.lives != 2 {
		t.Errorf("player should have 2 lives, has %d", p.lives)
	}
	if p.x != p.spawnX || p.y != p.spawnY {
		t.Errorf("player should respawn at (%v, %v), is at (%v, %v)", p.spawnX, p.spawnY, p.x, p.y)
	}
	if p.invincible <= 0 {
		t.Errorf("player should be invincible after respawning")
	}
	if !hasEvent(events, "life_lost") {
		t.Errorf("getting hit should send a life_lost event")
	}
}

func TestInvinciblePlayerIsNotHurt(t *testing.T) {
	g := newTestGame(1)
	p := g.players[0]
	p.invincible = 2

	g.explosions = append(g.explosions, &Explosion{x: 1, y: 1, timeLeft: 0.5})
	g.Tick(1.0 / 30)

	if p.lives != 3 {
		t.Errorf("invincible player should not lose a life, has %d", p.lives)
	}
}

func TestPlayerOutAtZeroLives(t *testing.T) {
	g := newTestGame(1)
	p := g.players[0]
	p.lives = 1

	g.explosions = append(g.explosions, &Explosion{x: 1, y: 1, timeLeft: 0.5})
	g.Tick(1.0 / 30)

	if p.alive {
		t.Errorf("player with 0 lives should be out")
	}
}

// ---------- Power-ups ----------

func TestPowerUpPickup(t *testing.T) {
	g := newTestGame(1)
	p := g.players[0]
	g.grid[1][2] = 3 // bomb power-up
	g.grid[1][3] = 4 // flame power-up
	g.grid[1][4] = 5 // speed power-up

	g.HandleInput("p1", "right")
	tickFor(g, 1.5)

	if p.maxBombs != 2 {
		t.Errorf("maxBombs should be 2, got %d", p.maxBombs)
	}
	if p.flameRange != 2 {
		t.Errorf("flameRange should be 2, got %d", p.flameRange)
	}
	if p.speed != 3.5 {
		t.Errorf("speed should be 3.5, got %v", p.speed)
	}
	for x := 2; x <= 4; x++ {
		if g.grid[1][x] != 0 {
			t.Errorf("power-up at (%d, 1) should be gone after pickup", x)
		}
	}
}

func TestSpeedIsCapped(t *testing.T) {
	g := newTestGame(1)
	p := g.players[0]
	p.speed = 5
	g.grid[1][1] = 5 // speed power-up right under the player

	g.pickUp(p)

	if p.speed > 5 {
		t.Errorf("speed should be capped at 5, got %v", p.speed)
	}
}

func TestFlamesDestroyPowerUps(t *testing.T) {
	g := newTestGame(0)
	g.grid[1][3] = 4

	g.explode(&Bomb{x: 1, y: 1, flameRange: 3})

	if g.grid[1][3] != 0 {
		t.Errorf("power-up hit by a flame should be destroyed")
	}
	if !hasFlameAt(g, 4, 1) {
		t.Errorf("flame should keep going past a power-up")
	}
}

// ---------- Ending ----------

func TestResult(t *testing.T) {
	g := newTestGame(2)

	if over, _ := g.Result(); over {
		t.Fatalf("game with 2 players alive should not be over")
	}

	g.RemovePlayer("p2")
	over, winner := g.Result()
	if !over || winner != "p1" {
		t.Errorf("p1 should win when p2 leaves, got over=%v winner=%q", over, winner)
	}

	g.RemovePlayer("p1")
	over, winner = g.Result()
	if !over || winner != "" {
		t.Errorf("nobody alive should be a draw, got over=%v winner=%q", over, winner)
	}
}

// ---------- Helpers ----------

func TestApproach(t *testing.T) {
	cases := []struct {
		current, target, step, want float64
	}{
		{1.05, 1.0, 0.1, 1.0}, // close enough, snaps
		{1.4, 1.0, 0.1, 1.3},  // moves down toward target
		{1.6, 2.0, 0.1, 1.7},  // moves up toward target
		{1.0, 1.0, 0.1, 1.0},  // already there
	}
	for _, c := range cases {
		got := approach(c.current, c.target, c.step)
		if math.Abs(got-c.want) > 1e-9 {
			t.Errorf("approach(%v, %v, %v) = %v, want %v", c.current, c.target, c.step, got, c.want)
		}
	}
}
