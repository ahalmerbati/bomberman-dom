package game

import (
	"bomberman-dom/model"
	"math"
)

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
	player := g.findPlayer(playerID)
	if player != nil && player.alive {
		switch action {
		case "up":
			player.dirX, player.dirY = 0, -1
		case "down":
			player.dirX, player.dirY = 0, 1
		case "left":
			player.dirX, player.dirY = -1, 0
		case "right":
			player.dirX, player.dirY = 1, 0
		case "stop":
			player.dirX, player.dirY = 0, 0
		case "bomb":
			g.placeBomb(player)
		}
	}
}

func (g *Game) Tick(dt float64) []model.Event {
	g.events = nil
	for _, p := range g.players {
		if !p.alive {
			continue
		}
		if p.dirX != 0 {
			p.y = approach(p.y, math.Round(p.y), p.speed*dt)
		}
		if p.dirY != 0 {
			p.x = approach(p.x, math.Round(p.x), p.speed*dt)
		}
		
		nextY := p.y + (p.dirY * p.speed * dt)
		nextX := p.x + (p.dirX * p.speed * dt)

		if g.canMoveTo(nextX, nextY) && !g.bombBlocks(p, nextX, nextY) {
			p.y, p.x = nextY, nextX
		}
		g.pickUp(p)
	}

	flames := []*Explosion{}
	for _, e := range g.explosions {
		e.timeLeft = e.timeLeft - dt
		if e.timeLeft > 0 {
			flames = append(flames, e)
		}
	}
	g.explosions = flames

	remaining := []*Bomb{}
	for _, b := range g.bombs {
		b.fuse = b.fuse - dt
		if b.fuse <= 0 {
			g.explode(b)
		} else {
			remaining = append(remaining, b)
		}
	}
	g.bombs = remaining

	for _, p := range g.players {
		if !p.alive {
			continue
		}
		if p.invincible > 0 {
			p.invincible -= dt
			continue
		}
		if g.inFlame(p) {
			g.hitPlayer(p)
		}
	}

	return g.events
}

func (g *Game) RemovePlayer(playerID string) {
	player := g.findPlayer(playerID)
	if player != nil {
		player.alive = false
	}
}

func (g *Game) Result() (over bool, winnerID string) {
	counter := 0
	id := ""

	for _, p := range g.players {
		if p.alive {
			counter++
			id = p.id
		}
	}

	switch counter {
	case 1:
		return true, id
	case 0:
		return true, ""
	}
	return
}
