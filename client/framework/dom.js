import { registerEvents } from "./events.js";
let focusTarget = null;

export function render(vnode) {
  const element = document.createElement(vnode.tag);

  const attribute = vnode.attrs || {};
  for (const [key, value] of Object.entries(attribute)) {
    setAttr(element, key, value);
  }

  if (vnode.events) {
    registerEvents(element, vnode.events);
  }

  const children = vnode.children || [];
  for (const child of children) {
    if (typeof child === "string" || typeof child === "number") {
      element.appendChild(document.createTextNode(child));
    } else if (!child) {
      continue;
    } else {
      element.appendChild(render(child));
    }
  }

  return element;
}

export function takeFocusTarget() {
  const el = focusTarget;
  focusTarget = null;
  return el;
}

export function patch(element, oldVnode, newVnode) {
  if (oldVnode.tag !== newVnode.tag) {
    const newElement = render(newVnode);
    element.replaceWith(newElement);
    return newElement;
  }

  const oldAttrs = oldVnode.attrs || {};
  const newAttrs = newVnode.attrs || {};

  for (const [key, value] of Object.entries(newAttrs)) {
    setAttr(element, key, value);
  }

  for (const key of Object.keys(oldAttrs)) {
    if (!(key in newAttrs)) {
      element.removeAttribute(key);
    }
  }

  const keep = (c) =>
    typeof c === "string" || typeof c === "number" || Boolean(c);
  const oldChildren = (oldVnode.children || []).filter(keep);
  const newChildren = (newVnode.children || []).filter(keep);

  const common = Math.min(oldChildren.length, newChildren.length);

  const isText = (c) => typeof c === "string" || typeof c === "number";

  for (let i = 0; i < common; i++) {
    const oldChild = oldChildren[i];
    const newChild = newChildren[i];
    const childEl = element.childNodes[i];

    if (isText(oldChild) && isText(newChild)) {
      childEl.nodeValue = newChild;
    } else if (!isText(oldChild) && !isText(newChild)) {
      patch(childEl, oldChild, newChild);
    } else {
      childEl.replaceWith(toNode(newChild));
    }
  }

  for (let i = common; i < newChildren.length; i++) {
    element.appendChild(toNode(newChildren[i]));
  }

  for (let i = common; i < oldChildren.length; i++) {
    element.lastChild.remove();
  }

  registerEvents(element, newVnode.events || {});
  return element;
}

function setAttr(element, key, value) {
  if (key === "autofocus") {
    if (value) {
      focusTarget = element;
    }
    return;
  }

  if (key === "checked" || key === "value") {
    element[key] = value;
  } else if (value === false) {
    element.removeAttribute(key);
  } else if (value === true) {
    element.setAttribute(key, "");
  } else {
    element.setAttribute(key, value);
  }
}

function toNode(child) {
  if (typeof child === "string" || typeof child === "number") {
    return document.createTextNode(child);
  }
  return render(child);
}
