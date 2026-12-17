import { useRouter } from "@tanstack/react-router";
import { useLayoutEffect, type RefObject } from "react";
import type { Records } from "../../api.gen";
import { recordKinds, type RecordKind } from "../../domain/facts";
import { useSpec } from "../../spec/context";

type Target = { record: RecordKind; line?: number };

// A Markdown URL is never used as an href. Resolve only a known record or
// the exact ID of a declaration in the current snapshot.
export function resolveRecordLink(
  records: Records,
  label: string,
  dest: string,
): Target | undefined {
  const kind = recordKinds.find((k) => dest === `${k}.md`);
  if (kind && records[kind].state !== "absent") return { record: kind };
  if (dest === `#${label.toLowerCase()}`) {
    const round = records.review.evaluations.find((e) => e.id === label);
    if (round) return { record: "review", line: round.line };
  }
  if (dest === `execution.md#${label.toLowerCase()}`) {
    const event = records.execution.events.find((e) => e.id === label);
    if (event) return { record: "execution", line: event.line };
  }
  if (dest.startsWith("plan.md#")) {
    const item = [...records.plan.items, ...records.plan.final].find((i) => i.id === label);
    if (item) return { record: "plan", line: item.line };
  }
  return undefined;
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
      const target = resolveRecordLink(spec.records, host.textContent, host.dataset.recordLink!);
      if (!target) continue;
      const route = {
        to: "/specs/$month/$day/read/$record" as const,
        params: { ...params, record: target.record },
        search: target.line ? { line: target.line } : {},
      };
      const link = document.createElement("a");
      link.id = `read-link-${kind}-${links.length}`;
      link.className = "text-accent hover:underline";
      link.textContent = host.textContent;
      link.href = router.buildLocation(route).href;
      link.onclick = (event) => {
        if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0)
          return;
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
