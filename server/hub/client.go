package hub

import (
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
)

type client struct {
	conn *websocket.Conn
	send chan []byte
	room *Hub

	player *player

	limiter   *bucket
	chatLimit *bucket
	chatWarn  *bucket 
}

func (c *client) readPump() {
	defer c.room.disconnect(c)
	c.conn.SetReadLimit(maxMessage)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	bad := 0
	for {
		_, payload, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		if !c.limiter.allow() {
			continue // flooding: silently drop
		}
		var msg wireMessage
		if err := json.Unmarshal(payload, &msg); err != nil {
			bad++
			if bad > maxBadMessages {
				return
			}
			continue
		}
		c.room.handle(c, msg)
	}
}

func (c *client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case payload, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}