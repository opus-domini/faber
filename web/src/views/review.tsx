import { Link, useRouter, useSearch } from "@tanstack/react-router";
import { useState, type ReactNode } from "react";
import type { Evaluation, Result, Spec } from "../api.gen";
import { locks, shortRevision } from "../facts";
import { Locked, useSpec, type SpecParams } from "../frame";
import { Icon } from "../icons";
import { count, fill, useLabels } from "../labels";
import { CriterionChip } from "../marks";
import { Inline, Mark, Notice, Panel, Phrase, Severity, useTitle } from "../parts";
import { BackRow, useScreen } from "../screen";
import type { ReviewSearch } from "../search";
import { lookOf, toneClass } from "../states";
import { openAt, resolutions, resolvedAt, resultsOf, type FindingAt } from "../verdicts";

interface Chosen {
  spec: Spec;
  params: SpecParams;
  search: ReviewSearch;
  evaluation: Evaluation;
  // index counts the evaluations of the review from 0.
  index: number;
}

// The columns of a row of findings from 761 px: ID, severity, title, and what
// became of it.
const columns =
  "desk:grid desk:grid-cols-[5.5rem_7.5rem_minmax(0,1fr)_minmax(8rem,11rem)] desk:items-center desk:gap-x-3";

// Review lists the evaluations in record order and shows one at a time: its
// findings in two groups, those open at it and those it decided, and its
// results with the passes behind their count. On a phone a selector stands for
// the list, and a finding is a screen of its own.
export function Review() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/review" });
  useTitle(l.review, spec.title);
  if (locks(spec).review) {
    return <Locked title={l.review} />;
  }
  const { evaluations, findings } = spec.records.review;
  const named = search.rv ? evaluations.find((e) => e.line === search.rv) : undefined;
  const index = named
    ? evaluations.indexOf(named)
    : spec.summary.latest >= 0
      ? spec.summary.latest
      : evaluations.length - 1;
  const evaluation = evaluations[index]!;
  const chosen: Chosen = { spec, params, search, evaluation, index };
  const missing = search.finding && !findings.some((f) => f.id === search.finding);
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.review}
      </h2>
      {search.rv && !named && (
        <Notice data="missing">
          <Phrase label={l.noEvaluationAt} values={{ line: search.rv }} />
        </Notice>
      )}
      {missing && (
        <Notice data="missing">
          <Phrase label={l.noFinding} values={{ id: <code>{search.finding}</code> }} />
        </Notice>
      )}
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-[minmax(15rem,19rem)_minmax(0,1fr)] trio:grid-cols-[minmax(17rem,22rem)_minmax(0,1fr)]">
        <div className="hidden min-w-0 desk:sticky desk:top-4 desk:block desk:max-h-[calc(100dvh-2rem)] desk:overflow-y-auto">
          <Evaluations chosen={chosen} />
        </div>
        <div className="min-w-0 space-y-3">
          <Selector chosen={chosen} />
          <EvaluationView chosen={chosen} />
        </div>
      </div>
    </main>
  );
}

