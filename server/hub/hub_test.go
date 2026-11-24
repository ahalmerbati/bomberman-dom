package hub

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"bomberman-dom/errs"
	"bomberman-dom/model"
)

type stubEngine struct {
	mu      sync.Mutex
	players []model.StartPlayer
	alive   map[string]bool
	inputs  []string
	forced  *string // when set, the game is over with this winner ("" = draw)
}

func newStub(infos []model.PlayerInfo) *stubEngine {
	s := &stubEngine{alive: map[string]bool{}}
	for i, p := range infos {
		s.players = append(s.players, model.StartPlayer{PlayerInfo: p, X: float64(1 + 12*(i%2)), Y: float64(1 + 10*(i/2)), Lives: 3})
		s.alive[p.ID] = true
	}
	return s
}
func (s *stubEngine) Players() []model.StartPlayer { return s.players }
func (s *stubEngine) Map() [][]int                 { return [][]int{{1, 1}, {1, 1}} }
func (s *stubEngine) State() any                   { return map[string]any{"players": []any{}} }
func (s *stubEngine) Tick(float64) []model.Event   { return nil }
func (s *stubEngine) HandleInput(id, a string) {
	s.mu.Lock()
	s.inputs = append(s.inputs, id+":"+a)
	s.mu.Unlock()
}
func (s *stubEngine) RemovePlayer(id string) {
	s.mu.Lock()
	s.alive[id] = false
	s.mu.Unlock()
}
func (s *stubEngine) Result() (bool, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.forced != nil {
		return true, *s.forced
	}
	n, last := 0, ""
	for id, ok := range s.alive {
		if ok {
			n++
			last = id
		}
	}
	if n <= 1 {
		return true, last
	}
	return false, ""
}
func (s *stubEngine) finish(winner string) {
	s.mu.Lock()
	s.forced = &winner
	s.mu.Unlock()
}
func (s *stubEngine) gotInput(want string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, in := range s.inputs {
		if in == want {
			return true
		}
	}
	return false
}

type inMsg struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
	Seq  uint64          `json:"seq"`
}

type env struct {
	hub    *Hub
	url    string
	mu     sync.Mutex
	engine *stubEngine
}

func fastConfig() Config {
	return Config{
		WaitTime: 150 * time.Millisecond, CountdownTime: 150 * time.Millisecond,
		ResetDelay: 150 * time.Millisecond, TickRate: 100, MaxConns: 32,
	}
}

func newEnv(t *testing.T, cfg Config) *env {
	t.Helper()
	e := &env{}
	e.hub = New(cfg, func(p []model.PlayerInfo) Engine {
		s := newStub(p)
		e.mu.Lock()
		e.engine = s
		e.mu.Unlock()
		return s
	})
	srv := httptest.NewServer(e.hub)
	e.url = "ws" + strings.TrimPrefix(srv.URL, "http")
	t.Cleanup(func() { e.hub.Close(); srv.Close() })
	return e
}

func (e *env) eng() *stubEngine {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.engine
}

