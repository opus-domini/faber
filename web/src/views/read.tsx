import { Link, useParams, useSearch } from "@tanstack/react-router";
import { useEffect, useMemo, useRef } from "react";
import type { Document } from "../api.gen";
import { locks, recordKinds, type RecordKind } from "../facts";
import { LockNotice, useSpec } from "../frame";
import { Icon } from "../icons";
import { count, fill, useLabels } from "../labels";
import { RecordState } from "../marks";
import { Notice, Phrase, Segments, pinned, segment, useTitle } from "../parts";
import { revealInColumn, revealLater } from "../place";

function isRecordKind(name: string): name is RecordKind {
  return (recordKinds as readonly string[]).includes(name);
}

export interface Heading {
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

// sourceLines splits a source into its lines, each with its own end, so that
// the lines put together are the source byte for byte.
function sourceLines(source: string): string[] {
  return source.split(/(?<=\n)/).filter((line) => line !== "");
}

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

// The line at the top of the screen when the reader switched between the
// rendered record and its source with no line chosen, so the other one opens
// at the same place.
let switchedAt: number | undefined;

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

// Read shows each record in full, with an outline of its headings and its
// source on request. A diagnostic and every reference to a line lead to it.
export function Read() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { record } = useParams({ from: "/specs/$month/$day/read/$record" });
  const search = useSearch({ from: "/specs/$month/$day/read/$record" });
  const kind = isRecordKind(record) ? record : "requirements";
  const document = spec.records[kind];
  useTitle(`${kind}.md`, l.read, spec.title);
  const outline = useMemo(() => outlineOf(document.html), [document.html]);
  const missingLine = search.line !== undefined && search.line > document.lines;
  // A line past the end of the record chooses nothing: the notice says so,
  // and no block stands for it.
  const line = missingLine ? undefined : search.line;
  const current = line ? outline.filter((heading) => heading.line <= line).at(-1) : undefined;
  // The entry of the chosen section stays in sight in the column of the
  // outline, which scrolls on its own beside a long record.
  useEffect(
    () =>
      current
        ? revealInColumn(() => globalThis.document.getElementById(`outline-desk-${current.line}`))
        : undefined,
    [current],
  );
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.read}
      </h2>
      {locks(spec).overview && <LockNotice spec={spec} />}
      {kind !== record && (
        <Notice data="missing">
          <Phrase label={l.noRecord} values={{ name: <code>{record}</code> }} />
        </Notice>
      )}
      {missingLine && document.state !== "absent" && (
        <Notice data="missing">
          <Phrase
            label={l.noLine}
            values={{ record: <code>{kind}.md</code>, line: search.line! }}
          />
        </Notice>
      )}
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-[15rem_minmax(0,1fr)] trio:grid-cols-[17rem_minmax(0,1fr)]">
        <aside className={`min-w-0 space-y-4 ${pinned}`}>
          <nav
            aria-label={l.records}
            className="overflow-clip rounded-lg border border-line bg-panel"
          >
            <h3
              className="hidden min-h-11 items-center justify-between border-b border-line bg-panel px-4 text-xs font-semibold tracking-wider text-grey-ink uppercase desk:flex"
              data-head=""
            >
              {l.records}
              <span>{recordKinds.length}</span>
            </h3>
            <ul className="flex gap-1 overflow-x-auto p-1.5 desk:flex-col desk:gap-0.5">
              {recordKinds.map((each) => {
                const other = spec.records[each];
                return (
                  <li key={each} className="shrink-0">
                    <Link
                      to="/specs/$month/$day/read/$record"
                      params={{ ...params, record: each }}
                      id={`read-record-${each}`}
                      className="flex min-h-11 items-center gap-2 rounded-md px-2.5 text-sm text-ink hover:bg-hover desk:min-h-9"
                      data-chosen={each === kind ? "" : undefined}
                      aria-current={each === kind ? "page" : undefined}
                      data-read-record={each}
                    >
                      <Icon name="file-text" />
                      <code className="min-w-0 truncate font-semibold" title={`${each}.md`}>
                        {each}.md
                      </code>
                      <span className="ml-auto pl-2 text-xs whitespace-nowrap text-grey-ink">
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
              <details className="rounded-lg border border-line bg-panel desk:hidden">
                <summary className="flex min-h-11 cursor-pointer items-center px-4 text-sm font-semibold">
                  {l.sections} · {outline.length}
                </summary>
                <Outline outline={outline} current={current} place="phone" />
              </details>
              <nav
                aria-label={l.sections}
                className="hidden overflow-clip rounded-lg border border-line bg-panel desk:block"
              >
                <h3
                  className="flex min-h-11 items-center justify-between border-b border-line bg-panel px-4 text-xs font-semibold tracking-wider text-grey-ink uppercase"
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
        <RecordBody document={document} kind={kind} line={line} source={search.source === true} />
      </div>
    </main>
  );
}

function Outline({
  outline,
  current,
  place,
}: {
  outline: Heading[];
  current: Heading | undefined;
  place: string;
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
            className={`flex min-h-11 items-baseline gap-2 rounded-md px-2.5 py-1.5 text-sm text-ink hover:bg-hover desk:min-h-9 ${heading.level === 3 ? "pl-6 text-grey-ink" : ""}`}
            data-chosen={heading === current ? "" : undefined}
            data-outline-level={heading.level}
            data-outline-line={heading.line}
          >
            <span className="min-w-0 flex-1" data-written="">
              {heading.text}
            </span>
            <code className="shrink-0 text-xs text-grey-ink">L{heading.line}</code>
          </Link>
        </li>
      ))}
    </ul>
  );
}

