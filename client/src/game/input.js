// Keyboard -> "input" messages. We only send when something changes
// (key pressed or released), never every frame.

import { send } from "../socket.js";

const KEYS = {
  ArrowUp: "up",
  ArrowDown: "down",
  ArrowLeft: "left",
  ArrowRight: "right",
};

// Arrow keys being held, in the order they were pressed.
// The last one is the direction we're moving.
let held = [];

function onKeyDown(e) {
  if (e.target.tagName === "INPUT") return; // typing in the chat

  if (e.code === "Space") {
    e.preventDefault(); // stop the page from scrolling
    if (!e.repeat) send("input", { action: "bomb" });
    return;
  }

  const dir = KEYS[e.key];
  if (!dir) return;
  e.preventDefault();

  if (held.includes(dir)) return; // holding a key fires keydown again and again
  held.push(dir);
  send("input", { action: dir });
}

function onKeyUp(e) {
  const dir = KEYS[e.key];
  if (!dir) return;

  held = held.filter((d) => d !== dir);
  // Still holding another arrow? Go that way. Otherwise stop.
  send("input", { action: held.length > 0 ? held[held.length - 1] : "stop" });
}

// Switching tabs while holding a key means we never get the keyup.
function onBlur() {
  if (held.length === 0) return;
  held = [];
  send("input", { action: "stop" });
}

// After a respawn the server stops us, even if a key is still held.
export function resendDirection() {
  if (held.length > 0) send("input", { action: held[held.length - 1] });
}

export function startInput() {
  window.addEventListener("keydown", onKeyDown);
  window.addEventListener("keyup", onKeyUp);
  window.addEventListener("blur", onBlur);
}

export function stopInput() {
  window.removeEventListener("keydown", onKeyDown);
  window.removeEventListener("keyup", onKeyUp);
  window.removeEventListener("blur", onBlur);
  held = [];
}