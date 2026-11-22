const routes = {};

export function addRoute(path, handler) {
  routes[path] = handler;
}

function handleRoute() {
  const path = location.hash.slice(1) || "/";
  const handler = routes[path];
  if (handler) {
    handler();
  }
}

export function startRouter() {
  window.addEventListener("hashchange", handleRoute);
  handleRoute();
}
