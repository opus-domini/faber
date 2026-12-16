import { createMemoryHistory, createRootRoute, createRouter } from "@tanstack/react-router";
import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import { followHistory, revealInColumn, revealLater, useReveal } from "./place";

const frame = () => new Promise<void>((done) => requestAnimationFrame(() => done()));

function element(top: number): HTMLElement {
  const it = document.createElement("p");
  document.body.append(it);
  it.getBoundingClientRect = () => new DOMRect(0, top, 100, 20);
  return it;
}

describe("the place of the reader", () => {
  afterEach(() => {
    document.body.innerHTML = "";
    vi.restoreAllMocks();
  });

  it("brings the line of a record to the top in the next frame, unless called off", async () => {
    const line = element(4000);
    const scroll = vi.spyOn(line, "scrollIntoView");
    revealLater(() => line, "start");
    expect(scroll).not.toHaveBeenCalled();
    await frame();
    expect(scroll).toHaveBeenCalledWith({ block: "start" });
    scroll.mockClear();
    revealLater(() => line, "start")();
    await frame();
    expect(scroll).not.toHaveBeenCalled();
  });

  it("brings a row that is off the screen to the middle, and leaves one on it", async () => {
    const off = element(window.innerHeight + 200);
    const on = element(200);
    const offScroll = vi.spyOn(off, "scrollIntoView");
    const onScroll = vi.spyOn(on, "scrollIntoView");
    revealLater(() => off, "center");
    revealLater(() => on, "center");
    await frame();
    expect(offScroll).toHaveBeenCalledWith({ block: "center" });
    expect(onScroll).not.toHaveBeenCalled();
  });

  it("leaves the page where the router puts it after Back and Forward, and reveals again after a new address", async () => {
    const history = createMemoryHistory({ initialEntries: ["/a"] });
    const router = createRouter({ routeTree: createRootRoute(), history });
    const stop = followHistory(router);
    const line = element(4000);
    const scroll = vi.spyOn(line, "scrollIntoView");
    history.push("/b");
    history.back();
    revealLater(() => line, "start");
    await frame();
    expect(scroll).not.toHaveBeenCalled();
    history.forward();
    revealLater(() => line, "start");
    await frame();
    expect(scroll).not.toHaveBeenCalled();
    history.push("/c");
    revealLater(() => line, "start");
    await frame();
    expect(scroll).toHaveBeenCalledOnce();
    stop();
  });

  it("brings a row the view opened by itself only where its detail stands beside the list", async () => {
    function List({ opened }: { opened: boolean }) {
      useReveal("row", "center", opened);
      return null;
    }
    const row = element(window.innerHeight + 200);
    row.id = "row";
    const scroll = vi.spyOn(row, "scrollIntoView");
    // On a phone the detail is not drawn beside the list.
    const detail = document.createElement("div");
    detail.setAttribute("data-detail-column", "");
    document.body.append(detail);
    render(<List opened />);
    await frame();
    expect(scroll).not.toHaveBeenCalled();
    cleanup();
    // On a desk it is, and a row the address chose is brought either way.
    detail.getClientRects = () => [new DOMRect(0, 0, 400, 400)] as unknown as DOMRectList;
    render(<List opened />);
    await frame();
    expect(scroll).toHaveBeenCalledOnce();
    cleanup();
    detail.remove();
    render(<List opened={false} />);
    await frame();
    expect(scroll).toHaveBeenCalledTimes(2);
    cleanup();
  });

  it("brings an entry out of its column's sight to the middle of the column, and leaves the page", async () => {
    const column = document.createElement("aside");
    column.className = "pinned";
    document.body.append(column);
    column.getBoundingClientRect = () => new DOMRect(0, 100, 200, 400);
    const entry = document.createElement("a");
    column.append(entry);
    entry.getBoundingClientRect = () => new DOMRect(0, 900, 200, 40);
    const page = vi.spyOn(entry, "scrollIntoView");
    revealInColumn(() => entry);
    expect(column.scrollTop).toBe(0);
    await frame();
    // 900 - 100 - (400 - 40) / 2: the entry ends at the middle of the column.
    expect(column.scrollTop).toBe(620);
    expect(page).not.toHaveBeenCalled();
    entry.getBoundingClientRect = () => new DOMRect(0, 200, 200, 40);
    revealInColumn(() => entry);
    await frame();
    expect(column.scrollTop).toBe(620);
  });
});
