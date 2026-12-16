import { createMemoryHistory, createRootRoute, createRouter } from "@tanstack/react-router";
import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import { createNavigation, NavigationContext, useReveal } from "./place";
import { keepFocus } from "./focus";

const frame = () => new Promise<void>((done) => requestAnimationFrame(() => done()));

function element(top: number): HTMLElement {
  const line = document.createElement("p");
  document.body.append(line);
  line.getBoundingClientRect = () => new DOMRect(0, top, 100, 20);
  return line;
}

describe("the place of the reader", () => {
  const { revealLater, revealInColumn } = createNavigation();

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
    const navigation = createNavigation();
    const stop = keepFocus(router, navigation);
    const line = element(4000);
    const scroll = vi.spyOn(line, "scrollIntoView");
    history.push("/b");
    history.back();
    navigation.revealLater(() => line, "start");
    await frame();
    expect(scroll).not.toHaveBeenCalled();
    const another = element(4000);
    const otherScroll = vi.spyOn(another, "scrollIntoView");
    createNavigation().revealLater(() => another, "start");
    await frame();
    expect(otherScroll).toHaveBeenCalledOnce();
    history.forward();
    navigation.revealLater(() => line, "start");
    await frame();
    expect(scroll).not.toHaveBeenCalled();
    history.push("/c");
    navigation.revealLater(() => line, "start");
    await frame();
    expect(scroll).toHaveBeenCalledOnce();
    stop();
  });

  it("brings a row the view opened by itself only where its detail stands beside the list", async () => {
    function List({ opened }: { opened: boolean }) {
      return (
        <NavigationContext value={createNavigation()}>
          <Row opened={opened} />
        </NavigationContext>
      );
    }
    function Row({ opened }: { opened: boolean }) {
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

  // column is a column that scrolls on its own, from top to bottom on the screen, and
  // holds an entry at 40 px tall whose place follows the scroll of the column. A column at
  // its end scrolls no further.
  function column(top: number, bottom: number, at: number, end = Infinity) {
    const box = document.createElement("aside");
    box.className = "pinned";
    document.body.append(box);
    box.getBoundingClientRect = () => new DOMRect(0, top, 200, bottom - top);
    let scrolled = 0;
    Object.defineProperty(box, "scrollTop", {
      get: () => scrolled,
      set: (value: number) => {
        scrolled = Math.min(Math.max(value, 0), end);
      },
    });
    const entry = document.createElement("a");
    box.append(entry);
    entry.getBoundingClientRect = () => new DOMRect(0, at - scrolled, 200, 40);
    return { box, entry, page: vi.spyOn(entry, "scrollIntoView") };
  }

  it("brings an entry out of its column's sight to the middle of the column, and leaves the page", async () => {
    const { box, entry, page } = column(100, 500, 900);
    revealInColumn(() => entry);
    expect(box.scrollTop).toBe(0);
    await frame();
    // 900 - 100 - (400 - 40) / 2: the entry ends at the middle of the column.
    expect(box.scrollTop).toBe(620);
    expect(page).not.toHaveBeenCalled();
    revealInColumn(() => entry);
    await frame();
    expect(box.scrollTop).toBe(620);
  });

  it("counts only the part of a column on the screen as in sight", async () => {
    // The column reaches 300 px below the window.
    const { box, entry, page } = column(100, innerHeight + 300, innerHeight + 100);
    revealInColumn(() => entry);
    await frame();
    // The entry ends at the middle of what the window shows of the column.
    expect(box.scrollTop).toBe(innerHeight + 100 - 100 - (innerHeight - 100 - 40) / 2);
    expect(page).not.toHaveBeenCalled();
  });

  it("moves the page as little as shows an entry the column cannot bring up", async () => {
    // The column is at its end, and the entry stays below the window.
    const { box, entry, page } = column(100, innerHeight + 300, innerHeight + 100, 0);
    revealInColumn(() => entry);
    await frame();
    expect(box.scrollTop).toBe(0);
    expect(page).toHaveBeenCalledWith({ block: "nearest" });
  });
});
