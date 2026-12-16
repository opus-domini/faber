import { Link } from "@tanstack/react-router";
import { useEffect, useMemo } from "react";
import type { Records } from "../../api.gen";
import { Icon } from "../../components/icons";
import { pinned } from "../../components/layout";
import { recordKinds, type RecordKind } from "../../domain/facts";
import { count, useLabels } from "../../i18n/labels";
import { useNavigation } from "../../navigation/place";
import type { SpecParams } from "../../spec/context";
import { RecordState } from "../../spec/marks";

interface Heading {
  level: number;
  line: number;
  text: string;
}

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
}: {
  records: Records;
  params: SpecParams;
  kind: RecordKind;
  line: number | undefined;
}) {
  const l = useLabels();
  const { revealInColumn } = useNavigation();
  const { html } = records[kind];
  const outline = useMemo(() => outlineOf(html), [html]);
  const current = line ? outline.findLast((heading) => heading.line <= line) : undefined;
  // The entry of the chosen section stays in sight in the column of the
  // outline, which scrolls on its own beside a long record.
  useEffect(
    () =>
      current
        ? revealInColumn(() => document.getElementById(`outline-desk-${current.line}`))
        : undefined,
    [current, revealInColumn],
  );
  return (
    <aside className={`min-w-0 space-y-4 ${pinned}`}>
      <nav
        aria-label={l.records}
        className="overflow-clip rounded-panel border border-line bg-panel"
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
            <Outline outline={outline} current={current} place="phone" />
          </details>
          <nav
            aria-label={l.sections}
            className="hidden overflow-clip rounded-panel border border-line bg-panel desk:block"
          >
            <h3
              className="flex min-h-target items-center justify-between border-b border-line bg-panel px-4 text-xs font-semibold tracking-wider text-muted uppercase"
              data-head=""
            >
              {l.sections}
              <span>{outline.length}</span>
            </h3>
            <Outline outline={outline} current={current} place="desk" />
          </nav>
        </>
      )}
    </aside>
  );
}

function Outline({
  outline,
  current,
  place,
}: {
  outline: Heading[];
  current: Heading | undefined;
  place: "phone" | "desk";
}) {
  return (
    <ul className="space-y-0.5 p-1.5" data-outline={place}>
      {outline.map((heading) => (
        <li key={heading.line}>
          <Link
            from="/specs/$month/$day/read/$record"
            search={(previous) => ({ ...previous, line: heading.line })}
            resetScroll={false}
            id={`outline-${place}-${heading.line}`}
            className={`flex min-h-target items-baseline gap-2 rounded-control px-2.5 py-1.5 text-sm hover:bg-hover desk:min-h-9 ${heading.level === 3 ? "pl-6 text-muted" : "text-ink"}`}
            data-chosen={heading === current ? "" : undefined}
            data-outline-level={heading.level}
            data-outline-line={heading.line}
          >
            <span className="min-w-0 flex-1" data-written="">
              {heading.text}
            </span>
            <code className="shrink-0 text-xs text-muted">L{heading.line}</code>
          </Link>
        </li>
      ))}
    </ul>
  );
}
