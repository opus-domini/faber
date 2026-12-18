import type { Document } from "../../api.gen";
import { useEffect, useRef, type MouseEvent } from "react";
import { useDeclarationTargets } from "./use-declaration-targets";
import type { RecordKind } from "../../domain/facts";
import { isPlainClick, useNavigation } from "../../navigation/place";

// lineTarget is the block of a record that holds a line: the last element, in
// the order of the page, that starts at or before it. A line of a table is its
// row, or the table itself, never one of its cells.
function lineTarget(root: Element, line: number): Element | undefined {
  let target: Element | undefined;
  for (const element of root.querySelectorAll("[data-line]:not(thead, tbody, th, td)")) {
    if (Number(element.getAttribute("data-line")) <= line) {
      target = element;
    }
  }
  // A loose list also marks the first paragraph on the declaration line.
  const requirement = target?.closest("li[data-requirement]");
  return requirement && requirement.getAttribute("data-line") === target?.getAttribute("data-line")
    ? requirement
    : target;
}

// topLine is the line the reader sees at the top: of the innermost block that
// crosses the bottom of the head of the record, or else of the first block
// under it. At the top of the page there is none.
function topLine(root: Element | null): number | undefined {
  if (!root || window.scrollY === 0) {
    return undefined;
  }
  const head = root.closest("[data-body]")?.querySelector("[data-record-head]");
  const edge = Math.max(
    parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) || 0,
    head?.getBoundingClientRect().bottom ?? 0,
  );
  let crossing: Element | undefined;
  for (const element of root.querySelectorAll("[data-line]:not(thead, tbody, th, td)")) {
    const box = element.getBoundingClientRect();
    if (box.bottom <= edge) {
      continue;
    }
    if (box.top > edge) {
      // Lists and criteria span the gaps between their lines. In a gap,
      // follow the upcoming line instead of jumping back to the first.
      const next = !crossing || crossing.matches("ul, ol, li[data-criterion]") ? element : crossing;
      return Number(next.getAttribute("data-line"));
    }
    // A block inside one that crosses the edge comes after it.
    crossing = element;
  }
  return crossing ? Number(crossing.getAttribute("data-line")) : undefined;
}

// In narrow columns the ID and links are above the title. Scroll to the
// whole criterion when returning to that line, keeping the title selected.
function readingAnchor(target: Element) {
  const criterion = target.closest("li[data-criterion]");
  return criterion && criterion.getAttribute("data-line") === target.getAttribute("data-line")
    ? criterion
    : target;
}

// Back restores the scroll offset before asynchronous diagrams above the
// focused link have their final height. Only follow that link during layout.
function keepReturnVisible(root: HTMLElement, id: string) {
  const link = document.getElementById(id);
  if (!link || !root.contains(link)) return;
  const head = root.closest("[data-body]")?.querySelector("[data-record-head]");
  const observer = new ResizeObserver(() => {
    if (document.activeElement !== link) return;
    const box = link.getBoundingClientRect();
    if (
      box.top < Math.max(0, head?.getBoundingClientRect().bottom ?? 0) ||
      box.bottom > innerHeight
    ) {
      link.scrollIntoView({ block: "center" });
    }
  });
  observer.observe(root);
  const stop = () => observer.disconnect();
  link.addEventListener("blur", stop);
  window.addEventListener("wheel", stop, { passive: true });
  window.addEventListener("pointerdown", stop);
  return () => {
    stop();
    link.removeEventListener("blur", stop);
    window.removeEventListener("wheel", stop);
    window.removeEventListener("pointerdown", stop);
  };
}

// Keep the reading position across a change of mode in this record alone.
// A link opened in another tab leaves no pending scroll on the current page.
export function useRecordPosition(
  kind: RecordKind,
  line: number | undefined,
  source: boolean,
  record: Document,
) {
  const { html, choices } = record;
  const { revealLater, returnFocus } = useNavigation();
  const switchedAt = useRef<number | undefined>(undefined);
  const { body, bindBody, targets } = useDeclarationTargets(source ? "" : html, choices);
  useEffect(() => {
    if (!source && body.current && returnFocus && html.includes("language-")) {
      return keepReturnVisible(body.current, returnFocus);
    }
  }, [body, html, returnFocus, source, targets]);
  useEffect(() => {
    const root = body.current;
    if (
      !root ||
      (!source && (root.querySelector("li[data-criterion]") || choices.length) && !targets)
    ) {
      return;
    }
    for (const chosen of root.querySelectorAll("[data-chosen]")) {
      chosen.removeAttribute("data-chosen");
    }
    const at = switchedAt.current;
    switchedAt.current = undefined;
    if (line === undefined) {
      // After a switch the other form opens where the reader was, and nothing
      // is chosen.
      const place = at === undefined ? undefined : lineTarget(root, at);
      return place ? revealLater(() => readingAnchor(place), "start") : undefined;
    }
    const target = lineTarget(root, line);
    if (!target) {
      return;
    }
    target.setAttribute("data-chosen", "");
    // The router places the page once the view is drawn; the line comes after.
    // A row near the start also brings the column names and example controls.
    return revealLater(() => {
      if (
        target instanceof HTMLElement &&
        target.matches("article[data-choice], li[data-requirement]")
      ) {
        target.tabIndex = -1;
        target.focus({ preventScroll: true });
      }
      if (target.tagName !== "TR") return readingAnchor(target);
      const table = target.closest("[data-examples]") ?? target.closest("table");
      return table &&
        target.getBoundingClientRect().bottom - table.getBoundingClientRect().top <
          window.innerHeight * 0.6
        ? table
        : target;
    }, "start");
  }, [body, line, source, kind, html, choices, targets, revealLater]);

  const switchMode = (event: MouseEvent<HTMLAnchorElement>, toSource: boolean) => {
    switchedAt.current =
      isPlainClick(event) && source !== toSource && line === undefined
        ? topLine(body.current)
        : undefined;
  };
  return { body, bindBody, switchMode, targets };
}
