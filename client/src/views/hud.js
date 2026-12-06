// Left side of the game screen: your card, the opponents, the controls.

const START_STATS = { alive: true, lives: 3, bombs: 1, range: 1, speed: 3 };
const MAX_LIVES = 3;

function statsFor(state, id) {
  return state.playerFlags[id] || START_STATS;
}

export function sidePanelView(state) {
  const me = state.gamePlayers.find((p) => p.id === state.playerId);
  const others = state.gamePlayers.filter((p) => p.id !== state.playerId);

  return {
    tag: "aside",
    attrs: { class: "side-panel" },
    children: [
      me ? youCard(me, state) : null,
      {
        tag: "div",
        attrs: { class: "panel opponents" },
        children: [
          { tag: "h3", children: ["Opponents"] },
          ...others.map((p) => opponentRow(p, state)),
        ],
      },
      controlsView(),
    ],
  };
}

function youCard(player, state) {
  const s = statsFor(state, player.id);
  const color = state.gamePlayers.indexOf(player);

  return {
    tag: "div",
    attrs: { class: `panel you-card color-${color}${s.alive ? "" : " out"}` },
    children: [
      { tag: "h3", children: ["You"] },
      { tag: "p", attrs: { class: "you-name" }, children: [player.nickname] },
      s.alive ? hearts(s.lives) : { tag: "p", attrs: { class: "out-text" }, children: ["You're out!"] },
      {
        tag: "div",
        attrs: { class: "stats" },
        children: [
          statRow("power-bomb", "Bombs", s.bombs),
          statRow("power-flame", "Range", s.range),
          statRow("power-speed", "Speed", s.speed),
        ],
      },
    ],
  };
}

function opponentRow(player, state) {
  const s = statsFor(state, player.id);
  const color = state.gamePlayers.indexOf(player);

  return {
    tag: "div",
    attrs: { class: `opponent color-${color}${s.alive ? "" : " out"}` },
    children: [
      { tag: "span", attrs: { class: "dot" } },
      { tag: "span", attrs: { class: "opponent-name" }, children: [player.nickname] },
      s.alive ? hearts(s.lives) : { tag: "span", attrs: { class: "out-text" }, children: ["OUT"] },
    ],
  };
}

// Always 3 hearts: full ones for lives left, faded ones for lives lost.
function hearts(lives) {
  const list = [];
  for (let i = 0; i < MAX_LIVES; i++) {
    list.push({ tag: "span", attrs: { class: i < lives ? "heart" : "heart lost" }, children: ["♥"] });
  }
  return { tag: "span", attrs: { class: "hearts" }, children: list };
}

function statRow(icon, label, value) {
  return {
    tag: "div",
    attrs: { class: "stat" },
    children: [
      { tag: "img", attrs: { src: `assets/${icon}.svg`, alt: "" } },
      { tag: "span", children: [label] },
      { tag: "strong", children: [String(value)] },
    ],
  };
}

function controlsView() {
  return {
    tag: "div",
    attrs: { class: "panel controls" },
    children: [
      { tag: "h3", children: ["Controls"] },
      {
        tag: "div",
        attrs: { class: "control" },
        children: [
          {
            tag: "div",
            attrs: { class: "arrow-keys" },
            children: [
              { tag: "kbd", attrs: { class: "key-up" }, children: ["↑"] },
              { tag: "kbd", children: ["←"] },
              { tag: "kbd", children: ["↓"] },
              { tag: "kbd", children: ["→"] },
            ],
          },
          { tag: "span", children: ["or"] },
          {
            tag: "div",
            attrs: { class: "arrow-keys" },
            children: [
              { tag: "kbd", attrs: { class: "key-up" }, children: ["W"] },
              { tag: "kbd", children: ["A"] },
              { tag: "kbd", children: ["S"] },
              { tag: "kbd", children: ["D"] },
            ],
          },
          { tag: "span", children: ["Move"] },
        ],
      },
      {
        tag: "div",
        attrs: { class: "control" },
        children: [
          { tag: "kbd", attrs: { class: "key-space" }, children: ["Space"] },
          { tag: "span", children: ["Drop bomb"] },
        ],
      },
    ],
  };
}