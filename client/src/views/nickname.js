import { joinGame } from "../actions.js";

export function nicknameView(state) {
  return {
    tag: "main",
    attrs: { class: "screen nickname-screen" },
    children: [
      { tag: "h1", children: ["Bomberman DOM"] },
      {
        tag: "input",
        attrs: {
          id: "nickname-input",
          type: "text",
          maxlength: 15,
          placeholder: "Enter a nickname",
          autocomplete: "off",
          autofocus: true,
        },
        events: {
          keydown: (e) => {
            if (e.key === "Enter") joinGame();
          },
        },
      },
      {
        tag: "button",
        attrs: { disabled: !state.connected },
        events: { click: joinGame },
        children: ["Join"],
      },
      state.connected
        ? null
        : { tag: "p", attrs: { class: "info" }, children: ["Connecting to server..."] },
      state.error
        ? { tag: "p", attrs: { class: "error" }, children: [state.error] }
        : null,
    ],
  };
}