// RecordBody draws a record as written, rendered or as its source, and marks
// the block that holds the chosen line.
function RecordBody({
  document,
  kind,
  line,
  source,
}: {
  document: Document;
  kind: RecordKind;
  line: number | undefined;
  source: boolean;
}) {
  const l = useLabels();
  const body = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const root = body.current;
    if (!root) {
      return;
    }
    for (const chosen of root.querySelectorAll("[data-chosen]")) {
      chosen.removeAttribute("data-chosen");
    }
    const at = switchedAt;
    switchedAt = undefined;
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
  }, [line, source, kind, document.html]);
  return (
    <section
      className="min-w-0 overflow-clip rounded-lg border border-line bg-panel"
      data-body={kind}
    >
      <div
        className="flex min-h-11 flex-wrap items-center gap-2 border-b border-line bg-panel px-4 py-0.5"
        data-record-head=""
      >
        <h3 className="mr-auto font-mono text-sm font-semibold" id="read-record" translate="no">
          {kind}.md
        </h3>
        {document.state !== "recognized" && <RecordState state={document.state} />}
        {document.state !== "absent" && (
          <Segments labelledBy="read-record">
            <Link
              from="/specs/$month/$day/read/$record"
              search={(previous) => (previous.line ? { line: previous.line } : {})}
              resetScroll={false}
              activeOptions={{ exact: true }}
              onClick={() => {
                switchedAt = source && line === undefined ? topLine(body.current) : undefined;
              }}
              id="read-rendered"
              className={segment}
              data-chosen={source ? undefined : ""}
            >
              {l.rendered}
            </Link>
            <Link
              from="/specs/$month/$day/read/$record"
              search={(previous) => ({ ...previous, source: true as const })}
              resetScroll={false}
              activeOptions={{ exact: true }}
              onClick={() => {
                switchedAt = !source && line === undefined ? topLine(body.current) : undefined;
              }}
              id="read-source"
              className={segment}
              data-chosen={source ? "" : undefined}
            >
              {l.source}
            </Link>
          </Segments>
        )}
      </div>
      {document.state === "absent" ? (
        <p className="px-4 py-6 text-grey-ink" data-absent="">
          <Phrase label={l.absentRecord} values={{ record: <code>{kind}.md</code> }} />
        </p>
      ) : (
        <>
          {document.invalid_utf8 && (
            <div className="px-4 pt-3">
              <Notice data="utf8">
                <Phrase label={l.invalidUtf8} values={{ record: <code>{kind}.md</code> }} />
              </Notice>
            </div>
          )}
          {document.diagnostics.length > 0 && (
            <div className="border-b border-line px-4 py-2">
              <h4 className="text-xs font-semibold tracking-wider text-grey-ink uppercase">
                {l.diagnostics} · {document.diagnostics.length}
              </h4>
              <ul>
                {document.diagnostics.map((diagnostic, i) => (
                  <li key={i}>
                    <Link
                      from="/specs/$month/$day/read/$record"
                      search={(previous) => ({ ...previous, line: diagnostic.line })}
                      resetScroll={false}
                      id={`read-diagnostic-${i}`}
                      className="-mx-2 flex min-h-11 items-baseline gap-2 rounded-md px-2 py-1 text-sm text-ink hover:bg-hover desk:min-h-8"
                      data-diagnostic={diagnostic.line}
                    >
                      <code className="text-blue-ink">L{diagnostic.line}</code>
                      <code className="text-grey-ink">{diagnostic.code}</code>
                      <span translate="no" lang="en">
                        {diagnostic.message}
                      </span>
                    </Link>
                  </li>
                ))}
              </ul>
            </div>
          )}
          <div ref={body} className="px-4 py-4">
            {source ? (
              <pre className="source" data-written="" data-source-of={kind}>
                {sourceLines(document.source).map((text, i) => (
                  <span key={i} data-line={i + 1}>
                    {text}
                  </span>
                ))}
              </pre>
            ) : (
              <div
                className="record"
                data-written=""
                data-rendered-of={kind}
                dangerouslySetInnerHTML={{ __html: document.html }}
              />
            )}
          </div>
          {line !== undefined && (
            <p className="sr-only" aria-live="polite">
              {fill(l.lineOf, { line })}
            </p>
          )}
        </>
      )}
    </section>
  );
}
