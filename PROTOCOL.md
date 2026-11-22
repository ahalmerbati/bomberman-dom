# Message protocol

Every WebSocket message is JSON with this shape:

```json
{ "type": "message_type", "data": { } }
```

Conventions:
- Field names are camelCase (`playerId`, not `player_id`).
- Positions are in **tiles**, not pixels. They can have decimals while a player is moving. `x` is the column, `y` is the row, and `(x, y)` is the player's top-left corner. To draw: `translate(x * 48px, y * 48px)`.
- Times are in seconds.

---

## Client to server

### `join`
Sent when the player submits a nickname.
```json
{ "type": "join", "data": { "nickname": "Ahmed" } }
```

### `chat`
```json
{ "type": "chat", "data": { "text": "gg" } }
```

### `input`
Sent **only when a key is pressed or released**, not every frame. The server keeps the player moving in that direction until it gets `stop` or another direction.
```json
{ "type": "input", "data": { "action": "up" } }
```
`action` is one of: `"up"`, `"down"`, `"left"`, `"right"`, `"stop"`, `"bomb"`.

Keys: arrow keys to move, space to place a bomb. Releasing the current direction key sends `stop`.

---

## Server to client

### `join_ok`
Sent only to the player who joined.
```json
{ "type": "join_ok", "data": { "playerId": "p1" } }
```

### `join_error`
Sent only to the player who tried to join.
```json
{ "type": "join_error", "data": { "reason": "nickname_taken" } }
```
`reason` is one of: `"nickname_taken"`, `"nickname_invalid"`, `"room_full"`, `"game_in_progress"`.

### `lobby_update`
Sent to everyone in the lobby when someone joins or leaves.
```json
{
  "type": "lobby_update",
  "data": {
    "players": [
      { "id": "p1", "nickname": "Ahmed" },
      { "id": "p2", "nickname": "Marwa" }
    ]
  }
}
```

### `timer`
Sent to everyone in the lobby once per second while a timer is running.
```json
{ "type": "timer", "data": { "phase": "waiting", "secondsLeft": 14 } }
```
`phase` is `"waiting"` (the 20s timer), `"countdown"` (the 10s timer) or `"cancelled"` (dropped below 2 players, `secondsLeft` is 0).

### `chat`
Broadcast to everyone, including the sender.
```json
{ "type": "chat", "data": { "from": "Ahmed", "text": "gg" } }
```

### `game_start`
Sent once to everyone when the game begins.
```json
{
  "type": "game_start",
  "data": {
    "map": [[1,1,1,1,1,1,1,1,1,1,1,1,1,1,1], [1,0,0,2,2,0,2,0,2,2,0,2,0,0,1], "...13 rows total"],
    "players": [
      { "id": "p1", "nickname": "Ahmed", "x": 1,  "y": 1,  "lives": 3 },
      { "id": "p2", "nickname": "Marwa", "x": 13, "y": 1,  "lives": 3 }
    ]
  }
}
```
`map[row][col]`, 13 rows of 15 tiles. Tile codes: `0` empty, `1` wall, `2` block, `3` bomb power-up, `4` flame power-up, `5` speed power-up.

### `state`
Sent to everyone **30 times per second** during the game. Always the full current snapshot.
```json
{
  "type": "state",
  "data": {
    "players": [
      {
        "id": "p1",
        "x": 3.4,
        "y": 1,
        "lives": 3,
        "alive": true,
        "invincible": false,
        "bombs": 1,
        "range": 1,
        "speed": 3
      }
    ],
    "bombs": [
      { "x": 3, "y": 1, "ownerId": "p1" }
    ],
    "explosions": [
      { "x": 3, "y": 1 }, { "x": 4, "y": 1 }, { "x": 3, "y": 2 }
    ]
  }
}
```
- `bombs` here is the player's max bombs at a time. The `bombs` list at the top level is the bombs currently on the map.
- `explosions` lists every tile that has flames on it right now.
- `invincible: true` means the client should make the player blink.
- `alive: false` means out of the game (0 lives or disconnected). Don't draw them.

### `map_update`
Sent to everyone when a single tile changes: a block breaks, a power-up appears, gets picked up or gets burned.
```json
{ "type": "map_update", "data": { "x": 4, "y": 1, "tile": 3 } }
```

### `life_lost`
Sent to everyone when a player gets hit.
```json
{ "type": "life_lost", "data": { "id": "p2", "livesLeft": 2 } }
```

### `game_over`
Sent to everyone once.
```json
{ "type": "game_over", "data": { "winnerId": "p1", "winnerNickname": "Ahmed" } }
```
On a draw, both are `null`. The server resets the room after 5s. Clients show the result, then go back to the nickname screen.

---

## Order of messages in a normal game

1. Client sends `join`. Server replies with `join_ok`, then sends everyone a `lobby_update`.
2. 2nd player joins. Server sends a `timer` with phase `waiting` every second.
3. 4 players join or 20s pass. Server sends a `timer` with phase `countdown` every second.
4. Countdown hits 0. Server sends `game_start`.
5. Server sends `state` 30 times a second, plus `map_update` and `life_lost` as things happen.
6. Clients send `input` on key press and release.
7. One player left. Server sends `game_over`.

`chat` can happen at any point after `join_ok`.