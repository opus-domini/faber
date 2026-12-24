import { useRouter } from "@tanstack/react-router";
import { useLayoutEffect, type RefObject } from "react";
import type { Records } from "../../api.gen";
import { recordKinds, type RecordKind } from "../../domain/facts";
import { isPlainClick } from "../../navigation/place";
import { useSpec } from "../../spec/context";
import { proseLink } from "../../spec/marks";

type Target = { record: RecordKind; line?: number; id?: string };

// A Markdown URL is never used as an href. Resolve only a known record or
// the exact ID of a declaration in the current snapshot.
export function resolveRecordLink(
  records: Records,
  origin: string,
  label: string,
  dest: string,
): Target | undefined {
  if (/^(\.\/)?research\.md(#|$)/.test(dest)) {
    // One link can name several points, and leads to the first.
    const [id] = label.match(/^RE[CF]-\d+/) ?? [];
    const { recommendations, references } = records.research;
    const point = [...recommendations, ...references].find((each) => each.id === id);
    if (point) return { record: "research", line: point.line, id: point.id };
  }
  const kind = recordKinds.find((k) => dest === `${k}.md`);
  if (kind && records[kind].state !== "absent") return { record: kind };
  const fragment = `#${label.toLowerCase()}`;
  for (const record of ["requirements", "plan"] as const) {
    const local = record === origin && dest.startsWith("#");
    if (!local && dest !== `${record}.md${fragment}`) continue;
    const choice = records[record].choices.find((c) =>
      local ? dest === `#${c.id.toLowerCase()}` : c.id === label,
    );
    // Local prose can name the destination in words, but never as a different ID.
    if (choice && (label === choice.id || !/\b[A-Z]+-?\d+\b/i.test(label))) {
      return { record, line: choice.line, id: choice.id };
    }
  }
  if (dest === fragment || dest === `review.md${fragment}`) {
    const { evaluations, findings } = records.review;
    const part = [...evaluations, ...findings].find(({ id }) => id === label);
    if (part) return { record: "review", line: part.line, id: part.id };
  }
  if (dest === fragment || dest === `execution.md${fragment}`) {
    const event = records.execution.events.find((e) => e.id === label);
    if (event) return { record: "execution", line: event.line, id: event.id };
  }
  if (dest.startsWith("plan.md#") && !dest.startsWith("plan.md#dec-")) {
    const item = [...records.plan.items, ...records.plan.final].find((i) => i.id === label);
    if (item) return { record: "plan", line: item.line };
  }
  return undefined;
}

// In narrow columns the ID and links are above the title. Scroll to the
// whole criterion when returning to that line, keeping the title selected.
export function readingAnchor(target: Element) {
  const criterion = target.closest("li[data-criterion]");
  return criterion && criterion.getAttribute("data-line") === target.getAttribute("data-line")
    ? criterion
    : target;
}

// The desktop outline remains visible and keeps its keyboard position.
// The phone outline scrolls away, so Tab must continue at the heading.
export function focusPassage(anchor: Element) {
  if (anchor instanceof HTMLElement && !document.activeElement?.closest("[data-outline=desk]")) {
    anchor.tabIndex = -1;
    anchor.focus({ preventScroll: true });
  }
}

// The router will not repeat the line effect at the current address.
// React links and inline Markdown citations both return to the selected block.
export function revisitLine(
  event: React.MouseEvent<HTMLAnchorElement> | MouseEvent,
  record: string,
  line?: number,
) {
  if (!line || !isPlainClick(event)) return;
  const selected = document.querySelector(
    `[data-rendered-of="${record}"] [data-line="${line}"][data-chosen]`,
  );
  if (!selected) return;
  event.preventDefault();
  const anchor = readingAnchor(selected);
  anchor.scrollIntoView({ block: "start" });
  requestAnimationFrame(() => focusPassage(anchor));
}

export function useRecordLinks(
  body: RefObject<HTMLDivElement | null>,
  source: boolean,
  html: string,
  kind: string,
) {
  const router = useRouter();
  const { data: spec, params } = useSpec();
  useLayoutEffect(() => {
    if (source || !body.current || !html.includes("data-record-link")) return;
    const links: HTMLAnchorElement[] = [];
    for (const host of body.current.querySelectorAll<HTMLElement>("[data-record-link]")) {
      const target = resolveRecordLink(
        spec.records,
        kind,
        host.textContent,
        host.dataset.recordLink!,
      );
      if (!target) continue;
      const route = {
        to: "/specs/$month/$day/read/$record" as const,
        params: { ...params, record: target.record },
        search: target.line ? { line: target.line } : {},
      };
      const link = document.createElement("a");
      link.id = `read-link-${kind}-${links.length}`;
      link.className = proseLink(target.id ?? host.textContent);
      link.textContent = host.textContent;
      link.href = router.buildLocation(route).href;
      link.onclick = (event) => {
        if (!isPlainClick(event)) return;
        revisitLine(event, target.record, target.line);
        if (event.defaultPrevented) return;
        event.preventDefault();
        void router.navigate(route);
      };
      host.replaceChildren(link);
      links.push(link);
    }
    return () => {
      for (const link of links) link.replaceWith(link.textContent);
    };
  }, [body, source, html, kind, params, router, spec.records]);
}
