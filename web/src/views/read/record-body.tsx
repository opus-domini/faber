import { Link } from "@tanstack/react-router";
import type { Document } from "../../api.gen";
import { Notice } from "../../components/notice";
import { Segments, segment } from "../../components/segments";
import type { RecordKind } from "../../domain/facts";
import { fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { RecordState } from "../../spec/marks";
import { RecordContent } from "../../spec/record-content";
import { RecordChoices, OutstandingChoices } from "./record-choices";
import { RecordCriteria } from "./record-criteria";
import { useRecordLinks } from "./use-record-links";
import type { useRecordPosition } from "./use-record-position";

// sourceLines splits a source into its lines, each with its own end, so that
// the lines put together are the source byte for byte.
function sourceLines(source: string): string[] {
  return source.split(/(?<=\n)/).filter((line) => line !== "");
}

// RecordBody draws a record as written, rendered or as its source, and marks
// the block that holds the chosen line.
export function RecordBody({
  document,
  kind,
  line,
  source,
  position: { body, bindBody, switchMode, targets },
}: {
  document: Document;
  kind: RecordKind;
  line: number | undefined;
  source: boolean;
  position: ReturnType<typeof useRecordPosition>;
}) {
  const l = useLabels();
  useRecordLinks(body, source, document.html, document.kind);
  return (
    <section
      className="min-w-0 overflow-clip rounded-panel border border-line bg-panel"
      data-body={kind}
    >
      <div
        className="record-inset flex min-h-target flex-wrap items-center gap-2 border-b border-line bg-panel py-0.5"
        data-record-head=""
      >
        <h3 className="mr-auto font-mono text-sm font-semibold" id="read-record" translate="no">
          {kind}.md
        </h3>
        {document.state !== "recognized" && <RecordState state={document.state} />}
        {document.state !== "absent" && document.state !== "unreadable" && (
          <Segments labelledBy="read-record">
            <Link
              from="/specs/$month/$day/read/$record"
              search={(previous) => (previous.line ? { line: previous.line } : {})}
              resetScroll={false}
              activeOptions={{ exact: true }}
              onClick={(event) => switchMode(event, false)}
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
              onClick={(event) => switchMode(event, true)}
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
        <p className="record-inset py-6 text-muted" data-absent="">
          <Phrase label={l.absentRecord} values={{ record: <code>{kind}.md</code> }} />
        </p>
      ) : (
        <>
          {kind === "requirements" &&
            (document.state === "invalid" ||
              document.state === "unreadable" ||
              document.state === "partial") && (
              <div className="record-inset pt-3">
                <Notice data="trace-unavailable">{l.traceUnavailable}</Notice>
              </div>
            )}
          {document.invalid_utf8 && (
            <div className="record-inset pt-3">
              <Notice data="utf8">
                <Phrase label={l.invalidUtf8} values={{ record: <code>{kind}.md</code> }} />
              </Notice>
            </div>
          )}
          {document.diagnostics.length > 0 && (
            <div className="record-inset border-b border-line py-2">
              <h4 className="text-xs font-semibold tracking-wider text-muted uppercase">
                {l.diagnostics} · {document.diagnostics.length}
              </h4>
              <ul>
                {document.diagnostics.map((diagnostic, i) => (
                  <li key={i}>
                    {document.state === "unreadable" ? (
                      <span className="text-sm" lang="en" translate="no">
                        {diagnostic.message}
                      </span>
                    ) : (
                      <Link
                        from="/specs/$month/$day/read/$record"
                        search={(previous) => ({ ...previous, line: diagnostic.line })}
                        resetScroll={false}
                        id={`read-diagnostic-${i}`}
                        className="-mx-2 flex min-h-target items-baseline gap-2 rounded-control px-2 py-1 text-sm text-ink hover:bg-hover desk:min-h-8"
                        data-diagnostic={diagnostic.line}
                      >
                        <code className="text-accent">L{diagnostic.line}</code>
                        <code className="text-muted">{diagnostic.code}</code>
                        <span translate="no" lang="en">
                          {diagnostic.message}
                        </span>
                      </Link>
                    )}
                  </li>
                ))}
              </ul>
            </div>
          )}
          {!source && <OutstandingChoices document={document} />}
          {document.state !== "unreadable" && (
            <div ref={bindBody} className="record-inset @container py-4">
              {source ? (
                <pre className="source" data-written="" data-source-of={kind}>
                  {sourceLines(document.source).map((text, i) => (
                    <span key={i} data-line={i + 1}>
                      {text}
                    </span>
                  ))}
                </pre>
              ) : (
                <>
                  <RecordContent content={document} data-written="" data-rendered-of={kind} />
                  {targets && (
                    <>
                      <RecordCriteria document={document} targets={targets} />
                      <RecordChoices document={document} targets={targets} />
                    </>
                  )}
                </>
              )}
            </div>
          )}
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
