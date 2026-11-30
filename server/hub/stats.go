package hub

import (
	"log"
	"time"
)

// metrics are the numbers collected for the current game
type metrics struct {
	ticks      uint64
	total      time.Duration
	max        time.Duration
	slow       uint64
	stateBytes int // size of the last "state" message
}

// Stats is a snapshot of the room, served as JSON on /debug/stats.
type Stats struct {
	Phase          string  `json:"phase"`
	Players        int     `json:"players"`
	GameTicks      uint64  `json:"gameTicks"`
	AvgTickMs      float64 `json:"avgTickMs"`
	MaxTickMs      float64 `json:"maxTickMs"`
	SlowTicks      uint64  `json:"slowTicks"`
	LastStateBytes int     `json:"lastStateBytes"`
}

func (p Phase) String() string {
	switch p {
	case PhaseWaiting:
		return "waiting"
	case PhaseCountdown:
		return "countdown"
	case PhaseGame:
		return "game"
	case PhaseReset:
		return "reset"
	default:
		return "idle"
	}
}

// recordTickLocked stores how long one full game tick took
func (h *Hub) recordTickLocked(d time.Duration) {
	m := &h.metrics
	m.ticks++
	m.total += d
	if d > m.max {
		m.max = d
	}
	if h.cfg.SlowTick > 0 && d > h.cfg.SlowTick {
		m.slow++
		if m.slow == 1 || m.slow%100 == 0 { // do not spam the log at 30 lines a second
			log.Printf("slow game tick: %v (budget %v), %d slow ticks so far", d, h.cfg.SlowTick, m.slow)
		}
	}
}

// Stats returns the current numbers (safe to call from any goroutine)
func (h *Hub) Stats() Stats {
	h.mu.Lock()
	defer h.mu.Unlock()
	m := h.metrics
	s := Stats{
		Phase:          h.phase.String(),
		Players:        len(h.players),
		GameTicks:      m.ticks,
		MaxTickMs:      float64(m.max) / float64(time.Millisecond),
		SlowTicks:      m.slow,
		LastStateBytes: m.stateBytes,
	}
	if m.ticks > 0 {
		s.AvgTickMs = float64(m.total) / float64(m.ticks) / float64(time.Millisecond)
	}
	return s
}