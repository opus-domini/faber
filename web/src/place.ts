import { useEffect } from "react";
import type { AnyRouter, RouterHistory } from "@tanstack/react-router";

type Change = Parameters<Parameters<RouterHistory["subscribe"]>[0]>[0];

// The place of the reader in a view. Back and Forward return to an entry at
// the place the reader left it, which the router restores. Any other arrival
// shows the element the address chooses: the line of a record, the row of a
// list.

let traversed = false;

// followHistory notes whether the history moved by Back, Forward or a jump,
// rather than to a new address.
export function followHistory(router: AnyRouter): () => void {
  return router.history.subscribe(({ action }: Change) => {
    traversed = action.type === "BACK" || action.type === "FORWARD" || action.type === "GO";
  });
}

// shown tells whether an element is on the screen whole: under the tabs that
// stay at the top, and inside every column that scrolls on its own.
function shown(element: Element): boolean {
  const box = element.getBoundingClientRect();
  if (box.width === 0 && box.height === 0) {
    return true;
  }
  let top = parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) || 0;
  let bottom = window.innerHeight;
  for (let parent = element.parentElement; parent; parent = parent.parentElement) {
    const { overflowY } = getComputedStyle(parent);
    if (overflowY === "auto" || overflowY === "scroll") {
      const frame = parent.getBoundingClientRect();
      top = Math.max(top, frame.top);
      bottom = Math.min(bottom, frame.bottom);
    }
  }
  return box.top >= top && box.bottom <= bottom;
}

// revealLater brings the element find gives into view, unless Back or Forward
// led here. The router places the page when the view is drawn, so the element
// is brought after that, in the next frame. "start" puts it at the top, for a
// line of a record; "center" brings a row that is not on the screen to the
// middle, and leaves one that is. It gives the way to call it off.
export function revealLater(
  find: () => Element | null | undefined,
  block: "start" | "center",
): () => void {
  if (traversed) {
    return () => {};
  }
  const frame = requestAnimationFrame(() => {
    const element = find();
    if (element && (block === "start" || !shown(element))) {
      element.scrollIntoView({ block });
    }
  });
  return () => cancelAnimationFrame(frame);
}

// revealInColumn brings the element find gives to the middle of the column
// that scrolls on its own beside the page, when it is out of the column's
// sight, and leaves the page where it is. Like revealLater, it waits for the
// router to place the page and its columns, and Back or Forward keep the place
// the reader left. It gives the way to call it off.
export function revealInColumn(find: () => Element | null | undefined): () => void {
  if (traversed) {
    return () => {};
  }
  const frame = requestAnimationFrame(() => {
    const element = find();
    const column = element?.closest(".pinned");
    if (!element || !column) {
      return;
    }
    const box = column.getBoundingClientRect();
    const place = element.getBoundingClientRect();
    if (place.top < box.top || place.bottom > box.bottom) {
      column.scrollTop += place.top - box.top - (box.height - place.height) / 2;
    }
  });
  return () => cancelAnimationFrame(frame);
}

// useReveal brings the element with the ID into view each time the address
// chooses another. A row the view opened by itself, with no choice in the
// address, is brought only where its detail stands beside the list, on a
// desk: on a phone the list stands alone, and nothing in it is chosen.
export function useReveal(id: string | undefined, block: "start" | "center", opened = false) {
  useEffect(
    () =>
      id
        ? revealLater(() => (opened && !besideShown() ? null : document.getElementById(id)), block)
        : undefined,
    [id, block, opened],
  );
}

// besideShown tells whether a detail stands beside the list.
function besideShown(): boolean {
  return (document.querySelector("[data-detail-column]")?.getClientRects().length ?? 0) > 0;
}
