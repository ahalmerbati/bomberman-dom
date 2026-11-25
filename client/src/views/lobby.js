import { chatView } from "./chat.js";

export function lobbyView(state) {
  return {
    tag: "section",
    attrs: { class: "screen lobby-screen" },
    children: [
      {
        tag: "div",
        attrs: { class: "panel lobby-panel" },
        children: [
          { tag: "h2", children: ["Waiting room"] },
          {
            tag: "p",
            attrs: { class: "counter" },
            children: [`Players: ${state.players.length} / 4`],
          },
          {
            tag: "ul",
            attrs: { class: "player-list" },
            children: state.players.map((p) => playerItem(p, state.playerId)),
          },
          { tag: "p", attrs: { class: "timer" }, children: [timerText(state)] },
        ],
      },
      chatView(state),
    ],
  };
}

function playerItem(player, myId) {
  const isMe = player.id === myId;
  return {
    tag: "li",
    attrs: { class: isMe ? "me" : "" },
    children: [isMe ? `${player.nickname} (you)` : player.nickname],
  };
}

function timerText(state) {
  const t = state.timer;
  if (t && t.phase === "waiting") return `Waiting for more players... ${t.secondsLeft}s`;
  if (t && t.phase === "countdown") return `Game starts in ${t.secondsLeft}s`;
  if (state.players.length < 2) return "Waiting for at least 2 players...";
  return "Waiting...";
}
