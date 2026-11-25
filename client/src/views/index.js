import { nicknameView } from "./nickname.js";
import { lobbyView } from "./lobby.js";
import { gameView } from "./game.js";

export function view(state) {
  if (state.screen === "lobby") return lobbyView(state);
  if (state.screen === "game") return gameView(state);
  return nicknameView(state);
}
