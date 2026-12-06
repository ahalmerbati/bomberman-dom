// Server messages during the game (protocol.md has the way the server sends messages).

import { setState, getState } from "../../framework/index.js";
import { on } from "../socket.js";
import { setTargets, startLoop, stopLoop, fitBoard, showDrop } from "./loop.js";
import { scrollChatToBottom } from "../chatScroll.js";
import { startInput, stopInput, resendDirection } from "./input.js";

let lastVisible = "";
let lastBombs = new Set(); // "x,y" of the bombs in the last state

export function listenForGame() {
  on("game_start", (data) => {
    lastVisible = "";
    lastBombs = new Set();
    setState({
      screen: "game",
      map: data.map,
      gamePlayers: data.players, // [{ id, nickname, x, y, lives }], never changes
      playerFlags: {},
      bombs: [],
      explosions: [],
      winner: null,
    });
    fitBoard();
    scrollChatToBottom(true);
    setTargets(data.players);
    startLoop();
    startInput();
  });

  on("state", (data) => {
    // Positions go straight to the loop, no redraw.
    setTargets(data.players);

    // A bomb that wasn't there last time: its owner just dropped it.
    const bombs = new Set();
    for (const b of data.bombs) {
      const key = `${b.x},${b.y}`;
      if (!lastBombs.has(key)) showDrop(b.ownerId);
      bombs.add(key);
    }
    lastBombs = bombs;

    // Bombs, flames and alive/invincible change a few times a second at most.
    // Only redraw when one of them actually changed.
    const playerFlags = {};
    for (const p of data.players) {
      playerFlags[p.id] = {
        alive: p.alive,
        invincible: p.invincible,
        lives: p.lives,
        bombs: p.bombs,
        range: p.range,
        speed: p.speed,
      };
    }
    const visible = JSON.stringify([data.bombs, data.explosions, playerFlags]);
    if (visible === lastVisible) return;
    lastVisible = visible;

    setState({ bombs: data.bombs, explosions: data.explosions, playerFlags });
  });

  on("map_update", (data) => {
    const map = getState().map.map((row) => row.slice()); // copy, then change one tile
    map[data.y][data.x] = data.tile;
    setState({ map });
  });

  // Lives are drawn from "state". Here we only keep moving if a key is still held.
  on("life_lost", (data) => {
    if (data.id === getState().playerId) resendDirection();
  });

  on("game_over", (data) => {
    stopInput();
    setState({ winner: data.winnerNickname || "Nobody" });

    // The server resets the room after 5s, so go back to the nickname screen.
    setTimeout(() => {
      stopLoop();
      setState({
        screen: "nickname",
        players: [],
        timer: null,
        messages: [],
        map: [],
        gamePlayers: [],
        winner: null,
      });
    }, 5000);
  });
}