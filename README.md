# bomberman-dom

Multiplayer Bomberman (2 to 4 players) built on our own mini-framework. No canvas, no WebGL, no other frameworks. Go server with WebSockets.

The message format between client and server lives in [PROTOCOL.md](PROTOCOL.md). Read it before writing any networking code.

## Team

| Who   | Owns                  | Folder                    |
|-------|-----------------------|---------------------------|
| Marwa | Server and networking | `server/` (except `game/`) |
| Ahmed | Game logic            | `server/game/`            |
| Jaber | Client                | `client/`                 |

## Folder structure

```
bomberman-dom/
├── README.md
├── PROTOCOL.md
├── server/
│   ├── go.mod
│   ├── main.go          # Marwa: HTTP server, serves client/, /ws endpoint
│   ├── hub/             # Marwa: connections, lobby, timers, chat, broadcasting
│   └── game/            # Ahmed: map, movement, bombs, explosions, power-ups, lives, winner
└── client/
    ├── index.html
    ├── framework/       # copy of the mini-framework (only change it if everyone agrees)
    ├── styles/
    └── src/             # Jaber: screens, rendering, input, websocket client
```

## Game rules (final, do not change without telling everyone)

### Lobby
- Max 4 players. Min 2 to start.
- When the 2nd player joins, a **20s waiting timer** starts.
- If the room reaches 4 players, or the 20s run out, a **10s countdown** starts, then the game begins.
- If players drop below 2 during either timer, the timer is cancelled and the lobby goes back to waiting.
- Nicknames: 1 to 15 characters, unique (case-insensitive, so `Ahmed` and `ahmed` clash).
- Joining while a game is running is rejected.
- Chat works in the lobby and in the game.

### Map
- 15 columns x 13 rows, tiles are 48px on screen.
- Tile codes: `0` empty, `1` wall, `2` block, `3` bomb power-up, `4` flame power-up, `5` speed power-up.
- Walls: the whole border, plus every tile where column and row are both even (classic pillar pattern).
- Blocks: randomly placed on about 70% of the remaining empty tiles.
- Spawns (col, row): P1 `(1,1)`, P2 `(13,1)`, P3 `(1,11)`, P4 `(13,11)`.
- Each spawn tile and its two open neighbours are always kept empty, so every player has room to escape their first bomb.

### Players
- 3 lives each. At 0 lives you're out.
- Losing a life: respawn at your own corner, invincible for 2s.
- Disconnecting mid-game counts as dead.
- Starting stats: 1 bomb at a time, flame range 1, speed 3 tiles/second.

### Bombs and flames
- A bomb goes on the tile the player is standing on. Can't place one where there's already a bomb.
- Fuse: 3s. Flames stay visible for 0.5s.
- Flames go up/down/left/right by `range` tiles. They stop at walls. They destroy the first block they hit and stop there.
- Flames destroy power-ups lying on the ground.
- Flames hitting another bomb make it explode immediately (chain reaction).
- Players cannot walk through bombs. Exception: you can walk off a bomb you just placed while still standing on it.
- Flames hurt everyone, including the bomb's owner.

### Power-ups
- Each destroyed block has a 30% chance to drop one. The type is random: bomb, flame or speed.
- Bomb: +1 bomb at a time. Flame: +1 range. Speed: +0.5 tiles/second (max 5).
- Picked up by walking onto the tile.

### Winning
- Last player alive wins.
- If the last players die at the same time, it's a draw.
- After `game_over`, the server resets the room after 5s and clients go back to the nickname screen.

## How the server and game logic connect

The `server/game` package doesn't know about WebSockets. Marwa's hub calls it, and it returns data. That way Ahmed and Marwa can work in parallel and Marwa can use a fake game until the real one is ready.

The game package exposes:

```go
func New(players []PlayerInfo) *Game        // builds the map, places players at spawns
func (g *Game) HandleInput(playerID, action string) // "up","down","left","right","stop","bomb"
func (g *Game) Tick(dt float64) []Event      // advances the game by dt seconds, returns what happened
func (g *Game) State() State                 // snapshot for the "state" message
func (g *Game) Map() [][]int                 // for the "game_start" message
func (g *Game) RemovePlayer(playerID string) // disconnect = dead
func (g *Game) Result() (over bool, winnerID string) // winnerID "" means draw
```

`Event` is either a `map_update` or a `life_lost` (see PROTOCOL.md).

The server runs the game loop at **30 ticks per second**. Each tick: call `Tick`, broadcast every returned event, then broadcast `State()` as a `state` message. Check `Result()` and send `game_over` when it's over.

## Git workflow
- Never push straight to `main`.
- One branch per feature, named `name/feature`, like `ahmed/explosions` or `jaber/lobby-screen`.
- Open a pull request. One other person reviews before merging.
- Changing `PROTOCOL.md` or the rules above? Tell the other two first.

## Running it
```
cd server
go run .
```
Then open http://localhost:8080 in up to 4 browser tabs.