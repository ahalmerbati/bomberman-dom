// Keyboard -> "input" messages. We only send when something changes
// (key pressed or released), never every frame.

import { send } from "../socket.js";

// Arrow keys and WASD both move. We use e.code (the physical key), so WASD
// still works with Caps Lock on or on AZERTY / non-English keyboard layouts.
const KEYS = {
  ArrowUp: "up",
  ArrowDown: "down",
  ArrowLeft: "left",
  ArrowRight: "right",
  KeyW: "up",
  KeyS: "down",
  KeyA: "left",
  KeyD: "right",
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

  const dir = KEYS[e.code];
  if (!dir) return;
  e.preventDefault();
  press(dir);
}

function onKeyUp(e) {
  const dir = KEYS[e.code];
  if (!dir) return;
  release(dir);
}

// Shared by the keyboard and the on-screen buttons.
function press(dir) {
  if (held.includes(dir)) return; // holding a key fires keydown again and again
  held.push(dir);
  send("input", { action: dir });
}

function release(dir) {
  if (!held.includes(dir)) return;
  held = held.filter((d) => d !== dir);
  // Still holding another arrow? Go that way. Otherwise stop.
  send("input", { action: held.length > 0 ? held[held.length - 1] : "stop" });
}

// On-screen buttons (phones and tablets). Pointer capture keeps the
// press going even if the finger slides a bit off the button.
const touching = new Map(); // pointerId -> button

function onPointerDown(e) {
  const btn = e.target.closest("[data-dir], [data-action]");
  if (!btn) return;
  e.preventDefault();
  btn.classList.add("pressed");

  if (btn.dataset.action === "bomb") {
    send("input", { action: "bomb" });
    touching.set(e.pointerId, btn);
    return;
  }

  touching.set(e.pointerId, btn);
  if (btn.setPointerCapture) btn.setPointerCapture(e.pointerId);
  press(btn.dataset.dir);
}

function onPointerUp(e) {
  const btn = touching.get(e.pointerId);
  if (!btn) return;
  touching.delete(e.pointerId);
  btn.classList.remove("pressed");
  if (btn.dataset.dir) release(btn.dataset.dir);
}

// Stops the long-press menu on the buttons.
function onContextMenu(e) {
  if (e.target.closest(".touch-controls")) e.preventDefault();
}

// Switching tabs while holding a key means we never get the keyup.
function onBlur() {
  for (const btn of touching.values()) btn.classList.remove("pressed");
  touching.clear();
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
  window.addEventListener("pointerdown", onPointerDown);
  window.addEventListener("pointerup", onPointerUp);
  window.addEventListener("pointercancel", onPointerUp);
  window.addEventListener("contextmenu", onContextMenu);
}

export function stopInput() {
  window.removeEventListener("keydown", onKeyDown);
  window.removeEventListener("keyup", onKeyUp);
  window.removeEventListener("blur", onBlur);
  window.removeEventListener("pointerdown", onPointerDown);
  window.removeEventListener("pointerup", onPointerUp);
  window.removeEventListener("pointercancel", onPointerUp);
  window.removeEventListener("contextmenu", onContextMenu);
  touching.clear();
  held = [];
}