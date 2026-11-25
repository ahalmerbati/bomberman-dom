import { chatView } from "./chat.js";

export function gameView(state) {
  return {
    tag: "article",
    attrs: { class: "screen game-screen" },
    children: [
      { tag: "h2", children: ["Game started!"] },
      { tag: "p", attrs: { class: "info" }, children: ["placeholdermap"] },
      chatView(state),
    ],
  };
}
