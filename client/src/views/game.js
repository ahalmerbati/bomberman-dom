import { chatView } from "./chat.js";
import { sidePanelView } from "./hud.js";
import { TILE, TILE_CLASSES } from "../game/constants.js";

// Three columns: players panel | board | chat
export function gameView(state) {
  return {
    tag: "article",
    attrs: { class: "screen game-screen" },
    children: [
      sidePanelView(state),
      {
        tag: "div",
        attrs: { class: "game-center" },
        children: [
          {
            tag: "h2",
            attrs: { class: state.winner ? "status winner" : "status" },
            children: [state.winner ? `Winner: ${state.winner}` : "Fight!"],
          },
          boardView(state),
        ],
      },
      chatView(state),
    ],
  };
}

// The board has 4 layers on top of each other. Each layer is its own div
// so adding a bomb never shifts the players (the framework matches children by position).
// Bombs are the top layer so you can see the bomb you just dropped under your feet.
function boardView(state) {
  return {
    tag: "div",
    attrs: { class: "board" },
    children: [
      tilesLayer(state.map),
      { tag: "div", attrs: { class: "layer" }, children: state.explosions.map(flameView) },
      {
        tag: "div",
        attrs: { class: "layer" },
        children: state.gamePlayers.map((p, i) => playerView(p, i, state)),
      },
      { tag: "div", attrs: { class: "layer" }, children: state.bombs.map(bombView) },
      state.winner ? gameOverView(state) : null,
    ],
  };
}

function gameOverView(state) {
  const iWon = state.winner === state.nickname;
  return {
    tag: "div",
    attrs: { class: "game-over" },
    children: [
      { tag: "h2", children: [iWon ? "You win!" : `${state.winner} wins!`] },
      { tag: "p", children: ["Back to the start in a few seconds..."] },
    ],
  };
}

function tilesLayer(map) {
  const cols = map.length > 0 ? map[0].length : 0;
  const tiles = [];
  for (const row of map) {
    for (const tile of row) {
      tiles.push({ tag: "div", attrs: { class: `tile ${TILE_CLASSES[tile]}` } });
    }
  }
  return {
    tag: "div",
    attrs: { class: "tiles", style: `grid-template-columns: repeat(${cols}, ${TILE}px)` },
    children: tiles,
  };
}

// Uses the "translate" property (not "transform") so the bomb's "scale"
// animation squashes the bomb only, not its distance from the corner.
function at(x, y) {
  return `translate: ${x * TILE}px ${y * TILE}px`;
}

function bombView(b) {
  return { tag: "div", attrs: { class: "bomb", style: at(b.x, b.y) } };
}

function flameView(f) {
  return { tag: "div", attrs: { class: "flame", style: at(f.x, f.y) } };
}

// No "style" here on purpose: loop.js moves players by setting their transform,
// and the framework leaves attributes it doesn't know about alone.
function playerView(player, index, state) {
  const flags = state.playerFlags[player.id] || { alive: true, invincible: false };
  let className = `player color-${index}`;
  if (!flags.alive) className += " dead";
  if (flags.invincible) className += " invincible";
  if (player.id === state.playerId) className += " me";

  return {
    tag: "div",
    attrs: { id: `player-${player.id}`, class: className },
    children: [{ tag: "span", attrs: { class: "name" }, children: [player.nickname] }],
  };
}