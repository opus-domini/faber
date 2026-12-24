import type { Document } from "../../api.gen";
import { useEffect, useRef, useState, type MouseEvent, type RefObject } from "react";
import { isPlainClick } from "../../navigation/place";
import { focusPassage } from "./use-record-links";

export interface Heading {
  level: number;
  line: number;
  text: string;
  // The declarations under the heading, down to the next one of its level.
  items: number;
  // The marks of an execution under the heading, and all its boxes.
  marks?: { marked: number; total: number };
}

export type CurrentSection = ReturnType<typeof useCurrentSection>;

// outlineOf gives the headings of a rendered record, sections and their parts,
// each with the line it starts at. The HTML is parsed, never run. An execution
// lists its milestones with their marks and counts its entries, which are too
// many to list.
export function outlineOf(record: Document): Heading[] {
  const parsed = new DOMParser().parseFromString(record.html, "text/html");
  const { events } = record;
  const entries = new Set(events.map(({ line }) => line));
  const headings = [...parsed.querySelectorAll("h2, h3")].flatMap((heading) => {
    const line = Number(heading.getAttribute("data-line"));
    const level = Number(heading.tagName.slice(1));
    return entries.has(line) ? [] : [{ level, line, text: heading.textContent }];
  });
  if (record.evaluations.length) return outlineOfReview(record, headings);
  const lines = (
    events.length
      ? events
      : [
          ...Object.values(record.rules),
          ...record.scope,
          ...record.impacts,
          ...record.criteria,
          ...record.choices,
          ...record.items,
          ...record.final,
          ...record.recommendations,
          ...record.references,
        ]
  ).map((item) => item.line);
  const boxes = [...parsed.querySelectorAll<HTMLInputElement>("li[data-line] > input")].map(
    (box) => ({ line: Number(box.parentElement!.dataset.line), marked: box.checked }),
  );
  return headings.map((heading, i) => {
    const { level, line } = heading;
    const end = headings.slice(i + 1).find((next) => next.level <= level)?.line ?? Infinity;
    const held =
      record.kind === "execution" ? boxes.filter((b) => b.line > line && b.line < end) : [];
    return {
      ...heading,
      ...(held.length && {
        marks: { marked: held.filter(({ marked }) => marked).length, total: held.length },
      }),
      items: lines.filter((n) => n > line && n < end).length,
    };
  });
}

// A review counts the findings and the criteria where it says how they stand,
// and names each evaluation. One evaluation has no history.
function outlineOfReview(
  { evaluations, findings, judgements }: Document,
  headings: Omit<Heading, "items">[],
): Heading[] {
  const titles = new Map(evaluations.map(({ line, id, title }) => [line, `${id}: ${title}`]));
  const second = headings.findLast(({ level }) => level === 2);
  const parts = [findings.length, judgements.length, 0];
  return headings.flatMap((heading) => {
    const title = titles.get(heading.line);
    if (title) return { ...heading, text: title, items: 0 };
    if (heading.level === 2) {
      return { ...heading, items: heading === second ? evaluations.length : 0 };
    }
    const items = parts.shift() ?? 0;
    return !parts.length && evaluations.length === 1 ? [] : { ...heading, items };
  });
}

// The outline tracks the reading position. A link still owns the URL and
// the exact passage selected in the document.
export function useCurrentSection(
  body: RefObject<HTMLDivElement | null>,
  outline: Heading[],
  source: boolean,
  line: number | undefined,
) {
  const requested = line ? outline.findLast((heading) => heading.line <= line) : undefined;
  const [current, setCurrent] = useState(requested);
  const pinned = useRef(requested);
  useEffect(() => {
    pinned.current = requested;
    const root = body.current;
    if (!root || !outline.length) return;
    const head = root.closest("[data-body]")?.querySelector("[data-record-head]");
    const rows = source ? root.querySelector("[data-source-of]")?.children : undefined;
    const headings = new Map(
      [...root.querySelectorAll("h2, h3")].map((heading) => [
        Number(heading.getAttribute("data-line")),
        heading,
      ]),
    );
    const targets = outline.map(({ line }) => (rows ? rows[line - 1] : headings.get(line)));
    let frame: number | undefined;

    const measure = () => {
      frame = undefined;
      const edge = Math.max(0, head?.getBoundingClientRect().bottom ?? 0);
      // Short sections at the end cannot all reach the sticky header. Honor
      // a direct link there until the reader scrolls away from the end.
      if (window.scrollY + window.innerHeight >= document.documentElement.scrollHeight - 1) {
        const target = pinned.current && targets[outline.indexOf(pinned.current)];
        if (target && target.getBoundingClientRect().top >= edge) {
          setCurrent(pinned.current);
          return;
        }
        if (window.scrollY > 0) {
          setCurrent(outline.at(-1));
          return;
        }
      }
      pinned.current = undefined;
      // The first heading below the reading edge follows the active one.
      // Search the ordered headings only, even in a source of many lines.
      let low = 0;
      let high = targets.length;
      while (low < high) {
        const mid = (low + high) >>> 1;
        const top = targets[mid]?.getBoundingClientRect().top;
        if (top !== undefined && top <= edge + 24) low = mid + 1;
        else high = mid;
      }
      setCurrent(outline[Math.max(0, low - 1)]);
    };
    const schedule = () => {
      frame ??= requestAnimationFrame(measure);
    };
    // The first observation follows the router's scroll. Remeasure when a
    // diagram loads, text wraps differently or the record changes size.
    const observer = new ResizeObserver(schedule);
    observer.observe(root);
    window.addEventListener("scroll", schedule, { passive: true });
    window.addEventListener("resize", schedule);
    return () => {
      observer.disconnect();
      window.removeEventListener("scroll", schedule);
      window.removeEventListener("resize", schedule);
      if (frame !== undefined) cancelAnimationFrame(frame);
    };
  }, [body, line, outline, requested, source]);

  useEffect(() => {
    if (source || !current) return;
    const heading = body.current?.querySelector(`:is(h2,h3)[data-line="${current.line}"]`);
    heading?.setAttribute("data-reading", "");
    return () => heading?.removeAttribute("data-reading");
  }, [body, current, source]);

  // Clicking the same link after scrolling will not trigger the router effect.
  function follow(event: MouseEvent<HTMLAnchorElement>) {
    if (isPlainClick(event) && Number(event.currentTarget.dataset.outlineLine) === line) {
      event.preventDefault();
      pinned.current = requested;
      setCurrent(requested);
      const selected = body.current?.querySelector("[data-line][data-chosen]");
      if (selected) {
        focusPassage(selected);
        selected.scrollIntoView({ block: "start" });
      }
    }
  }

  return { current, follow };
}