// Evaluations is the list of the evaluations, oldest first.
function Evaluations({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { spec, params } = chosen;
  const evaluations = spec.records.review.evaluations;
  return (
    <Panel
      title={l.evaluations}
      id="review-evaluations"
      aside={count(l, "evaluations", evaluations.length)}
    >
      <ul className="p-1.5">
        {evaluations.map((evaluation, i) => (
          <li key={evaluation.line}>
            <Link
              to="/specs/$month/$day/review"
              params={params}
              search={{ rv: evaluation.line }}
              resetScroll={false}
              id={`review-rv-${evaluation.line}`}
              className="block space-y-1 rounded-md px-2.5 py-2 text-sm text-ink hover:bg-sunk"
              data-chosen={i === chosen.index ? "" : undefined}
              data-evaluation-line={evaluation.line}
            >
              <span className="flex items-center gap-2">
                <b>{fill(l.evaluation, { n: i + 1 })}</b>
                <code className="min-w-0 truncate text-xs" title={evaluation.revision}>
                  {shortRevision(evaluation.revision)}
                </code>
                {i === spec.summary.latest && (
                  <span className="ml-auto text-xs font-semibold text-blue-ink">{l.latest}</span>
                )}
              </span>
              <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
                <Mark token={evaluation.verdict} />
                <span className="text-xs text-grey-ink">
                  {fill(l.openCount, { n: evaluation.open.length })} ·{" "}
                  {fill(l.resolved, { n: resolutions(evaluation) })}
                </span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </Panel>
  );
}

// Selector stands for the list on a phone: the evaluation shown, and the one
// before and after it.
function Selector({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { spec, params, search, evaluation, index } = chosen;
  const evaluations = spec.records.review.evaluations;
  const arrow = (to: Evaluation | undefined, label: string, which: "previous" | "next") =>
    to ? (
      <Link
        to="/specs/$month/$day/review"
        params={params}
        search={{ rv: to.line }}
        resetScroll={false}
        id={`review-${which}`}
        aria-label={label}
        title={label}
        className="flex size-11 shrink-0 items-center justify-center rounded-md border border-line hover:bg-sunk"
      >
        <Icon name={which === "previous" ? "chevron-left" : "chevron-right"} />
      </Link>
    ) : (
      <span
        aria-disabled="true"
        className="flex size-11 shrink-0 items-center justify-center rounded-md border border-line text-grey-ink opacity-50"
      >
        <Icon name={which === "previous" ? "chevron-left" : "chevron-right"} />
      </span>
    );
  return (
    <div
      className={`flex items-center gap-2 rounded-lg border border-line bg-panel p-2 desk:hidden ${search.finding ? "hidden" : ""}`}
      data-selector=""
    >
      {arrow(evaluations[index - 1], l.previousEvaluation, "previous")}
      <div className="min-w-0 flex-1 space-y-1 px-1">
        <span className="block text-xs text-grey-ink">
          {fill(l.evaluationPlace, { n: index + 1, total: evaluations.length })}
        </span>
        <code className="block truncate text-sm font-semibold" title={evaluation.revision}>
          {shortRevision(evaluation.revision)}
        </code>
        <Mark token={evaluation.verdict} />
      </div>
      {arrow(evaluations[index + 1], l.nextEvaluation, "next")}
    </div>
  );
}

// EvaluationView shows one evaluation: its verdict and revision, its findings
// in two groups and its results.
function EvaluationView({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { spec, params, search, evaluation, index } = chosen;
  const total = spec.records.review.evaluations.length;
  const latest = spec.records.review.evaluations[spec.summary.latest];
  const open = openAt(spec, index);
  const resolved = resolvedAt(spec, index);
  const later = index < total - 1;
  // On a phone the chosen finding takes the place of the rest, and the frame
  // of the evaluation gives way to the screen of the finding.
  const screen = Boolean(search.finding);
  const away = screen ? "hidden desk:block" : "";
  return (
    <Panel
      title={fill(l.evaluationPlace, { n: index + 1, total })}
      id="review-evaluation"
      head={screen ? "hidden desk:flex" : "flex"}
      {...(screen
        ? {
            frame:
              "desk:overflow-hidden desk:rounded-lg desk:border desk:border-line desk:bg-panel",
          }
        : {})}
      aside={
        <Link
          to="/specs/$month/$day/read/$record"
          params={{ ...params, record: "review" }}
          search={{ line: evaluation.line }}
          id="review-read"
          className="inline-flex min-h-11 items-center font-mono text-sm text-blue-ink desk:min-h-0"
          translate="no"
        >
          review.md L{evaluation.line}
        </Link>
      }
    >
      <div
        className={screen ? "desk:space-y-5 desk:px-4 desk:py-3" : "space-y-5 px-4 py-3"}
        data-evaluation={evaluation.line}
      >
        <div className={`space-y-2 ${away}`}>
          <div className="flex flex-wrap items-center gap-2">
            <Mark token={evaluation.verdict} />
            <code className="rounded bg-sunk px-1.5 py-0.5 text-xs">{evaluation.phase}</code>
          </div>
          <p className="text-sm" data-written="">
            <Inline text={evaluation.revision} />
          </p>
          {latest && latest !== evaluation && (
            <p
              className="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-md border border-line bg-sunk px-3 py-2 text-sm"
              data-not-latest=""
            >
              <Icon name="clock" />
              <span className="flex-1">{l.notTheLatest}</span>
              <Link
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: latest.line }}
                resetScroll={false}
                id="review-latest"
                className="inline-flex min-h-11 items-center font-semibold text-blue-ink hover:underline desk:min-h-0"
              >
                {fill(l.goToEvaluation, { n: spec.summary.latest + 1 })}
              </Link>
            </p>
          )}
        </div>
        <Group
          chosen={chosen}
          id="review-open"
          title={l.openAtThis}
          rows={open}
          none={l.noOpenFinding}
          column={later ? l.afterThis : l.decision}
          fate={(row) => <Later row={row} later={later} />}
        />
        <Group
          chosen={chosen}
          id="review-resolved"
          title={l.resolvedAtThis}
          rows={resolved}
          none={l.noResolution}
          column={l.decision}
          fate={(row) => row.decision && <Mark token={row.decision.status} />}
        />
        <Criteria chosen={chosen} />
      </div>
    </Panel>
  );
}

// Later says what became of a finding open at the evaluation: its resolution
// or else the last decision a later evaluation wrote. At the last evaluation
// it gives the decision this one wrote, which kept the finding open.
function Later({ row, later }: { row: FindingAt; later: boolean }) {
  const l = useLabels();
  if (!later) {
    return row.decision ? <Mark token={row.decision.status} /> : null;
  }
  if (!row.after) {
    return <span className="text-sm text-grey-ink">{l.noLaterDecision}</span>;
  }
  return (
    <span className="text-sm text-grey-ink">
      <Phrase
        label={l.decidedIn}
        values={{
          status: <span translate="no">{row.after.decision.status}</span>,
          n: row.after.number,
        }}
      />
    </span>
  );
}

// Group is one of the two groups of findings, one line each, the last column
// saying what became of each.
function Group({
  chosen,
  id,
  title,
  rows,
  none,
  column,
  fate,
}: {
  chosen: Chosen;
  id: string;
  title: string;
  rows: FindingAt[];
  none: string;
  column: string;
  fate: (row: FindingAt) => ReactNode;
}) {
  const l = useLabels();
  const { search } = chosen;
  const holds = rows.some((row) => row.id === search.finding);
  const away = search.finding && !holds ? "hidden desk:block" : "";
  return (
    <section aria-labelledby={id} className={`space-y-2 ${away}`} data-group={id}>
      <div className={`flex items-baseline gap-2 ${search.finding ? "hidden desk:flex" : "flex"}`}>
        <h4 id={id} className="font-semibold">
          {title}
        </h4>
        <span className="text-sm text-grey-ink" data-group-count="">
          {count(l, "findings", rows.length)}
        </span>
      </div>
      {rows.length === 0 ? (
        <p className="text-sm text-grey-ink">{none}</p>
      ) : (
        <div
          className={
            search.finding
              ? "desk:overflow-hidden desk:rounded-md desk:border desk:border-line"
              : "overflow-hidden rounded-md border border-line"
          }
        >
          <div
            aria-hidden="true"
            className={`hidden border-b border-line bg-sunk px-3 py-1.5 text-xs font-semibold text-grey-ink ${columns}`}
          >
            <span>{l.finding}</span>
            <span>{l.severity}</span>
            <span>{l.title}</span>
            <span>{column}</span>
          </div>
          <ul>
            {rows.map((row, i) => (
              <FindingRow
                key={row.id}
                chosen={chosen}
                row={row}
                fate={fate(row)}
                place={{ index: i + 1, total: rows.length }}
              />
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}

function FindingRow({
  chosen,
  row,
  fate,
  place,
}: {
  chosen: Chosen;
  row: FindingAt;
  fate: ReactNode;
  place: { index: number; total: number };
}) {
  const { params, search, evaluation } = chosen;
  const current = search.finding === row.id;
  return (
    <li
      className={
        current
          ? "desk:border-b desk:border-line desk:last:border-b-0"
          : `border-b border-line last:border-b-0 ${search.finding ? "hidden desk:block" : ""}`
      }
    >
      <Link
        to="/specs/$month/$day/review"
        params={params}
        search={{ rv: evaluation.line, ...(current ? {} : { finding: row.id }) }}
        state={{ fromList: true }}
        resetScroll={false}
        id={`review-finding-${row.id}`}
        aria-expanded={current}
        className={`min-h-11 flex-wrap items-center gap-x-2 gap-y-1 px-3 py-1.5 text-sm text-ink hover:bg-sunk ${current ? "hidden desk:grid" : "flex"} ${columns}`}
        data-chosen={current ? "" : undefined}
        data-finding={row.id}
      >
        <code className="font-semibold text-blue-ink">{row.id}</code>
        <span>{row.finding && <Severity token={row.finding.severity} />}</span>
        <span className="w-full min-w-0 truncate desk:w-auto" data-written="">
          {row.finding ? <Inline text={row.finding.title} /> : ""}
        </span>
        <span className="hidden desk:block">{fate}</span>
      </Link>
      {current && <FindingDetail chosen={chosen} row={row} fate={fate} place={place} />}
    </li>
  );
}

// FindingDetail opens a finding: its passage as the review wrote it, and the
// decision of this evaluation or what a later one decided.
function FindingDetail({
  chosen,
  row,
  fate,
  place,
}: {
  chosen: Chosen;
  row: FindingAt;
  fate: ReactNode;
  place: { index: number; total: number };
}) {
  const l = useLabels();
  const router = useRouter();
  const { params, evaluation, index } = chosen;
  const { finding } = row;
  useScreen("review-back", row.id);
  const toList = () =>
    void router.navigate({
      to: "/specs/$month/$day/review",
      params,
      search: { rv: evaluation.line },
    });
  return (
    <div className="space-y-3 desk:space-y-0" data-finding-detail={row.id}>
      <BackRow
        id="review-back"
        label={fill(l.backToEvaluation, { n: index + 1 })}
        toList={toList}
        place={{
          index: place.index,
          text: fill(l.findingPlace, { n: place.index, total: place.total }),
        }}
      >
        {fill(l.evaluation, { n: index + 1 })}
      </BackRow>
      <div className="space-y-3 rounded-lg border border-line bg-panel px-4 py-3 desk:rounded-none desk:border-0 desk:border-t desk:bg-sunk desk:px-3">
        <div className="flex flex-wrap items-center gap-2 desk:hidden">
          <code className="font-semibold">{row.id}</code>
          {finding && <Severity token={finding.severity} />}
          {fate}
        </div>
        {finding && (
          <p className="font-semibold desk:hidden" data-written="">
            <Inline text={finding.title} />
          </p>
        )}
        {finding ? (
          <>
            <div
              className="record text-sm"
              data-written=""
              data-passage=""
              dangerouslySetInnerHTML={{ __html: finding.passage.html }}
            />
            <Link
              to="/specs/$month/$day/read/$record"
              params={{ ...params, record: "review" }}
              search={{ line: finding.line }}
              className="inline-flex min-h-11 items-center font-mono text-xs text-blue-ink desk:min-h-0"
              translate="no"
            >
              review.md L{finding.line}
            </Link>
          </>
        ) : (
          <p className="text-sm text-grey-ink">
            <Phrase label={l.undescribed} values={{ id: <code>{row.id}</code> }} />
          </p>
        )}
        {row.decision && (
          <section aria-labelledby="review-decision" className="space-y-1.5" data-decision="">
            <h5 id="review-decision" className="text-sm font-semibold">
              {l.decision}
            </h5>
            <div className="flex flex-wrap items-center gap-2">
              <Mark token={row.decision.status} />
              <Link
                to="/specs/$month/$day/read/$record"
                params={{ ...params, record: "review" }}
                search={{ line: row.decision.line }}
                className="ml-auto inline-flex min-h-11 items-center font-mono text-xs text-blue-ink desk:min-h-0"
                translate="no"
              >
                review.md L{row.decision.line}
              </Link>
            </div>
            {row.decision.text && (
              <p className="text-sm" data-written="">
                <Inline text={row.decision.text} />
              </p>
            )}
          </section>
        )}
      </div>
    </div>
  );
}

// Criteria shows the results of the evaluation: a count of each status, the
// results that do not pass with their explanation, and the passes behind
// their count.
function Criteria({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const [passes, setPasses] = useState(false);
  const { params, search, evaluation } = chosen;
  const results = resultsOf(evaluation.results);
  return (
    <section
      aria-labelledby="review-criteria"
      className={`space-y-2 ${search.finding ? "hidden desk:block" : ""}`}
      data-results=""
    >
      <div className="flex items-baseline gap-2">
        <h4 id="review-criteria" className="font-semibold">
          {l.criteriaAtThis}
        </h4>
        <span className="text-sm text-grey-ink">
          {count(l, "results", evaluation.results.length)}
        </span>
      </div>
      {evaluation.results.length === 0 ? (
        <p className="text-sm text-grey-ink">{l.noResults}</p>
      ) : (
        <>
          <ul className="grid grid-cols-[repeat(auto-fit,minmax(7rem,1fr))] gap-2" data-tallies="">
            {results.tallies.map((tally) => (
              <li
                key={tally.status}
                className={`flex items-center gap-2 rounded-md px-3 py-2 ${toneClass[lookOf(tally.status).tone]}`}
                data-tally={tally.status}
              >
                <Icon name={lookOf(tally.status).icon} />
                <b className="text-lg">{tally.count}</b>
                <span className="text-sm font-medium" translate="no">
                  {tally.status}
                </span>
              </li>
            ))}
          </ul>
          <div className="overflow-hidden rounded-md border border-line">
            <ul data-not-passing="">
              {results.notPassing.map((result) => (
                <ResultRow key={result.id} params={params} result={result} whole />
              ))}
            </ul>
            {results.passes.length > 0 && (
              <>
                <button
                  type="button"
                  onClick={() => setPasses(!passes)}
                  aria-expanded={passes}
                  id="review-passes"
                  className={`flex min-h-11 w-full items-center gap-2 px-3 text-left text-sm font-semibold text-blue-ink hover:bg-sunk ${results.notPassing.length > 0 ? "border-t border-line" : ""}`}
                >
                  {passes ? l.hidePasses : fill(l.showPasses, { n: results.passes.length })}
                  <span className="ml-auto">
                    <Icon name={passes ? "chevron-left" : "chevron-right"} />
                  </span>
                </button>
                {passes && (
                  <ul className="border-t border-line" data-passes="">
                    {results.passes.map((result) => (
                      <ResultRow key={result.id} params={params} result={result} whole={false} />
                    ))}
                  </ul>
                )}
              </>
            )}
          </div>
        </>
      )}
    </section>
  );
}

function ResultRow({
  params,
  result,
  whole,
}: {
  params: SpecParams;
  result: Result;
  whole: boolean;
}) {
  return (
    <li
      className="flex flex-wrap items-start gap-x-3 gap-y-1 border-b border-line px-3 py-2 last:border-b-0"
      data-criterion-result={result.id}
    >
      <span className="flex items-center gap-2">
        <CriterionChip id={result.id} />
        <Mark token={result.status} />
      </span>
      <span
        className={`min-w-0 flex-1 basis-60 text-sm ${whole ? "" : "truncate"}`}
        data-written=""
      >
        <Inline text={result.text} />
      </span>
      <Link
        to="/specs/$month/$day/read/$record"
        params={{ ...params, record: "review" }}
        search={{ line: result.line }}
        className="inline-flex min-h-11 min-w-11 items-center justify-end font-mono text-xs text-blue-ink desk:min-h-0 desk:min-w-0"
        translate="no"
      >
        L{result.line}
      </Link>
    </li>
  );
}
