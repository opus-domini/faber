import { afterEach, vi } from "vite-plus/test";

// jsdom draws no page, so it has no scrolling. The router restores the scroll
// of each address, and here there is nothing to restore.
window.scrollTo = () => {};

// A test serves the answers it needs with serve(), and no request leaves.
afterEach(() => {
  vi.unstubAllGlobals();
});
