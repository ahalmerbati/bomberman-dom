// One WebSocket for the whole app.
// Other files use: connect() once, on(type, fn) to listen, send(type, data) to talk.

const handlers = {};
let ws = null;

export function connect({ onOpen, onClose }) {
  const protocol = location.protocol === "https:" ? "wss" : "ws";
  ws = new WebSocket(`${protocol}://${location.host}/ws`);

  ws.addEventListener("open", () => {
    if (onOpen) onOpen();
  });

  ws.addEventListener("close", () => {
    if (onClose) onClose();
  });

  ws.addEventListener("message", (event) => {
    let msg;
    try {
      msg = JSON.parse(event.data);
    } catch {
      console.warn("Bad message from server:", event.data);
      return;
    }

    const handler = handlers[msg.type];
    if (handler) {
      handler(msg.data);
    } else {
      console.log("No handler for", msg.type, msg.data);
    }
  });
}

export function on(type, handler) {
  handlers[type] = handler;
}

// Returns false when not connected, so the caller can show an error.
export function send(type, data) {
  if (ws === null || ws.readyState !== WebSocket.OPEN) {
    return false;
  }
  ws.send(JSON.stringify({ type, data }));
  return true;
}