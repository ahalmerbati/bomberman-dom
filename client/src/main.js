import { mount, setState, getState } from "../framework/index.js";
import { connect, on } from "./socket.js";
import { view } from "./views/index.js";
import { listenForGame } from "./game/messages.js";
import { stopInput } from "./game/input.js";
import { stopLoop } from "./game/loop.js";
import { scrollChatToBottom, isChatNearBottom } from "./chatScroll.js";

const JOIN_ERRORS = {
  nickname_taken: "That nickname is already taken.",
  nickname_invalid: "Nickname must be 1 to 15 characters.",
  room_full: "The room is full (4 players).",
  game_in_progress: "A game is already running. Try again in a bit.",
};

mount(
  document.getElementById("app"),
  {
    screen: "nickname",
    connected: false,
    error: "",
    playerId: null,
    nickname: "",
    players: [],
    timer: null,
    messages: [],
    chatError: "",
    map: [],
    gamePlayers: [],
    playerFlags: {},
    bombs: [],
    explosions: [],
    winner: null,
  },
  view,
);


on("join_ok", (data) => {
  setState({ screen: "lobby", playerId: data.playerId, error: "" });
});

on("join_error", (data) => {
  setState({ error: JOIN_ERRORS[data.reason] || `Could not join: ${data.reason}` });
});

on("lobby_update", (data) => {
  setState({ players: data.players });
});

on("timer", (data) => {
  setState({ timer: data.phase === "cancelled" ? null : data });
});

on("chat", (data) => {
  // Stay where the reader is if they scrolled up, unless it's our own message.
  const follow = isChatNearBottom() || data.from === getState().nickname;
  const messages = [...getState().messages, data].slice(-100);
  setState({ messages });
  scrollChatToBottom(follow);
});

on("chat_error", (data) => {
  setState({ chatError: `Message not sent: ${data.reason}` });
});


listenForGame();


function start() {
  connect({
    onOpen: () => setState({ connected: true }),
    onClose: () => {
      stopInput();
      stopLoop();
      const wasPlaying = getState().screen !== "nickname";
      setState({
        connected: false,
        screen: "nickname",
        error: wasPlaying ? "Lost connection to the server." : "",
        players: [],
        timer: null,
        messages: [],
      });
      setTimeout(start, 1000);
    },
  });
}

start();