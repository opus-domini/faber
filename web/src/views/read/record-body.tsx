import { Link } from "@tanstack/react-router";
import type { Document, Item } from "../../api.gen";
import { Icon, type IconName } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Notice } from "../../components/notice";
import { Segments, segment } from "../../components/segments";
import { recordKinds, type RecordKind } from "../../domain/facts";
import { count, fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { RecordState } from "../../spec/marks";
import { RecordContent } from "../../spec/record-content";
import { useSpec } from "../../spec/context";
import { RecordChoices, OutstandingChoices } from "./record-choices";
import { RecordCriteria } from "./record-criteria";
import { RecordFacts } from "./record-facts";
import { RecordLegend } from "./record-legend";
import { RecordPlan } from "./record-plan";
import { RecordExecution } from "./record-execution";
import { RecordReview } from "./record-review";
import { RecordResearch } from "./record-research";
import type { Heading } from "./use-current-section";
import { useRecordLinks } from "./use-record-links";
import type { useRecordPosition } from "./use-record-position";

// sourceLines splits a source into its lines, each with its own end, so that
// the lines put together are the source byte for byte.
function sourceLines(source: string): string[] {
  return source.split(/(?<=\n)/).filter((line) => line !== "");
}

// A control of the head is an icon where its panel has no room for the words of
// all of them. The narrowest head has a second line for the form of the record.
function HeadLabel({ icon, text, form }: { icon: IconName; text: string; form?: boolean }) {
  return (
    <>
      <span className={`@min-[36rem]:hidden ${form ? "@max-[23rem]:hidden" : ""}`}>
        <Icon name={icon} />
      </span>
      <span className={`@max-[36rem]:sr-only ${form ? "@max-[23rem]:not-sr-only" : ""}`}>
        {text}
      </span>
    </>
  );
}

// RecordBody draws a record as written, rendered or as its source, and marks
// the block that holds the chosen line.
export function RecordBody({
  document,
  items,
  kind,
  line,
  source,
  titles,
  section,
  position: { body, bindBody, switchMode, targets },
}: {
  document: Document;
  items: Item[];
  kind: RecordKind;
  line: number | undefined;
  source: boolean;
  titles: boolean;
  section: Heading | undefined;
  position: ReturnType<typeof useRecordPosition>;
}) {
  const l = useLabels();
  useRecordLinks(body, source, document.html, document.kind);
  return (
    <section
      className="min-w-0 overflow-clip rounded-panel border border-line bg-panel"
      data-body={kind}
    >
      <div className="record-inset @container border-b border-line bg-panel" data-record-head="">
        <div className="flex min-h-target items-center gap-x-2 gap-y-1 py-0.5 @max-[23rem]:flex-wrap @max-[23rem]:py-2">
          <h3
            className="min-w-0 truncate font-mono text-sm font-semibold"
            id="read-record"
            translate="no"
          >
            {kind}.md
          </h3>
          {document.state !== "recognized" && <RecordState state={document.state} />}
          <span
            className="min-w-0 flex-1 truncate text-sm text-muted @max-[23rem]:basis-full"
            title={section?.text}
            data-written=""
          >
            {section && (
              <span className="hidden @min-[30rem]:inline" data-reading-section="">
                / {section.text}
              </span>
            )}
          </span>
          {!source && foldable(document) && (
            <Link
              from="/specs/$month/$day/read/$record"
              search={titles ? {} : { titles: true as const }}
              resetScroll={false}
              id="read-titles"
              role="button"
              aria-pressed={titles}
              title={l.titlesOnly}
              data-chosen={titles ? "" : undefined}
              className={`${segment} border border-line`}
            >
              <HeadLabel icon="chevrons-down-up" text={l.titlesOnly} />
            </Link>
          )}
          {!source && <RecordLegend document={document} items={items} />}
          {document.state !== "absent" && document.state !== "unreadable" && (
            <span className="ml-auto shrink-0">
              <Segments labelledBy="read-record">
                <Link
                  from="/specs/$month/$day/read/$record"
                  search={(previous) => (previous.line ? { line: previous.line } : {})}
                  resetScroll={false}
                  activeOptions={{ exact: true }}
                  onClick={(event) => switchMode(event, false)}
                  id="read-rendered"
                  title={l.rendered}
                  className={segment}
                  data-chosen={source ? undefined : ""}
                >
                  <HeadLabel icon="eye" text={l.rendered} form />
                </Link>
                <Link
                  from="/specs/$month/$day/read/$record"
                  search={(previous) => ({
                    ...(previous.line && { line: previous.line }),
                    source: true as const,
                  })}
                  resetScroll={false}
                  activeOptions={{ exact: true }}
                  onClick={(event) => switchMode(event, true)}
                  id="read-source"
                  title={l.source}
                  className={segment}
                  data-chosen={source ? "" : undefined}
                >
                  <HeadLabel icon="code" text={l.source} form />
                </Link>
              </Segments>
            </span>
          )}
        </div>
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
                        search={(previous) => ({
                          ...(previous.source && { source: true as const }),
                          line: diagnostic.line,
                        })}
                        resetScroll={false}
                        id={`read-diagnostic-${i}`}
                        className="-mx-2 flex min-h-target flex-wrap content-center items-baseline gap-2 rounded-control px-2 py-1 text-sm text-ink hover:bg-hover desk:min-h-8"
                        data-diagnostic={diagnostic.line}
                      >
                        <code className="text-accent">L{diagnostic.line}</code>
                        <code className="text-muted">{diagnostic.code}</code>
                        <span className="min-w-0 flex-1" translate="no" lang="en">
                          <Inline text={diagnostic.message} />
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
            <div
              ref={bindBody}
              className="record-inset @container py-4"
              data-titles={titles ? "" : undefined}
            >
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
                      {targets.facts && (
                        <RecordFacts targets={targets.facts} approval={document.approval} />
                      )}
                      <RecordCriteria
                        document={document}
                        targets={targets}
                        titles={titles}
                        line={line}
                      />
                      <RecordChoices document={document} targets={targets} />
                      <RecordPlan document={document} targets={targets} />
                      <RecordExecution document={document} items={items} targets={targets} />
                      <RecordReview document={document} targets={targets} />
                      <RecordResearch document={document} targets={targets} />
                    </>
                  )}
                </>
              )}
            </div>
          )}
          <RecordEnd document={document} />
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

