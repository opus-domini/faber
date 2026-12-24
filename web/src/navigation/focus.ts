import type { AnyRouter, RouterHistory } from "@tanstack/react-router";

import type { Navigation } from "./place";

type Change = Parameters<Parameters<RouterHistory["subscribe"]>[0]>[0];

// keepFocus keeps, for each entry of the history, the ID of the element that
// had the focus when the reader left it, and gives the focus back after the
// view of that entry is drawn again by Back or Forward. A new view gives the
// focus to its title. A choice within a view leaves the focus where it is,
// unless the element that had it is gone or no longer shown: a link of a detail
// that opened another one gives it to the title of that one. The first drawing
// of a page moves nothing. The focus never scrolls: the router restores the
// place.
export function keepFocus(router: AnyRouter, navigation: Navigation): () => void {
  const kept = new Map<string, string>();
  const keyOf = (state: { __TSR_key?: string; key?: string }) => state.__TSR_key ?? state.key ?? "";
  let current = keyOf(router.history.location.state);
  let fromDetail = false;

  const stopHistory = router.history.subscribe(({ location, action }: Change) => {
    const active = document.activeElement;
    if (active instanceof HTMLElement && active.id) {
      kept.set(current, active.id);
    } else {
      kept.delete(current);
    }
    current = keyOf(location.state);
    fromDetail = Boolean(active?.closest("[data-detail-column]"));
    navigation.moved = true;
    navigation.traversed =
      action.type === "BACK" || action.type === "FORWARD" || action.type === "GO";
    navigation.returnFocus = navigation.traversed ? (kept.get(current) ?? "") : "";
  });

  const stopRendered = router.subscribe("onRendered", (event) => {
    if (!event.fromLocation || !event.hrefChanged) {
      return;
    }
    const title = document.getElementById("view-title");
    if (navigation.traversed) {
      const id = navigation.returnFocus;
      const element = id ? document.getElementById(id) : null;
      element?.focus({ preventScroll: true });
      // A resize can leave the old control in the page but hidden, so it
      // cannot take focus. Give the reader the same start as for a new view.
      if (!element || document.activeElement !== element) {
        title?.focus({ preventScroll: true });
      }
      return;
    }
    const active = document.activeElement;
    if (
      event.pathChanged ||
      !active ||
      active === document.body ||
      !active.isConnected ||
      active.getClientRects().length === 0
    ) {
      const detail = document.querySelector<HTMLElement>("[data-detail-column] h3");
      if (detail && fromDetail && !event.pathChanged) {
        detail.tabIndex = -1;
        detail.focus({ preventScroll: true });
      }
      if (!detail || document.activeElement !== detail) title?.focus({ preventScroll: true });
    }
  });

  return () => {
    stopHistory();
    stopRendered();
  };
}
