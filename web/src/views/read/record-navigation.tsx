import { Link, useLinkProps, useParams } from "@tanstack/react-router";
import { useLayoutEffect, useRef } from "react";
import type { Records } from "../../api.gen";
import { Icon } from "../../components/icons";
import { pinned } from "../../components/layout";
import { recordKinds, type RecordKind } from "../../domain/facts";
import { count, fill, useLabels } from "../../i18n/labels";
import type { SpecParams } from "../../spec/context";
import { DeskSearch, PhoneSearch } from "./record-search";
import type { CurrentSection, Heading } from "./use-current-section";

// On a desk the records stay in view and only the list of sections scrolls. A
// window too short for that scrolls the column instead, never both.
export function RecordNavigation({
  records,
  params,
  kind,
  outline,
  section,
}: {
  records: Records;
  params: SpecParams;
  kind: RecordKind;
  outline: Heading[];
  section: CurrentSection;
}) {
  const l = useLabels();
  return (
    <aside className={`flex min-w-0 flex-col gap-4 ${pinned}`}>
      <nav
        aria-label={l.records}
        className="shrink-0 overflow-clip rounded-panel border border-line bg-panel"
      >
        <h3
          className="hidden min-h-target items-center justify-between border-b border-line bg-panel px-4 text-xs font-semibold tracking-wider text-muted uppercase desk:flex"
          data-head=""
        >
          <span className="caps-middle">{l.records}</span>
          <span className="caps-middle">
            {recordKinds.filter((each) => records[each].state !== "absent").length}
          </span>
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
                  <code className="caps-middle min-w-0 truncate font-semibold" title={`${each}.md`}>
                    {each}.md
                  </code>
                  <span className="caps-middle ml-auto text-xs whitespace-nowrap text-muted">
                    {other.state === "absent"
                      ? l.recordAbsent
                      : other.state === "unreadable"
                        ? l.recordUnreadable
                        : count(l, "lines", other.lines)}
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
            <PhoneSearch key={kind} document={records[kind]}>
              <Outline outline={outline} section={section} place="phone" />
            </PhoneSearch>
          </details>
          <nav
            aria-label={l.sections}
            className="hidden min-h-36 flex-col overflow-clip rounded-panel border border-line bg-panel desk:flex desk-short:shrink-0"
          >
            <DeskSearch
              key={kind}
              document={records[kind]}
              title={l.sections}
              total={outline.length}
            >
              <Outline outline={outline} section={section} place="desk" />
            </DeskSearch>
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
  section: CurrentSection;
  place: "phone" | "desk";
}) {
  const { current } = section;
  const list = useRef<HTMLUListElement>(null);
  useLayoutEffect(() => {
    const own = list.current;
    if (place !== "desk" || !own || !current) return;
    const entry = own.querySelector("[aria-current=location]");
    const column = own.closest(".pinned");
    if (!entry || !column) return;
    // Keep the entry in view without moving the page. Only the one of the two
    // that scrolls in this window moves.
    const reveal = () => {
      for (const scroller of [own, column]) {
        const box = entry.getBoundingClientRect();
        const frame = scroller.getBoundingClientRect();
        if (box.top < frame.top || box.bottom > frame.bottom) {
          scroller.scrollTop += box.top - frame.top - (frame.height - box.height) / 2;
        }
      }
    };
    reveal();
    const observer = new ResizeObserver(reveal);
    observer.observe(own);
    observer.observe(column);
    return () => observer.disconnect();
  }, [current, place]);
  return (
    // The list holds the hidden words of its rows, which would lengthen the column.
    <ul
      ref={list}
      className="relative space-y-0.5 p-1.5 desk:overflow-y-auto desk-short:overflow-visible"
      data-outline={place}
    >
      {outline.map((heading) => (
        <li key={heading.line}>
          <SectionLink heading={heading} section={section} place={place} />
        </li>
      ))}
    </ul>
  );
}

const indent: Record<number, string> = { 3: "pl-6 text-muted" };

// The current location in the text can differ from the last clicked link.
function SectionLink({
  heading,
  section,
  place,
}: {
  heading: Heading;
  section: CurrentSection;
  place: "phone" | "desk";
}) {
  const l = useLabels();
  const { record: kind } = useParams({ from: "/specs/$month/$day/read/$record" });
  const active = section.current === heading;
  // The execution counts its entries, the only declarations it writes itself.
  const { marks } = heading;
  const held = marks
    ? fill(l.itemsMarked, marks)
    : count(l, kind === "execution" ? "entries" : "items", heading.items);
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
      className={`flex min-h-target flex-wrap content-center items-baseline gap-2 rounded-control px-2.5 py-1.5 text-sm hover:bg-hover desk:min-h-9 ${indent[heading.level] ?? "text-ink"}`}
      aria-current={active ? "location" : undefined}
      data-chosen={active ? "" : undefined}
      data-outline-level={heading.level}
      data-outline-line={heading.line}
    >
      <span className="caps-middle min-w-0 flex-1" title={heading.text} data-written="">
        {heading.level === 2 ? heading.text.replace(/ \([^()]*\)$/, "") : heading.text}
      </span>
      {(heading.items > 0 || marks) && (
        <span className="shrink-0 text-xs text-muted tabular-nums" title={held}>
          <span aria-hidden="true">{marks ? `${marks.marked}/${marks.total}` : heading.items}</span>
          <span className="sr-only">, {held}</span>
        </span>
      )}
    </a>
  );
}
