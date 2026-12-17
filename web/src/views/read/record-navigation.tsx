import { Link, useLinkProps } from "@tanstack/react-router";
import { useLayoutEffect, useMemo, useRef, type RefObject } from "react";
import type { Records } from "../../api.gen";
import { Icon } from "../../components/icons";
import { pinned } from "../../components/layout";
import { recordKinds, type RecordKind } from "../../domain/facts";
import { count, useLabels } from "../../i18n/labels";
import type { SpecParams } from "../../spec/context";
import { RecordState } from "../../spec/marks";
import { useCurrentSection, type Heading } from "./use-current-section";

// outlineOf gives the headings of a rendered record, sections and their parts,
// each with the line it starts at. The HTML is parsed, never run.
function outlineOf(html: string): Heading[] {
  const parsed = new DOMParser().parseFromString(html, "text/html");
  return [...parsed.querySelectorAll("h2, h3")].map((heading) => ({
    level: Number(heading.tagName.slice(1)),
    line: Number(heading.getAttribute("data-line")),
    text: heading.textContent ?? "",
  }));
}

export function RecordNavigation({
  records,
  params,
  kind,
  line,
  body,
  source,
}: {
  records: Records;
  params: SpecParams;
  kind: RecordKind;
  line: number | undefined;
  body: RefObject<HTMLDivElement | null>;
  source: boolean;
}) {
  const l = useLabels();
  const { html } = records[kind];
  const outline = useMemo(() => outlineOf(html), [html]);
  const section = useCurrentSection(body, outline, source, line);
  return (
    <aside className={`min-w-0 space-y-4 desk:flex desk:flex-col ${pinned}`}>
      <nav
        aria-label={l.records}
        className="shrink-0 overflow-clip rounded-panel border border-line bg-panel"
      >
        <h3
          className="hidden min-h-target items-center justify-between border-b border-line bg-panel px-4 text-xs font-semibold tracking-wider text-muted uppercase desk:flex"
          data-head=""
        >
          {l.records}
          <span>{recordKinds.length}</span>
        </h3>
        <ul className="flex gap-1 overflow-x-auto p-1.5 desk:flex-col desk:gap-0.5">
          {recordKinds.map((each) => {
            const other = records[each];
            return (
              <li key={each} className="shrink-0">
                <Link
                  to="/specs/$month/$day/read/$record"
                  params={{ ...params, record: each }}
                  id={`read-record-${each}`}
                  className="flex min-h-target items-center gap-2 rounded-control px-2.5 text-sm text-ink hover:bg-hover desk:min-h-9"
                  data-chosen={each === kind ? "" : undefined}
                  aria-current={each === kind ? "page" : undefined}
                  data-read-record={each}
                >
                  <Icon name="file-text" />
                  <code className="min-w-0 truncate font-semibold" title={`${each}.md`}>
                    {each}.md
                  </code>
                  <span className="ml-auto pl-2 text-xs whitespace-nowrap text-muted">
                    {other.state === "absent" ? (
                      <RecordState state={other.state} ground={false} />
                    ) : (
                      count(l, "lines", other.lines)
                    )}
                  </span>
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>
      {outline.length > 0 && (
        <>
          <details className="rounded-panel border border-line bg-panel desk:hidden">
            <summary className="flex min-h-target cursor-pointer items-center px-4 text-sm font-semibold">
              {l.sections} · {outline.length}
            </summary>
            <Outline outline={outline} section={section} place="phone" />
          </details>
          <nav
            aria-label={l.sections}
            className="hidden min-h-36 flex-col overflow-clip rounded-panel border border-line bg-panel desk:flex"
          >
            <h3
              className="flex min-h-target items-center justify-between border-b border-line bg-panel px-4 text-xs font-semibold tracking-wider text-muted uppercase"
              data-head=""
            >
              {l.sections}
              <span>{outline.length}</span>
            </h3>
            <Outline outline={outline} section={section} place="desk" />
          </nav>
        </>
      )}
    </aside>
  );
}

function Outline({
  outline,
  section,
  place,
}: {
  outline: Heading[];
  section: ReturnType<typeof useCurrentSection>;
  place: "phone" | "desk";
}) {
  const { current } = section;
  const list = useRef<HTMLUListElement>(null);
  useLayoutEffect(() => {
    const column = list.current;
    if (place !== "desk" || !column || !current) return;
    const entry = column.querySelector("[aria-current=location]");
    if (!entry) return;
    // Keep the entry in view without moving the page or the list of records.
    const reveal = () => {
      const box = entry.getBoundingClientRect();
      const frame = column.getBoundingClientRect();
      if (box.top < frame.top || box.bottom > frame.bottom) {
        column.scrollTop += box.top - frame.top - (frame.height - box.height) / 2;
      }
    };
    reveal();
    const observer = new ResizeObserver(reveal);
    observer.observe(column);
    return () => observer.disconnect();
  }, [current, place]);
  return (
    <ul ref={list} className="space-y-0.5 p-1.5 desk:overflow-y-auto" data-outline={place}>
      {outline.map((heading) => (
        <li key={heading.line}>
          <SectionLink heading={heading} section={section} place={place} />
        </li>
      ))}
    </ul>
  );
}

// The current location in the text can differ from the last clicked link.
function SectionLink({
  heading,
  section,
  place,
}: {
  heading: Heading;
  section: ReturnType<typeof useCurrentSection>;
  place: "phone" | "desk";
}) {
  const active = section.current === heading;
  const link = useLinkProps({
    from: "/specs/$month/$day/read/$record",
    search: (previous) => ({ ...previous, line: heading.line }),
    resetScroll: false,
    onClick: section.follow,
  });
  return (
    <a
      {...link}
      id={`outline-${place}-${heading.line}`}
      className={`flex min-h-target items-baseline gap-2 rounded-control px-2.5 py-1.5 text-sm hover:bg-hover desk:min-h-9 ${heading.level === 3 ? "pl-6 text-muted" : "text-ink"}`}
      aria-current={active ? "location" : undefined}
      data-chosen={active ? "" : undefined}
      data-outline-level={heading.level}
      data-outline-line={heading.line}
    >
      <span className="min-w-0 flex-1" data-written="">
        {heading.text}
      </span>
      <code className="shrink-0 text-xs text-muted">L{heading.line}</code>
    </a>
  );
}
