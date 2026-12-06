// Smooth movement. The server sends positions 30 times a second,
// the screen draws 60 times a second, so each frame we slide every
// player a bit closer to where the server last said they are.
//
// Performance rules followed here:
// - one requestAnimationFrame loop, no setInterval
// - per frame we only change "transform" (compositor only: no layout, no paint)
//   and, a few times a second, the sprite frame (repaints just that 48px player)
// - we only write when a player actually moved
// - we never read layout inside the loop (board size comes from a ResizeObserver)

import { TILE } from "./constants.js";

const targets = {}; // where the server says each player is: { p1: { x, y } }
const shown = {}; // where we are drawing each player right now
const written = {}; // last transform we wrote for each player, to skip repeats
let running = false;

// ---------- Board scaling ----------
// The board is drawn at full size (48px tiles) and scaled to fill .board-wrap.
// A ResizeObserver tells us when the wrap changes size (window resize, phone
// rotation), so the game loop never has to measure anything.

let observer = null;
let observedWrap = null;

function applyScale(wrapWidth) {
  const board = document.getElementById("board");
  if (!board || !board.offsetWidth) return;
  board.style.transform = `scale(${wrapWidth / board.offsetWidth})`;
}

// Called when the game screen appears (the board element is new each game).
export function fitBoard() {
  const wrap = document.getElementById("board-wrap");
  if (!wrap || wrap === observedWrap) return;

  if (!observer) {
    observer = new ResizeObserver((entries) => {
      for (const entry of entries) applyScale(entry.contentRect.width);
    });
  }
  if (observedWrap) observer.unobserve(observedWrap);
  observedWrap = wrap;
  observer.observe(wrap);
  applyScale(wrap.clientWidth); // first fit right away, before the first paint
}

// ---------- FPS meter (open the game with ?fps in the URL) ----------
// Shows frames per second and the slowest frame of the last second.
// Updates its text once a second only, so it barely costs anything itself.

const showFps = new URLSearchParams(location.search).has("fps");
let fpsBox = null;
let frames = 0;
let lastFrameTime = 0;
let secondStart = 0;
let worstFrame = 0;

function measure(now) {
  if (!fpsBox) {
    fpsBox = document.createElement("div");
    fpsBox.className = "fps-meter";
    document.body.appendChild(fpsBox);
    secondStart = now;
  }
  if (lastFrameTime) worstFrame = Math.max(worstFrame, now - lastFrameTime);
  lastFrameTime = now;
  frames++;

  if (now - secondStart >= 1000) {
    const fps = Math.round((frames * 1000) / (now - secondStart));
    fpsBox.textContent = `${fps} fps · slowest ${worstFrame.toFixed(1)} ms`;
    fpsBox.classList.toggle("slow", worstFrame > 20);
    frames = 0;
    worstFrame = 0;
    secondStart = now;
  }
}

// ---------- Movement ----------

export function setTargets(players) {
  for (const p of players) {
    targets[p.id] = { x: p.x, y: p.y };
    if (!shown[p.id]) {
      shown[p.id] = { x: p.x, y: p.y };
    }
  }
}

// ---------- Sprite frames ----------
// Each player sheet (assets/player-N.svg) is a 4x4 grid of 48px frames:
// columns are stand, walk 1, walk 2, drop bomb; rows are down, up, left, right.
// We show a frame by moving the sheet behind the player's box (background-position).

const ROWS = { down: 0, up: 1, left: 2, right: 3 };
const WALK = [1, 0, 2, 0]; // walk 1, stand, walk 2, stand, then again
const STEP_MS = 120; // how long each walking frame stays on screen
const DROP_MS = 250; // how long the "drop bomb" frame stays on screen

const facing = {}; // which way each player looks: { p1: "down" }
const dropUntil = {}; // until when each player shows the "drop bomb" frame
const writtenFrame = {}; // last background-position we wrote, to skip repeats

// Called by messages.js when a new bomb appears.
export function showDrop(id) {
  dropUntil[id] = performance.now() + DROP_MS;
}

function spriteFrame(id, dx, dy, walking, now) {
  if (walking) {
    if (Math.abs(dx) > Math.abs(dy)) facing[id] = dx > 0 ? "right" : "left";
    else facing[id] = dy > 0 ? "down" : "up";
  }
  const row = ROWS[facing[id] || "down"];

  let col = 0; // standing still
  if (now < (dropUntil[id] || 0)) col = 3;
  else if (walking) col = WALK[Math.floor(now / STEP_MS) % WALK.length];

  return `${-col * TILE}px ${-row * TILE}px`;
}

function frame(now) {
  if (!running) return;
  if (showFps) measure(now);

  for (const id in targets) {
    const target = targets[id];
    const pos = shown[id];

    // More than a tile away (like a respawn) or nearly there: jump to it.
    // Otherwise slide 40% of the way.
    const dx = target.x - pos.x;
    const dy = target.y - pos.y;
    const jump = Math.abs(dx) > 1 || Math.abs(dy) > 1;
    const arrived = Math.abs(dx) < 0.001 && Math.abs(dy) < 0.001;
    if (jump || arrived) {
      pos.x = target.x;
      pos.y = target.y;
    } else {
      pos.x += dx * 0.4;
      pos.y += dy * 0.4;
    }

    const transform = `translate(${pos.x * TILE}px, ${pos.y * TILE}px)`;
    const sprite = spriteFrame(id, dx, dy, !jump && !arrived, now);
    if (written[id] === transform && writtenFrame[id] === sprite) continue; // nothing changed: no style write

    const el = document.getElementById(`player-${id}`);
    if (!el) continue;
    if (written[id] !== transform) {
      el.style.transform = transform;
      written[id] = transform;
    }
    if (writtenFrame[id] !== sprite) {
      el.style.backgroundPosition = sprite;
      writtenFrame[id] = sprite;
    }
  }

  requestAnimationFrame(frame);
}

export function startLoop() {
  if (running) return;
  running = true;
  requestAnimationFrame(frame);
}

export function stopLoop() {
  running = false;
  for (const id in targets) {
    delete targets[id];
    delete shown[id];
    delete written[id];
    delete writtenFrame[id];
    delete facing[id];
    delete dropUntil[id];
  }
  if (observer && observedWrap) observer.unobserve(observedWrap);
  observedWrap = null;
}