// Smooth movement. The server sends positions 30 times a second,
// the screen draws 60 times a second, so each frame we slide every
// player a bit closer to where the server last said they are.
//
// Performance rules followed here:
// - one requestAnimationFrame loop, no setInterval
// - per frame we only change "transform" (compositor only: no layout, no paint)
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
    if (Math.abs(dx) > 1 || Math.abs(dy) > 1 || (Math.abs(dx) < 0.001 && Math.abs(dy) < 0.001)) {
      pos.x = target.x;
      pos.y = target.y;
    } else {
      pos.x += dx * 0.4;
      pos.y += dy * 0.4;
    }

    const transform = `translate(${pos.x * TILE}px, ${pos.y * TILE}px)`;
    if (written[id] === transform) continue; // didn't move: no style write at all

    const el = document.getElementById(`player-${id}`);
    if (el) {
      el.style.transform = transform;
      written[id] = transform;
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
  }
  if (observer && observedWrap) observer.unobserve(observedWrap);
  observedWrap = null;
}