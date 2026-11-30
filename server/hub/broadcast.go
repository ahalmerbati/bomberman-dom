package hub

import (
	"encoding/json"

	"bomberman-dom/model"
)

func marshal(kind string, data any, seq uint64) ([]byte, error) {
	return json.Marshal(envelope{Type: kind, Data: data, Seq: seq})
}

func (h *Hub) send(c *client, kind string, data any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sendLocked(c, kind, data)
}

func (h *Hub) sendLocked(c *client, kind string, data any) {
	payload, err := marshal(kind, data, 0)
	if err != nil {
		return
	}
	h.enqueue(c, payload, false)
}

func (h *Hub) broadcastLocked(kind string, data any) {
	payload, err := marshal(kind, data, 0)
	if err != nil {
		return
	}
	for _, p := range h.players {
		h.enqueue(p.client, payload, false)
	}
}

func (h *Hub) broadcastStateLocked(data any) {
	h.seq++
	payload, err := marshal(MsgState, data, h.seq)
	if err != nil {
		return
	}
	h.metrics.stateBytes = len(payload)
	for _, p := range h.players {
		h.enqueue(p.client, payload, true)
	}
}

func (h *Hub) broadcastLobbyLocked() {
	infos := make([]model.PlayerInfo, 0, len(h.players))
	for _, p := range h.players {
		infos = append(infos, p.PlayerInfo)
	}
	h.broadcastLocked(MsgLobbyUpdate, LobbyUpdateMsg{Players: infos})
}

func (h *Hub) enqueue(c *client, payload []byte, droppable bool) {
	if _, open := h.clients[c]; !open {
		return
	}
	if droppable && len(c.send) > cap(c.send)/2 {
		return
	}
	select {
	case c.send <- payload:
	default:
		go func() { _ = c.conn.Close() }()
	}
}