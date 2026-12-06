// Keeps the chat scrolled to the newest message.

const NEAR = 60; // px from the bottom that still counts as "at the bottom"

export function isChatNearBottom() {
  const box = document.getElementById("chat-messages");
  if (!box) return true;
  return box.scrollHeight - box.scrollTop - box.clientHeight < NEAR;
}

export function scrollChatToBottom(force) {
  const box = document.getElementById("chat-messages");
  if (box && force) box.scrollTop = box.scrollHeight;
}

// A resize (rotating a phone, opening the keyboard) can leave the newest
// messages out of view, so jump back to them.
window.addEventListener("resize", () => scrollChatToBottom(true));