// Titles alone help only where the items of a record hold more than a title.
function foldable(record: Document): boolean {
  return [
    record.criteria,
    record.scope,
    record.choices,
    record.items,
    record.events,
    record.evaluations,
    record.recommendations,
  ].some((list) => list.length);
}

// The end of a record says so, and leads to the next one the spec has.
function RecordEnd({ document }: { document: Document }) {
  const {
    data: { records },
    params,
  } = useSpec();
  const l = useLabels();
  const next = recordKinds
    .slice(recordKinds.findIndex((kind) => kind === document.kind) + 1)
    .find((kind) => records[kind].state !== "absent");
  return (
    <footer className="record-inset flex flex-wrap items-center justify-between gap-x-4 border-t border-line text-sm text-muted">
      <span className="py-3">
        <Phrase
          label={l.endOfRecord}
          values={{
            record: <code>{document.kind}.md</code>,
            lines: count(l, "lines", document.lines),
          }}
        />
      </span>
      {next && (
        <Link
          to="/specs/$month/$day/read/$record"
          params={{ ...params, record: next }}
          id="read-next"
          className="flex min-h-target items-center gap-1 text-accent hover:underline"
        >
          <span>
            <Phrase label={l.nextRecord} values={{ record: <code>{next}.md</code> }} />
          </span>
          <Icon name="chevron-right" />
        </Link>
      )}
    </footer>
  );
}
