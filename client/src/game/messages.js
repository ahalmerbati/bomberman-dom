// Server messages during the game (protocol.md has the way the server sends messages).

import { setState, getState } from "../../framework/index.js";
import { on } from "../socket.js";
import { setTargets, startLoop, stopLoop } from "./loop.js";
import { startInput, stopInput } from "./input.js";

let lastVisible = "";

export function listenForGame() {
  on("game_start", (data) => {
    lastVisible = "";
    setState({
      screen: "game",
      map: data.map,
      gamePlayers: data.players, // [{ id, nickname, x, y, lives }], never changes
      playerFlags: {},
      bombs: [],
      explosions: [],
      winner: null,
    });
    setTargets(data.players);
    startLoop();
    startInput();
  });

  on("state", (data) => {
    // Positions go straight to the loop, no redraw.
    setTargets(data.players);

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

  // Lives also arrive in every "state", so nothing to do here yet (HUD is Thursday).
  on("life_lost", () => {});

  on("game_over", (data) => {
    stopInput();
    setState({ winner: data.winnerNickname || "Nobody (draw)" });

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