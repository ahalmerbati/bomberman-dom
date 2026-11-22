const handlers = new WeakMap();

const eventTypes = ["click", "dblclick", "keydown", "change", "blur"];

export function registerEvents(element, events) {
  handlers.set(element, events);
}

export function getHandlers(element) {
  return handlers.get(element);
}

export function startEvents(root) {
  for (const type of eventTypes) {
    root.addEventListener(
      type,
      (e) => {
        let current = e.target;
        while (current !== null) {
          const found = getHandlers(current);
          if (found !== undefined && found[e.type]) {
            found[e.type](e);
            return;
          }
          current = current.parentElement;
        }
      },
      true,
    );
  }
}