func (e *env) dial(t *testing.T) *websocket.Conn {
	t.Helper()
	c, _, err := websocket.DefaultDialer.Dial(e.url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func write(t *testing.T, c *websocket.Conn, typ string, data any) {
	t.Helper()
	if err := c.WriteJSON(map[string]any{"type": typ, "data": data}); err != nil {
		t.Fatalf("write %s: %v", typ, err)
	}
}

func readUntil(t *testing.T, c *websocket.Conn, typ string, match func(inMsg) bool) inMsg {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		_ = c.SetReadDeadline(deadline)
		var m inMsg
		if err := c.ReadJSON(&m); err != nil {
			t.Fatalf("waiting for %q: %v", typ, err)
		}
		if m.Type == typ && (match == nil || match(m)) {
			return m
		}
	}
}

func (e *env) join(t *testing.T, nick string) (*websocket.Conn, string) {
	t.Helper()
	c := e.dial(t)
	write(t, c, MsgJoin, map[string]string{"nickname": nick})
	m := readUntil(t, c, MsgJoinOK, nil)
	var ok JoinOKMsg
	_ = json.Unmarshal(m.Data, &ok)
	return c, ok.PlayerID
}

func field(m inMsg, key string) any {
	var d map[string]any
	_ = json.Unmarshal(m.Data, &d)
	return d[key]
}

// tests (removing later)

func TestLobbyUpdateCountsPlayers(t *testing.T) {
	e := newEnv(t, Config{WaitTime: time.Hour, CountdownTime: time.Hour, ResetDelay: time.Hour, TickRate: 100})
	a, _ := e.join(t, "Ann")
	e.join(t, "Bob")
	m := readUntil(t, a, MsgLobbyUpdate, func(m inMsg) bool {
		return len(field(m, "players").([]any)) == 2
	})
	if m.Type != MsgLobbyUpdate {
		t.Fatal("no lobby update with 2 players")
	}
}

func TestNicknameRules(t *testing.T) {
	e := newEnv(t, Config{WaitTime: time.Hour, CountdownTime: time.Hour, ResetDelay: time.Hour, TickRate: 100})
	e.join(t, "Marwa")

	cases := map[string]string{
		"marwa":            errs.ReasonNicknameTaken,   // case-insensitive
		"":                 errs.ReasonNicknameInvalid, // empty
		"   ":              errs.ReasonNicknameInvalid, // only spaces
		"abcdefghijklmnop": errs.ReasonNicknameInvalid, // 16 chars
		"bad\x00name":      errs.ReasonNicknameInvalid, // control char
		"zero\u200bwidth":  errs.ReasonNicknameInvalid, // invisible char
	}
	for nick, want := range cases {
		c := e.dial(t)
		write(t, c, MsgJoin, map[string]string{"nickname": nick})
		m := readUntil(t, c, MsgJoinError, nil)
		if got := field(m, "reason"); got != want {
			t.Errorf("nickname %q: reason %v, want %v", nick, got, want)
		}
	}
}

func TestAlreadyJoined(t *testing.T) {
	e := newEnv(t, Config{WaitTime: time.Hour, CountdownTime: time.Hour, ResetDelay: time.Hour, TickRate: 100})
	c, _ := e.join(t, "Ann")
	write(t, c, MsgJoin, map[string]string{"nickname": "Other"})
	m := readUntil(t, c, MsgJoinError, nil)
	if field(m, "reason") != errs.ReasonAlreadyJoined {
		t.Fatalf("got %v", field(m, "reason"))
	}
}

func TestRoomFull(t *testing.T) {
	e := newEnv(t, Config{WaitTime: time.Hour, CountdownTime: time.Hour, ResetDelay: time.Hour, TickRate: 100})
	for _, n := range []string{"a", "b", "c", "d"} {
		e.join(t, n)
	}
	c := e.dial(t)
	write(t, c, MsgJoin, map[string]string{"nickname": "e"})
	if r := field(readUntil(t, c, MsgJoinError, nil), "reason"); r != errs.ReasonRoomFull {
		t.Fatalf("got %v", r)
	}
}

func TestTimerThenGameStart(t *testing.T) {
	e := newEnv(t, fastConfig())
	a, idA := e.join(t, "Ann")
	e.join(t, "Bob")

	readUntil(t, a, MsgTimer, func(m inMsg) bool { return field(m, "phase") == "waiting" })
	readUntil(t, a, MsgTimer, func(m inMsg) bool { return field(m, "phase") == "countdown" })
	gs := readUntil(t, a, MsgGameStart, nil)

	var start GameStartMsg
	_ = json.Unmarshal(gs.Data, &start)
	if start.PlayerID != idA || start.TickRate != 100 || start.TileSize != TileSize || len(start.Players) != 2 {
		t.Fatalf("bad game_start: %+v", start)
	}
}

func TestFourPlayersSkipWaiting(t *testing.T) {
	cfg := fastConfig()
	cfg.WaitTime = time.Hour // would never start if the skip were broken
	e := newEnv(t, cfg)
	a, _ := e.join(t, "a")
	e.join(t, "b")
	e.join(t, "c")
	e.join(t, "d")
	readUntil(t, a, MsgTimer, func(m inMsg) bool { return field(m, "phase") == "countdown" })
	readUntil(t, a, MsgGameStart, nil)
}

func TestTimerCancelledBelowMinimum(t *testing.T) {
	cfg := fastConfig()
	cfg.WaitTime = time.Hour
	e := newEnv(t, cfg)
	a, _ := e.join(t, "Ann")
	b, _ := e.join(t, "Bob")
	readUntil(t, a, MsgTimer, func(m inMsg) bool { return field(m, "phase") == "waiting" })
	_ = b.Close()
	readUntil(t, a, MsgTimer, func(m inMsg) bool { return field(m, "phase") == "cancelled" })
}

func TestChatBroadcastAndValidation(t *testing.T) {
	e := newEnv(t, Config{WaitTime: time.Hour, CountdownTime: time.Hour, ResetDelay: time.Hour, TickRate: 100})
	a, _ := e.join(t, "Ann")
	b, _ := e.join(t, "Bob")
	write(t, a, MsgChat, map[string]string{"text": "   "}) // ignored
	write(t, a, MsgChat, map[string]string{"text": "gg\nwp"})
	for _, c := range []*websocket.Conn{a, b} {
		m := readUntil(t, c, "chat", nil)
		if field(m, "from") != "Ann" || field(m, "text") != "gg wp" {
			t.Fatalf("bad chat: %s", m.Data)
		}
	}
}

func TestChatNotSentToUnjoinedSockets(t *testing.T) {
	e := newEnv(t, Config{WaitTime: time.Hour, CountdownTime: time.Hour, ResetDelay: time.Hour, TickRate: 100})
	a, _ := e.join(t, "Ann")
	lurker := e.dial(t)
	write(t, a, MsgChat, map[string]string{"text": "secret"})
	readUntil(t, a, "chat", nil)
	_ = lurker.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	var m inMsg
	if err := lurker.ReadJSON(&m); err == nil {
		t.Fatalf("unjoined socket received %s", m.Type)
	}
}

func TestChatHistoryReplayedToNewcomer(t *testing.T) {
	e := newEnv(t, Config{WaitTime: time.Hour, CountdownTime: time.Hour, ResetDelay: time.Hour, TickRate: 100})
	a, _ := e.join(t, "Ann")
	write(t, a, MsgChat, map[string]string{"text": "hello"})
	readUntil(t, a, "chat", nil)
	b, _ := e.join(t, "Bob")
	m := readUntil(t, b, "chat", nil)
	if field(m, "text") != "hello" {
		t.Fatalf("got %s", m.Data)
	}
}

func startGame(t *testing.T, e *env) (a, b *websocket.Conn, idA, idB string) {
	t.Helper()
	a, idA = e.join(t, "Ann")
	b, idB = e.join(t, "Bob")
	readUntil(t, a, MsgGameStart, nil)
	readUntil(t, b, MsgGameStart, nil)
	return
}

func TestStateStreamHasIncreasingSeq(t *testing.T) {
	e := newEnv(t, fastConfig())
	a, _, _, _ := startGame(t, e)
	first := readUntil(t, a, MsgState, nil)
	second := readUntil(t, a, MsgState, nil)
	if first.Seq == 0 || second.Seq <= first.Seq {
		t.Fatalf("seq not increasing: %d then %d", first.Seq, second.Seq)
	}
}

func TestInputReachesEngineAndJunkIsIgnored(t *testing.T) {
	e := newEnv(t, fastConfig())
	a, _, idA, _ := startGame(t, e)
	write(t, a, MsgInput, map[string]string{"action": "teleport"})
	write(t, a, MsgInput, map[string]string{"action": "left"})
	deadline := time.Now().Add(2 * time.Second)
	for !e.eng().gotInput(idA + ":left") {
		if time.Now().After(deadline) {
			t.Fatal("input never reached engine")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if e.eng().gotInput(idA + ":teleport") {
		t.Fatal("invalid action reached the engine")
	}
}

func TestJoinRejectedDuringGame(t *testing.T) {
	e := newEnv(t, fastConfig())
	startGame(t, e)
	c := e.dial(t)
	write(t, c, MsgJoin, map[string]string{"nickname": "Late"})
	if r := field(readUntil(t, c, MsgJoinError, nil), "reason"); r != errs.ReasonGameInProgress {
		t.Fatalf("got %v", r)
	}
}

func TestGameOverWinnerAndReset(t *testing.T) {
	e := newEnv(t, fastConfig())
	a, _, idA, _ := startGame(t, e)
	e.eng().finish(idA)
	m := readUntil(t, a, MsgGameOver, nil)
	if field(m, "winnerId") != idA || field(m, "winnerNickname") != "Ann" {
		t.Fatalf("bad game_over: %s", m.Data)
	}
	time.Sleep(400 * time.Millisecond) // ResetDelay is 150ms
	c := e.dial(t)
	write(t, c, MsgJoin, map[string]string{"nickname": "Fresh"})
	readUntil(t, c, MsgJoinOK, nil) // room accepts joins again
}

func TestDrawIsNullNull(t *testing.T) {
	e := newEnv(t, fastConfig())
	a, _, _, _ := startGame(t, e)
	e.eng().finish("")
	m := readUntil(t, a, MsgGameOver, nil)
	if field(m, "winnerId") != nil || field(m, "winnerNickname") != nil {
		t.Fatalf("draw should be null/null: %s", m.Data)
	}
}

func TestDisconnectMidGameEndsItWithWinnerName(t *testing.T) {
	e := newEnv(t, fastConfig())
	a, b, idA, _ := startGame(t, e)
	_ = b.Close()
	m := readUntil(t, a, MsgGameOver, nil)
	if field(m, "winnerId") != idA || field(m, "winnerNickname") != "Ann" {
		t.Fatalf("bad game_over: %s", m.Data)
	}
}

func TestAllPlayersLeaveMidGameResetsRoom(t *testing.T) {
	e := newEnv(t, fastConfig())
	a, b, _, _ := startGame(t, e)
	_ = a.Close()
	_ = b.Close()
	time.Sleep(200 * time.Millisecond)
	c := e.dial(t)
	write(t, c, MsgJoin, map[string]string{"nickname": "Next"})
	readUntil(t, c, MsgJoinOK, nil)
}

func TestInvalidJSONFloodDropsClient(t *testing.T) {
	e := newEnv(t, fastConfig())
	c := e.dial(t)
	for i := 0; i < maxBadMessages+2; i++ {
		_ = c.WriteMessage(websocket.TextMessage, []byte("not json"))
	}
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, err := c.ReadMessage(); err == nil {
		t.Fatal("expected the server to close the connection")
	}
}

func TestMaxConns(t *testing.T) {
	cfg := fastConfig()
	cfg.MaxConns = 2
	e := newEnv(t, cfg)
	e.dial(t)
	e.dial(t)
	if _, resp, err := websocket.DefaultDialer.Dial(e.url, nil); err == nil || resp == nil || resp.StatusCode != 503 {
		t.Fatalf("third connection should get 503, got err=%v resp=%v", err, resp)
	}
}

func TestCleanChatAndNickname(t *testing.T) {
	if _, err := cleanChat(strings.Repeat("x", maxChatLen+1)); err != errs.ChatTooLong {
		t.Errorf("overlong chat: got %v", err)
	}
	if _, err := cleanChat(" \n\t "); err != errs.ChatEmpty {
		t.Errorf("empty chat: got %v", err)
	}
	if got, ok := cleanNickname("  Marwa "); !ok || got != "Marwa" {
		t.Errorf("got %q %v", got, ok)
	}
	if _, ok := cleanNickname("ÄÖÜ😀"); !ok {
		t.Error("unicode nickname rejected")
	}
}

func TestBucket(t *testing.T) {
	b := newBucket(1000, 3)
	for i := 0; i < 3; i++ {
		if !b.allow() {
			t.Fatalf("burst token %d denied", i)
		}
	}
	if b.allow() {
		t.Fatal("4th immediate message should be denied")
	}
	time.Sleep(10 * time.Millisecond)
	if !b.allow() {
		t.Fatal("tokens should refill over time")
	}
}

func TestNicknameFreedAfterLeaving(t *testing.T) {
	e := newEnv(t, Config{WaitTime: time.Hour, CountdownTime: time.Hour, ResetDelay: time.Hour, TickRate: 100})
	a, _ := e.join(t, "mar2")

	c := e.dial(t)
	write(t, c, MsgJoin, map[string]string{"nickname": "MAR2"})
	if r := field(readUntil(t, c, MsgJoinError, nil), "reason"); r != errs.ReasonNicknameTaken {
		t.Fatalf("got %v", r)
	}
	write(t, c, MsgJoin, map[string]string{"nickname": "mar"})
	readUntil(t, c, MsgJoinOK, nil)

	_ = a.Close()
	time.Sleep(100 * time.Millisecond)
	d := e.dial(t)
	write(t, d, MsgJoin, map[string]string{"nickname": "Mar2"})
	readUntil(t, d, MsgJoinOK, nil)
}
