import { useLocation } from "@tanstack/react-router";
import {
  createContext,
  use,
  useContext,
  useEffect,
  useLayoutEffect,
  useRef,
  type MouseEvent,
} from "react";
import { BesideDetail } from "../components/list-choice";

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

// Each router owns its scroll decisions. Back and Forward restore a saved
// position, while a new address reveals the chosen element.
export function createNavigation() {
  const navigation = {
    returnFocus: "",
    // Whether the reader has left the address the page was opened at.
    moved: false,
    traversed: false,
    // What the reader opened, by the entry of the history where that was.
    opened: new Set<string>(),
    // Whether each long list was open, by the entry of the history and its name.
    folds: new Map<string, boolean>(),
    revealLater,
    revealInColumn,
  };
  function afterPlacement(reveal: () => void) {
    if (navigation.traversed) return () => {};
    const frame = requestAnimationFrame(reveal);
    return () => cancelAnimationFrame(frame);
  }

  // revealLater brings the element find gives into view, unless Back or Forward
  // led here. The router places the page when the view is drawn, so the element
  // is brought after that, in the next frame. "start" puts it at the top, for a
  // line of a record; "center" brings a row that is not on the screen to the
  // middle, and leaves one that is. An arrow that the pointer pressed stays under
  // it, so a row whose way to the screen would move the arrow stays out of sight.
  // It gives the way to call it off.
  function revealLater(
    find: () => Element | null | undefined,
    block: "start" | "center",
  ): () => void {
    return afterPlacement(() => {
      const element = find();
      if (element && (block === "start" || !shown(element))) {
        const pressed = document.querySelector("[data-around] a:focus:not(:focus-visible)");
        const from = pressed?.getBoundingClientRect().top;
        const { scrollY } = window;
        element.scrollIntoView({ block });
        if (pressed?.getBoundingClientRect().top !== from) window.scrollTo(0, scrollY);
      }
    });
  }

  // revealInColumn brings the element find gives to the middle of the part of
  // its column on the screen, when it is out of that part. The column scrolls on
  // its own beside the page, and on arrival its end may reach below the window,
  // until the page brings it under the tabs: an element there that the column
  // cannot bring up moves the page as little as shows it. Like revealLater, it
  // waits for the router to place the page and its columns, and Back or Forward
  // keep the place the reader left. It gives the way to call it off.
  function revealInColumn(find: () => Element | null | undefined): () => void {
    return afterPlacement(() => {
      const element = find();
      const column = element?.closest(".pinned");
      if (!element || !column) {
        return;
      }
      const box = column.getBoundingClientRect();
      const top = Math.max(box.top, 0);
      const bottom = Math.min(box.bottom, window.innerHeight);
      const place = element.getBoundingClientRect();
      if (place.top < top || place.bottom > bottom) {
        column.scrollTop += place.top - top - (bottom - top - place.height) / 2;
        if (element.getBoundingClientRect().bottom > window.innerHeight) {
          element.scrollIntoView({ block: "nearest" });
        }
      }
    });
  }

  return navigation;
}

export type Navigation = ReturnType<typeof createNavigation>;
export const NavigationContext = createContext<Navigation | null>(null);

export function useNavigation(): Navigation {
  const navigation = useContext(NavigationContext);
  if (!navigation) throw new Error("A navigation context is required here");
  return navigation;
}

// listHidden tells whether the reader hides the list beside the detail shown.
export function listHidden(): boolean {
  return document.querySelector('[data-list-column="hidden"]') !== null;
}

// revealRow brings the chosen row of the list to the middle when it is not on the
// screen. The choice of a filter that opens over the list is not a row.
export function revealRow() {
  const row = document.querySelector("[data-list-column] li [data-chosen]:not([popover] *)");
  if (row && !shown(row)) row.scrollIntoView({ block: "center" });
}

// useReveal brings the chosen row of a list, by its ID, into view each time the
// address chooses another, but where the reader chose it in the list itself. A
// row the view opened by itself, with no choice in the address, is brought only
// where its detail stands beside the list, on a desk: on a phone the list stands
// alone, and nothing in it is chosen. Back and Forward keep the place the reader
// left. A list that comes back beside its detail has the chosen row in view too,
// moved as little as shows it, for the button that was pressed moves with the page.
export function useReveal(id: string | undefined, opened: boolean) {
  const navigation = useNavigation();
  const fromList = useLocation({ select: (location) => location.state.fromList });
  useEffect(
    () =>
      id
        ? navigation.revealLater(
            () => (fromList || (opened && !besideShown()) ? null : document.getElementById(id)),
            "center",
          )
        : undefined,
    [id, opened, fromList, navigation],
  );

  const hidden = use(BesideDetail)?.hidden ?? false;
  const before = useRef(hidden);
  useLayoutEffect(() => {
    const row = before.current && !hidden && id ? document.getElementById(id) : null;
    before.current = hidden;
    if (row && !shown(row)) row.scrollIntoView({ block: "nearest" });
  }, [hidden, id]);
}

// besideShown tells whether a detail stands beside the list.
function besideShown(): boolean {
  return (document.querySelector("[data-detail-column]")?.getClientRects().length ?? 0) > 0;
}

// A click opening a different tab must not move this one.
export function isPlainClick(
  event: MouseEvent<HTMLAnchorElement> | globalThis.MouseEvent,
): boolean {
  return event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey;
}
