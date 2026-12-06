import { sendChat } from "../actions.js";

// Chat panel used in the lobby and in the game.
export function chatView(state) {
  const people = state.screen === "game" ? state.gamePlayers : state.players;

  return {
    tag: "section",
    attrs: { class: "panel chat", "aria-label": "Chat" },
    children: [
      {
        tag: "header",
        attrs: { class: "chat-header" },
        children: [
          { tag: "h2", attrs: { class: "chat-title" }, children: ["Chat"] },
          {
            tag: "span",
            attrs: { class: "chat-online" },
            children: [`${people.length} ${people.length === 1 ? "player" : "players"}`],
          },
        ],
      },
      {
        tag: "div",
        attrs: { id: "chat-messages", class: "chat-messages", role: "log", "aria-live": "polite" },
        children:
          state.messages.length === 0
            ? [emptyView()]
            : state.messages.map((m, i) => messageView(m, state.messages[i - 1], state, people)),
      },
      {
        tag: "div",
        attrs: { class: "chat-input" },
        children: [
          {
            tag: "input",
            attrs: {
              id: "chat-input",
              type: "text",
              maxlength: 300,
              placeholder: "Type a message…",
              autocomplete: "off",
              enterkeyhint: "send",
              "aria-label": "Chat message",
            },
            events: {
              keydown: (e) => {
                if (e.key === "Enter") sendChat();
              },
            },
          },
          {
            tag: "button",
            attrs: { type: "button", "aria-label": "Send message" },
            events: { click: sendChat },
            children: ["Send"],
          },
        ],
      },
      state.chatError
        ? { tag: "p", attrs: { class: "chat-error", role: "alert" }, children: [state.chatError] }
        : {
            tag: "p",
            attrs: { class: "chat-hint" },
            children: [state.screen === "game" ? "Enter to send, then you're back in the game" : "Press Enter to send"],
          },
    ],
  };
}

function emptyView() {
  return {
    tag: "div",
    attrs: { class: "chat-empty" },
    children: [{ tag: "strong", children: ["Welcome to the chat room"] }],
  };
}

function messageView(m, prev, state, people) {
  const mine = m.from === state.nickname;
  const grouped = prev !== undefined && prev.from === m.from;
  const index = people.findIndex((p) => p.nickname === m.from);
  const color = index >= 0 ? ` color-${index}` : "";

  let className = `msg${color}`;
  if (mine) className += " mine";
  if (grouped) className += " grouped";

  const body = [];
  if (!mine && !grouped) body.push({ tag: "span", attrs: { class: "msg-author" }, children: [m.from] });
  body.push({ tag: "p", attrs: { class: "msg-text" }, children: [m.text] });

  return {
    tag: "div",
    attrs: { class: className },
    children: [
      mine || grouped
        ? null
        : { tag: "span", attrs: { class: "avatar", "aria-hidden": "true" }, children: [initial(m.from)] },
      { tag: "div", attrs: { class: "msg-body" }, children: body },
    ],
  };
}

function initial(name) {
  return Array.from(name || "?")[0];
}