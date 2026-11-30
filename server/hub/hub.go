package hub

import (
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"bomberman-dom/model"
)

const (
	maxPlayers = 4
	minPlayers = 2

	writeWait  = 5 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = 54 * time.Second
	maxMessage = 4096

	sendBuffer     = 128 // outgoing messages queued per client
	maxBadMessages = 5   // invalid JSON messages before we drop a client
	maxDT          = 0.1 // longest dt (seconds) ever passed to the game
	chatHistory    = 20  // chat lines replayed to a player who joins
)

type Config struct {
	WaitTime       time.Duration // waiting timer once 2+ players are in
	CountdownTime  time.Duration // countdown before the game starts
	ResetDelay     time.Duration // pause after game_over before the room resets
	JoinTimeout    time.Duration // close sockets that never send "join"
	TickRate       int           // game ticks (and state messages) per second
	MaxConns       int           // total open sockets, joined or not
	AllowedOrigins []string      // extra allowed Origin headers (dev servers)
	SlowTick       time.Duration // log a warning when one game tick takes longer than this
}

func DefaultConfig() Config {
	return Config{
		WaitTime:      20 * time.Second,
		CountdownTime: 10 * time.Second,
		ResetDelay:    5 * time.Second,
		JoinTimeout:   60 * time.Second,
		TickRate:      30,
		MaxConns:      32,
		SlowTick:      10 * time.Millisecond,
	}
}

type Engine interface {
	Players() []model.StartPlayer
	HandleInput(playerID, action string)
	Tick(dt float64) []model.Event
	State() any
	Map() [][]int
	RemovePlayer(playerID string)
	Result() (over bool, winnerID string)
}

type Factory func(players []model.PlayerInfo) Engine

type player struct {
	model.PlayerInfo
	client *client
}

type Hub struct {
	cfg      Config
	factory  Factory
	upgrader websocket.Upgrader

	mu        sync.Mutex
	clients   map[*client]struct{} // every open socket
	players   []*player            // joined players, in join order
	nicknames map[string]string    // player id -> nickname, kept for the match
	nickKeys  map[string]struct{}  // normalized nicknames of players in the room
	chatLog   []ChatMsg
	game      Engine
	phase     Phase
	endsAt    time.Time // end of the current lobby timer
	lastLeft  int       // last secondsLeft broadcast, to send once per second
	resetAt   time.Time
	nextID    uint64
	seq       uint64 // state message counter
	metrics   metrics

	done      chan struct{}
	closeOnce sync.Once
}

func New(cfg Config, factory Factory) *Hub {
	if cfg.TickRate <= 0 {
		cfg.TickRate = 30
	}
	if cfg.MaxConns <= 0 {
		cfg.MaxConns = 32
	}
	h := &Hub{
		cfg:       cfg,
		factory:   factory,
		clients:   make(map[*client]struct{}),
		nicknames: make(map[string]string),
		nickKeys:  make(map[string]struct{}),
		done:      make(chan struct{}),
	}
	h.upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     h.checkOrigin,
	}
	go h.clockLoop()
	return h
}

func (h *Hub) Close() {
	h.closeOnce.Do(func() {
		close(h.done)
		h.mu.Lock()
		defer h.mu.Unlock()
		for c := range h.clients {
			go func(c *client) { _ = c.conn.Close() }(c)
		}
	})
}

func (h *Hub) checkOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" || origin == "http://"+r.Host || origin == "https://"+r.Host {
		return true
	}
	for _, allowed := range h.cfg.AllowedOrigins {
		if origin == allowed {
			return true
		}
	}
	return false
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	full := len(h.clients) >= h.cfg.MaxConns
	h.mu.Unlock()
	if full {
		http.Error(w, "server busy", http.StatusServiceUnavailable)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // Upgrade already replied with an HTTP error
	}
	c := &client{
		conn:      conn,
		send:      make(chan []byte, sendBuffer),
		room:      h,
		limiter:   newBucket(100, 50), // all messages
		chatLimit: newBucket(2, 5),    // chat only
		chatWarn:  newBucket(1, 1),    // at most one rate-limit warning per second
	}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()

	if h.cfg.JoinTimeout > 0 {
		t := time.AfterFunc(h.cfg.JoinTimeout, func() {
			h.mu.Lock()
			joined := c.player != nil
			h.mu.Unlock()
			if !joined {
				_ = conn.Close()
			}
		})
		defer t.Stop()
	}

	go c.writePump()
	c.readPump()
}

var _ http.Handler = (*Hub)(nil)