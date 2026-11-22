import { render, takeFocusTarget, patch } from "./dom.js";
import { startEvents } from "./events.js";

let state = {};
let view = null;
let root = null;
let oldVnode = null;
let element = null;

export function mount(rootElement, initialState, viewFunction) {
  root = rootElement;
  startEvents(root);
  state = initialState;
  view = viewFunction;

  redraw();
}

export function setState(newStuff) {
  state = { ...state, ...newStuff };
  redraw();
}

export function getState() {
  return state;
}

function redraw() {
  const newVnode = view(state);

  if (oldVnode === null) {
    root.innerHTML = "";
    element = render(newVnode);
    root.appendChild(element);
  } else {
    element = patch(element, oldVnode, newVnode);
  }
  oldVnode = newVnode;

  const el = takeFocusTarget();
  if (el !== null) {
    el.focus();
  }
}
