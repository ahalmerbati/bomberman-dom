package game

import "bomberman-dom/model"

const (
	cols, rows = 15, 13
	fakeSpeed  = 3.0 
)

var spawns = [4][2]float64{{1, 1}, {13, 1}, {1, 11}, {13, 11}}

type fakePlayer struct {
	info   model.PlayerInfo
	x, y   float64
	dx, dy float64
	alive  bool
}

type Fake struct {
	players []*fakePlayer
	grid    [][]int
}

func NewFake(infos []model.PlayerInfo) *Fake {
	f := &Fake{grid: make([][]int, rows)}
	for y := range f.grid {
		f.grid[y] = make([]int, cols)
		for x := range f.grid[y] {
			if x == 0 || y == 0 || x == cols-1 || y == rows-1 || (x%2 == 0 && y%2 == 0) {
				f.grid[y][x] = 1
			}
		}
	}
	for i, info := range infos {
		f.players = append(f.players, &fakePlayer{info: info, x: spawns[i][0], y: spawns[i][1], alive: true})
	}
	return f
}

func (f *Fake) Players() []model.StartPlayer {
	out := make([]model.StartPlayer, 0, len(f.players))
	for _, p := range f.players {
		out = append(out, model.StartPlayer{PlayerInfo: p.info, X: p.x, Y: p.y, Lives: 3})
	}
	return out
}

func (f *Fake) Map() [][]int { return f.grid }

func (f *Fake) find(id string) *fakePlayer {
	for _, p := range f.players {
		if p.info.ID == id {
			return p
		}
	}
	return nil
}

func (f *Fake) HandleInput(id, action string) {
	p := f.find(id)
	if p == nil || !p.alive {
		return
	}
	switch action {
	case "up":
		p.dx, p.dy = 0, -1
	case "down":
		p.dx, p.dy = 0, 1
	case "left":
		p.dx, p.dy = -1, 0
	case "right":
		p.dx, p.dy = 1, 0
	case "stop":
		p.dx, p.dy = 0, 0
	}
}

func (f *Fake) Tick(dt float64) []model.Event {
	for _, p := range f.players {
		nx, ny := p.x+p.dx*fakeSpeed*dt, p.y+p.dy*fakeSpeed*dt
		if nx >= 1 && nx <= cols-2 && ny >= 1 && ny <= rows-2 {
			p.x, p.y = nx, ny
		}
	}
	return nil
}

func (f *Fake) State() any {
	players := make([]map[string]any, 0, len(f.players))
	for _, p := range f.players {
		players = append(players, map[string]any{
			"id": p.info.ID, "x": p.x, "y": p.y, "lives": 3, "alive": p.alive,
			"invincible": false, "bombs": 1, "range": 1, "speed": fakeSpeed,
		})
	}
	return map[string]any{"players": players, "bombs": []any{}, "explosions": []any{}}
}

func (f *Fake) RemovePlayer(id string) {
	if p := f.find(id); p != nil {
		p.alive = false
	}
}

func (f *Fake) Result() (bool, string) {
	alive, last := 0, ""
	for _, p := range f.players {
		if p.alive {
			alive++
			last = p.info.ID
		}
	}
	switch alive {
	case 0:
		return true, ""
	case 1:
		return true, last
	}
	return false, ""
}