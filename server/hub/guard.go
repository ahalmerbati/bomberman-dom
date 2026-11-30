package hub

import (
	"log"
	"runtime/debug"
	"time"
)

//guard prevents a bug in the game crashing the whole server
func (h *Hub) guard(what string, fn func()) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("game engine panic in %s: %v\n%s", what, r, debug.Stack())
			ok = false
		}
	}()
	fn()
	return true
}

//ends a game that can no longer continue (the engine panicked). Players get a draw, and the room resets.
func (h *Hub) abortGameLocked() {
	h.broadcastLocked(MsgGameOver, GameOverMsg{})
	h.phase = PhaseReset
	h.resetAt = time.Now().Add(h.cfg.ResetDelay)
}