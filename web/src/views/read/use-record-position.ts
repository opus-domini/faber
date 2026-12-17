import { useEffect, useRef, type MouseEvent } from "react";
import { useCriterionTargets } from "./record-criteria";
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
  return target;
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
  let line: number | undefined;
  for (const element of root.querySelectorAll("[data-line]:not(thead, tbody, th, td)")) {
    const box = element.getBoundingClientRect();
    if (box.bottom <= edge) {
      continue;
    }
    if (box.top > edge) {
      return line ?? Number(element.getAttribute("data-line"));
    }
    // A block inside one that crosses the edge comes after it.
    line = Number(element.getAttribute("data-line"));
  }
  return line;
}

// Keep the reading position across a change of mode in this record alone.
// A link opened in another tab leaves no pending scroll on the current page.
export function useRecordPosition(
  kind: RecordKind,
  line: number | undefined,
  source: boolean,
  html: string,
) {
  const { revealLater } = useNavigation();
  const switchedAt = useRef<number | undefined>(undefined);
  const { body, bindBody, targets } = useCriterionTargets(source ? "" : html);
  useEffect(() => {
    const root = body.current;
    if (!root || (!source && root.querySelector("li[data-criterion]") && !targets)) {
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
      return place ? revealLater(() => place, "start") : undefined;
    }
    const target = lineTarget(root, line);
    if (!target) {
      return;
    }
    target.setAttribute("data-chosen", "");
    // The router places the page once the view is drawn; the line comes after.
    // A row of a table near its top brings the table, so its heads are seen.
    return revealLater(() => {
      const table = target.tagName === "TR" ? target.closest("table") : null;
      return table &&
        target.getBoundingClientRect().bottom - table.getBoundingClientRect().top <
          window.innerHeight * 0.6
        ? table
        : target;
    }, "start");
  }, [body, line, source, kind, html, targets, revealLater]);

  const switchMode = (event: MouseEvent<HTMLAnchorElement>, toSource: boolean) => {
    switchedAt.current =
      isPlainClick(event) && source !== toSource && line === undefined
        ? topLine(body.current)
        : undefined;
  };
  return { body, bindBody, switchMode, targets };
}
