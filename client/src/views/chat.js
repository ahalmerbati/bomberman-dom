import { sendChat } from "../actions.js";

export function chatView(state) {
  return {
    tag: "div",
    attrs: { class: "panel chat" },
    children: [
      {
        tag: "div",
        attrs: { id: "chat-messages", class: "chat-messages" },
        children: state.messages.map((m) => ({
          tag: "p",
          children: [{ tag: "strong", children: [`${m.from}: `] }, m.text],
        })),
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
              placeholder: "Say something...",
              autocomplete: "off",
            },
            events: {
              keydown: (e) => {
                if (e.key === "Enter") sendChat();
              },
            },
          },
          { tag: "button", events: { click: sendChat }, children: ["Send"] },
        ],
      },
      state.chatError
        ? { tag: "p", attrs: { class: "error" }, children: [state.chatError] }
        : null,
    ],
  };
}
