// Things the user does (button clicks, Enter key).

import { setState, getState } from "../framework/index.js";
import { send } from "./socket.js";

export function joinGame() {
  const input = document.getElementById("nickname-input");
  const nickname = input.value.trim();

  if (nickname.length < 1 || nickname.length > 15) {
    setState({ error: "Nickname must be 1 to 15 characters." });
    return;
  }

  if (!send("join", { nickname })) {
    setState({ error: "Not connected to the server." });
    return;
  }

  setState({ nickname, error: "" });
}

export function sendChat() {
  const input = document.getElementById("chat-input");
  if (getState().screen === "game") input.blur();
  const text = input.value.trim();
  if (text === "") return;

  if (send("chat", { text })) {
    input.value = "";
    setState({ chatError: "" });
  }
}