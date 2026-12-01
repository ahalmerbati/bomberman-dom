// Smooth movement. The server sends positions 30 times a second,
// the screen draws 60 times a second, so each frame we slide every
// player a bit closer to where the server last said they are.

import { TILE } from "./constants.js";

const targets = {}; // where the server says each player is: { p1: { x, y } }
const shown = {}; // where we are drawing each player right now
let running = false;

export function setTargets(players) {
  for (const p of players) {
    targets[p.id] = { x: p.x, y: p.y };
    if (!shown[p.id]) {
      shown[p.id] = { x: p.x, y: p.y };
    }
  }
}

function frame() {
  if (!running) return;

  for (const id in targets) {
    const target = targets[id];
    const pos = shown[id];

    // More than a tile away (like a respawn): jump there instead of sliding.
    if (Math.abs(target.x - pos.x) > 1 || Math.abs(target.y - pos.y) > 1) {
      pos.x = target.x;
      pos.y = target.y;
    } else {
      pos.x += (target.x - pos.x) * 0.4;
      pos.y += (target.y - pos.y) * 0.4;
    }

    const el = document.getElementById(`player-${id}`);
    if (el) {
      el.style.transform = `translate(${pos.x * TILE}px, ${pos.y * TILE}px)`;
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
  }
}