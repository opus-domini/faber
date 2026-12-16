import { Link, useParams, useSearch } from "@tanstack/react-router";
import { useEffect, useMemo, useRef } from "react";
import type { Document } from "../api.gen";
import { locks, recordKinds, type RecordKind } from "../facts";
import { LockNotice, useSpec } from "../frame";
import { Icon } from "../icons";
import { count, fill, useLabels } from "../labels";
import { Mark, Notice, Phrase, useTitle } from "../parts";

export function isRecordKind(name: string): name is RecordKind {
  return (recordKinds as readonly string[]).includes(name);
}

export interface Heading {
  level: number;
  line: number;
  text: string;
}

// outlineOf gives the headings of a rendered record, sections and their parts,
// each with the line it starts at. The HTML is parsed, never run.
export function outlineOf(html: string): Heading[] {
  const parsed = new DOMParser().parseFromString(html, "text/html");
  return [...parsed.querySelectorAll("h2, h3")].map((heading) => ({
    level: Number(heading.tagName.slice(1)),
    line: Number(heading.getAttribute("data-line")),
    text: heading.textContent ?? "",
  }));
}

// sourceLines splits a source into its lines, each with its own end, so that
// the lines put together are the source byte for byte.
export function sourceLines(source: string): string[] {
  return source.split(/(?<=\n)/).filter((line) => line !== "");
}

// lineTarget is the block of a record that holds a line: the last element, in
// the order of the page, that starts at or before it.
export function lineTarget(root: Element, line: number): Element | undefined {
  let target: Element | undefined;
  for (const element of root.querySelectorAll("[data-line]")) {
    if (Number(element.getAttribute("data-line")) <= line) {
      target = element;
    }
  }
  return target;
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
  const current = search.line
    ? outline.filter((heading) => heading.line <= search.line!).at(-1)
    : undefined;
  const missingLine = search.line !== undefined && search.line > document.lines;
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
      <div className="grid grid-cols-1 gap-4 desk:grid-cols-[17rem_minmax(0,1fr)] trio:grid-cols-[20rem_minmax(0,1fr)]">
        <aside className="space-y-4">
          <nav
            aria-label={l.records}
            className="overflow-x-auto rounded-lg border border-line bg-panel p-1.5"
          >
            <ul className="flex gap-1 desk:flex-col">
              {recordKinds.map((each) => {
                const other = spec.records[each];
                return (
                  <li key={each} className="shrink-0">
                    <Link
                      to="/specs/$month/$day/read/$record"
                      params={{ ...params, record: each }}
                      id={`read-record-${each}`}
                      className="flex min-h-11 items-center gap-2 rounded-md px-2.5 text-sm text-ink hover:bg-sunk"
                      data-chosen={each === kind ? "" : undefined}
                      aria-current={each === kind ? "page" : undefined}
                      data-read-record={each}
                    >
                      <Icon name="file-text" />
                      <code className="font-semibold">{each}.md</code>
                      <span className="ml-auto pl-2 text-xs whitespace-nowrap text-grey-ink">
                        {other.state === "absent" ? (
                          <Mark token={other.state} ground={false} />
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
                className="hidden rounded-lg border border-line bg-panel desk:block"
              >
                <h3 className="flex min-h-11 items-center justify-between border-b border-line px-4 text-xs font-semibold tracking-wider text-grey-ink uppercase">
                  {l.sections}
                  <span>{outline.length}</span>
                </h3>
                <Outline outline={outline} current={current} place="desk" />
              </nav>
            </>
          )}
        </aside>
        <RecordBody
          document={document}
          kind={kind}
          line={search.line}
          source={search.source === true}
        />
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
            className={`flex min-h-11 items-center gap-2 rounded-md px-2.5 text-sm text-ink hover:bg-sunk desk:min-h-9 ${heading.level === 3 ? "pl-6 text-grey-ink" : ""}`}
            data-chosen={heading === current ? "" : undefined}
            data-outline-level={heading.level}
            data-outline-line={heading.line}
          >
            <span className="min-w-0 flex-1" data-written="">
              {heading.text}
            </span>
            <code className="text-xs text-grey-ink">L{heading.line}</code>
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
    if (line === undefined) {
      return;
    }
    const target = lineTarget(root, line);
    if (target) {
      target.setAttribute("data-chosen", "");
      target.scrollIntoView({ block: "start" });
    }
  }, [line, source, kind, document.html]);
  const toggle =
    "flex min-h-11 items-center rounded-md px-2.5 text-sm font-medium desk:min-h-8 aria-[current=true]:bg-blue-ground aria-[current=true]:text-blue-ink";
  return (
    <section
      className="min-w-0 overflow-hidden rounded-lg border border-line bg-panel"
      data-body={kind}
    >
      <div className="flex flex-wrap items-center gap-2 border-b border-line px-4 py-1.5">
        <h3 className="mr-auto font-mono text-sm font-semibold" id="read-record" translate="no">
          {kind}.md
        </h3>
        {document.state !== "recognized" && <Mark token={document.state} />}
        {document.state !== "absent" && (
          <div className="flex gap-1" role="group" aria-labelledby="read-record">
            <Link
              from="/specs/$month/$day/read/$record"
              search={(previous) => (previous.line ? { line: previous.line } : {})}
              resetScroll={false}
              id="read-rendered"
              className={toggle}
              aria-current={!source}
            >
              {l.rendered}
            </Link>
            <Link
              from="/specs/$month/$day/read/$record"
              search={(previous) => ({ ...previous, source: true as const })}
              resetScroll={false}
              id="read-source"
              className={toggle}
              aria-current={source}
            >
              {l.source}
            </Link>
          </div>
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
                      className="flex min-h-11 items-baseline gap-2 rounded-md py-1 text-sm text-ink hover:bg-sunk desk:min-h-8"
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
          <div ref={body} className="px-4 py-4 desk:px-8">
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
