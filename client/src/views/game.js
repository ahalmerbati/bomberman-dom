import { chatView } from "./chat.js";
import { sidePanelView } from "./hud.js";
import { TILE, TILE_CLASSES } from "../game/constants.js";

// Board border, in px (must match .board border-width in game.css).
const BORDER = 4;

// Three columns on wide screens: players panel | board | chat.
// game.css rearranges them for tablets and phones.
export function gameView(state) {
  // The board's real size in px. game.css uses it to size the board column.
  const rows = state.map.length;
  const cols = rows > 0 ? state.map[0].length : 0;
  const w = cols * TILE + BORDER * 2;
  const h = rows * TILE + BORDER * 2;

  return {
    tag: "article",
    attrs: { class: "screen game-screen", style: `--board-w: ${w}; --board-h: ${h}` },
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
          { tag: "p", attrs: { class: "key-hint" }, children: ["Arrows or WASD to move · Space to drop a bomb"] },
          touchControlsView(),
        ],
      },
      chatView(state),
    ],
  };
}

// The board is drawn at its real size (48px tiles) and scaled to fit
// .board-wrap by loop.js, so all the pixel maths in the game stays the same.
// The board has 4 layers on top of each other. Each layer is its own div
// so adding a bomb never shifts the players (the framework matches children by position).
// Players are the top layer: they are the only things on their own GPU layer,
// and anything drawn above them would need a GPU layer too.
function boardView(state) {
  return {
    tag: "div",
    attrs: { id: "board-wrap", class: "board-wrap" },
    children: [
      {
        tag: "div",
        attrs: { id: "board", class: "board" },
        children: [
          tilesLayer(state.map),
          { tag: "div", attrs: { class: "layer" }, children: state.explosions.map(flameView) },
          { tag: "div", attrs: { class: "layer" }, children: state.bombs.map(bombView) },
          {
            tag: "div",
            attrs: { class: "layer" },
            children: state.gamePlayers.map((p, i) => playerView(p, i, state)),
          },
          state.winner ? gameOverView(state) : null,
        ],
      },
    ],
  };
}

// On-screen buttons for phones and tablets (hidden when there's a mouse).
// input.js listens for presses on anything with data-dir / data-action.
function touchControlsView() {
  const pad = (dir, label, cls) => ({
    tag: "button",
    attrs: { type: "button", class: `pad-btn ${cls}`, "data-dir": dir, "aria-label": `Move ${dir}` },
    children: [label],
  });

  return {
    tag: "div",
    attrs: { class: "touch-controls", "aria-label": "Touch controls" },
    children: [
      {
        tag: "div",
        attrs: { class: "dpad" },
        children: [pad("up", "▲", "pad-up"), pad("left", "◀", "pad-left"), pad("right", "▶", "pad-right"), pad("down", "▼", "pad-down")],
      },
      {
        tag: "button",
        attrs: { type: "button", class: "bomb-btn", "data-action": "bomb", "aria-label": "Drop bomb" },
        children: [{ tag: "img", attrs: { src: "assets/bomb.svg", alt: "" } }],
      },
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

// Puts a bomb or flame on its tile.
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