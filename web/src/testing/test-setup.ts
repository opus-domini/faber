import { afterEach, vi } from "vite-plus/test";

// jsdom draws no page, so it has no scrolling. The router restores the scroll
// of each address, and here there is nothing to restore.
window.scrollTo = () => {};
Element.prototype.scrollIntoView = function () {};

// Nor does any element change its size.
window.ResizeObserver = class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

// It has no width either. Every query of the media answers no, as on a wide desk.
window.matchMedia = (media) => ({
  media,
  matches: false,
  onchange: null,
  addListener() {},
  removeListener() {},
  addEventListener() {},
  removeEventListener() {},
  dispatchEvent: () => false,
});

// jsdom has no top layer. The browser suite exercises popover positioning
// and native dismissal.
HTMLElement.prototype.showPopover = function () {
  this.style.display = "block";
};
HTMLElement.prototype.hidePopover = function () {
  this.style.display = "none";
};

// jsdom has the element of a dialog without its methods: these open and close
// it as the attribute the browser sets.
HTMLDialogElement.prototype.showModal = function () {
  this.setAttribute("open", "");
};
HTMLDialogElement.prototype.close = function () {
  this.removeAttribute("open");
};

// A test serves the answers it needs with serve(), and no request leaves.
afterEach(() => {
  vi.unstubAllGlobals();
});
