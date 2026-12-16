import { Link, useLocation, useRouter, useSearch } from "@tanstack/react-router";
import { useEffect, useLayoutEffect, useState, type ReactNode } from "react";
import type { Decision, Evaluation, Result, Spec } from "../api.gen";
import { locks, shortRevision } from "../facts";
import { Locked, useSpec, type SpecParams } from "../frame";
import { Icon } from "../icons";
import { count, fill, useLabels } from "../labels";
import { CriterionChip, Phase } from "../marks";
import {
  Heading,
  Inline,
  LineLink,
  Mark,
  Notice,
  Panel,
  Phrase,
  Severity,
  pinned,
  rowText,
  useTitle,
} from "../parts";
import { revealInColumn, revealLater } from "../place";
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

// The columns of the findings from 761 px: ID, severity, title, and what
// became of it. The rows of both groups share them, each as wide as its
// widest cell in either group, and the title takes the rest, so every title
// starts at one edge.
const columns =
  "desk:grid desk:grid-cols-[auto_auto_minmax(0,1fr)_auto] desk:items-center desk:gap-x-3";
const shared = "desk:col-span-full desk:grid desk:grid-cols-subgrid";

// The room the start of an opened finding takes under its row: its heading and
// the first lines of its passage.
const findingStart = 160;

// The row a reader chose a finding by, and where it stood on the screen: the
// finding opens under its row and another one closes, and the row stays where
// the reader saw it.
let clicked: { id: string; top: number } | undefined;

// Review lists the evaluations in record order and shows one at a time: its
// findings in two groups, those open at it and those it decided, and its
// results with the passes behind their count. On a phone and in a narrow
// window a selector stands for the list, and on a phone a finding is a screen
// of its own.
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
  // A finding of the review that this evaluation neither holds open nor
  // resolves leads to the evaluation that raised it.
  const finding = search.finding;
  const elsewhere =
    finding &&
    !missing &&
    !evaluation.open.includes(finding) &&
    !resolvedAt(spec, index).some((row) => row.id === finding)
      ? finding
      : undefined;
  const raised = elsewhere ? evaluations.find((e) => e.open.includes(elsewhere)) : undefined;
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
      {elsewhere && (
        <Notice data="elsewhere">
          <span className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
            <span>
              <Phrase
                label={l.notAtEvaluation}
                values={{ id: <code>{elsewhere}</code>, n: index + 1 }}
              />
            </span>
            {raised && (
              <Link
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: raised.line, finding: elsewhere }}
                id="review-raised"
                className="inline-flex min-h-11 items-center font-medium text-blue-ink underline-offset-4 hover:underline desk:min-h-0"
              >
                {fill(l.openAtRaised, { n: evaluations.indexOf(raised) + 1 })}
              </Link>
            )}
          </span>
        </Notice>
      )}
      <div className="grid grid-cols-1 items-start gap-4 trio:grid-cols-[15rem_minmax(0,1fr)]">
        <div className={`hidden min-w-0 trio:block ${pinned}`}>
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
  const { spec, params, evaluation } = chosen;
  const evaluations = spec.records.review.evaluations;
  // The chosen evaluation is brought into sight in its column.
  useEffect(
    () => revealInColumn(() => document.getElementById(`review-rv-${evaluation.line}`)),
    [evaluation.line],
  );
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
              className="block space-y-1 rounded-md px-2.5 py-2 text-sm text-ink hover:bg-hover"
              data-chosen={i === chosen.index ? "" : undefined}
              data-evaluation-line={evaluation.line}
            >
              <span className="flex items-center gap-2">
                <b className="whitespace-nowrap">{fill(l.evaluation, { n: i + 1 })}</b>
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

// useArrows gives the links to the evaluation before and after the one shown,
// where the list of the evaluations does not stand beside it, or a faint
// place where there is none. A single evaluation has no arrows.
function useArrows(chosen: Chosen, place: "selector" | "head") {
  const l = useLabels();
  const { spec, params, index } = chosen;
  const evaluations = spec.records.review.evaluations;
  const size = place === "selector" ? "size-11" : "size-8";
  const arrow = (to: Evaluation | undefined, label: string, which: "previous" | "next") => {
    const icon = which === "previous" ? "chevron-left" : "chevron-right";
    return to ? (
      <Link
        to="/specs/$month/$day/review"
        params={params}
        search={{ rv: to.line }}
        resetScroll={false}
        id={place === "selector" ? `review-${which}` : `review-head-${which}`}
        aria-label={label}
        title={label}
        className={`flex ${size} shrink-0 items-center justify-center rounded-md border border-line hover:bg-hover`}
      >
        <Icon name={icon} />
      </Link>
    ) : (
      <span
        aria-disabled="true"
        className={`flex ${size} shrink-0 items-center justify-center rounded-md border border-line text-grey-ink opacity-50`}
      >
        <Icon name={icon} />
      </span>
    );
  };
  return evaluations.length < 2
    ? undefined
    : {
        previous: arrow(evaluations[index - 1], l.previousEvaluation, "previous"),
        next: arrow(evaluations[index + 1], l.nextEvaluation, "next"),
      };
}

// Selector stands for the list on a phone, where the findings need the
// width: the evaluation shown, and the one before and after it. On a desk
// narrower than the list and the evaluation side by side, the head of the
// evaluation holds the arrows.
function Selector({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { spec, search, evaluation, index } = chosen;
  const evaluations = spec.records.review.evaluations;
  const arrows = useArrows(chosen, "selector");
  return (
    <div
      className={`flex items-center gap-2 rounded-lg border border-line bg-panel p-2 desk:hidden ${search.finding ? "hidden" : ""}`}
      data-selector=""
    >
      {arrows?.previous}
      <div className="min-w-0 flex-1 space-y-1 px-1">
        <span className="block text-xs text-grey-ink">
          {fill(l.evaluationPlace, { n: index + 1, total: evaluations.length })}
        </span>
        <code className="block truncate text-sm font-semibold" title={evaluation.revision}>
          {shortRevision(evaluation.revision)}
        </code>
        <Mark token={evaluation.verdict} />
      </div>
      {arrows?.next}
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
  const before = new Set(spec.records.review.evaluations[index - 1]?.open ?? []);
  const arrows = useArrows(chosen, "head");
  // On a phone the chosen finding takes the place of the rest, and the frame
  // of the evaluation gives way to the screen of the finding.
  const screen = Boolean(search.finding);
  const away = screen ? "hidden desk:block" : "";
  const fromList = useLocation({ select: (location) => location.state.fromList });
  // A finding the address chose is brought to the top with the heading of its
  // group and the heads of the columns, when they fit with the row and the
  // start of the finding; else the row alone.
  useEffect(() => {
    if (!search.finding || fromList) {
      return;
    }
    return revealLater(() => {
      const row = document.getElementById(`review-finding-${search.finding}`);
      const group = row?.closest("[data-group]");
      if (!row || !group) {
        return row;
      }
      const room =
        window.innerHeight -
        (parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) || 0);
      const needs =
        row.getBoundingClientRect().bottom + findingStart - group.getBoundingClientRect().top;
      return needs <= room ? group : row;
    }, "start");
  }, [search.finding, fromList]);
  useLayoutEffect(() => {
    const was = clicked;
    clicked = undefined;
    const row = was && document.getElementById(`review-finding-${was.id}`);
    if (!was || !row || row.getClientRects().length === 0) {
      return;
    }
    window.scrollBy(0, row.getBoundingClientRect().top - was.top);
    // Then as much of the finding as the screen holds, the row kept in sight.
    const detail = document.querySelector(`[data-finding-detail="${was.id}"]`);
    if (detail) {
      const room = parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) || 0;
      const below = detail.getBoundingClientRect().bottom - window.innerHeight;
      const above = row.getBoundingClientRect().top - room;
      if (below > 0 && above > 0) {
        window.scrollBy(0, Math.min(below + 16, above));
      }
    }
  }, [search.finding]);
  return (
    <Panel
      title={fill(l.evaluationPlace, { n: index + 1, total })}
      id="review-evaluation"
      head={screen ? "hidden desk:flex" : "flex"}
      {...(screen
        ? {
            frame: "desk:overflow-clip desk:rounded-lg desk:border desk:border-line desk:bg-panel",
          }
        : {})}
      aside={
        <span className="flex items-center gap-3">
          {arrows && (
            <span className="hidden gap-1.5 desk:flex trio:hidden" data-head-arrows="">
              {arrows.previous}
              {arrows.next}
            </span>
          )}
          <LineLink params={params} record="review" line={evaluation.line} id="review-read" />
        </span>
      }
    >
      <div
        className={screen ? "desk:space-y-5 desk:px-4 desk:py-3" : "space-y-5 px-4 py-3"}
        data-evaluation={evaluation.line}
      >
        <div className={`space-y-2 ${away}`}>
          <dl className="grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-4 gap-y-1.5 text-sm">
            <dt className="text-grey-ink">{l.verdict}</dt>
            <dd className="flex">
              <Mark token={evaluation.verdict} />
            </dd>
            {evaluation.phase && (
              <>
                <dt className="text-grey-ink">{l.phase}</dt>
                <dd className="flex">
                  <Phase phase={evaluation.phase} />
                </dd>
              </>
            )}
            <dt className="text-grey-ink">{l.revision}</dt>
            <dd className="break-words" data-written="">
              <WholeRevision revision={evaluation.revision} />
            </dd>
          </dl>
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
        <div className={`flex flex-col gap-y-5 ${columns}`} data-groups="">
          <Group
            chosen={chosen}
            id="review-open"
            title={l.openAtThis}
            rows={open}
            none={l.noOpenFinding}
            column={later ? l.afterThis : l.decision}
            fate={(row) => <Later row={row} later={later} raised={!before.has(row.id)} />}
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
        </div>
        <Criteria chosen={chosen} />
      </div>
    </Panel>
  );
}

// WholeRevision writes the revision of an evaluation whole: its commit as
// code, as every other place writes it, and the words after it as the review
// writes them.
function WholeRevision({ revision }: { revision: string }) {
  const commit = /^`?([0-9a-f]{7,40})`?(?=\s|$)/i.exec(revision.trim());
  if (!commit) {
    return <Inline text={revision} />;
  }
  const rest = revision.trim().slice(commit[0].length);
  return (
    <>
      <code className="text-xs" translate="no">
        {commit[1]}
      </code>
      {rest && <Inline text={rest} />}
    </>
  );
}

// Later says what became of a finding open at the evaluation: its resolution
// or else the last decision a later evaluation wrote. At the last evaluation
// it gives the decision this one wrote, which kept the finding open, or says
// that the evaluation raised it.
function Later({ row, later, raised }: { row: FindingAt; later: boolean; raised: boolean }) {
  const l = useLabels();
  if (!later) {
    if (row.decision) {
      return <Mark token={row.decision.status} />;
    }
    return raised ? <span className="text-sm text-grey-ink">{l.newHere}</span> : null;
  }
  if (!row.after) {
    return <span className="text-sm text-grey-ink">{l.noLaterDecision}</span>;
  }
  return (
    <span className="flex flex-wrap items-center gap-x-1.5 text-sm text-grey-ink">
      <Phrase
        label={l.decidedIn}
        values={{
          status: <Mark token={row.after.decision.status} />,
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
  const away = search.finding && !holds ? "hidden desk:grid" : "";
  return (
    <section aria-labelledby={id} className={`space-y-2 ${shared} ${away}`} data-group={id}>
      <div className={`desk:col-span-full ${search.finding ? "hidden desk:block" : ""}`}>
        <Heading
          id={id}
          title={title}
          aside={<span data-group-count="">{count(l, "findings", rows.length)}</span>}
        />
      </div>
      {rows.length === 0 ? (
        <p className="text-sm text-grey-ink desk:col-span-full">{none}</p>
      ) : (
        <div
          className={`${shared} ${
            search.finding
              ? "desk:overflow-clip desk:rounded-md desk:border desk:border-line"
              : "overflow-clip rounded-md border border-line"
          }`}
        >
          <div
            aria-hidden="true"
            className={`hidden border-b border-line bg-sunk px-3 py-1.5 text-xs font-semibold text-grey-ink ${shared}`}
          >
            <span>{l.finding}</span>
            <span>{l.severity}</span>
            <span>{l.title}</span>
            <span>{column}</span>
          </div>
          <ul className={shared}>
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
      className={`${shared} ${
        current
          ? "desk:border-b desk:border-line desk:last:border-b-0"
          : `border-b border-line last:border-b-0 ${search.finding ? "hidden desk:grid" : ""}`
      }`}
    >
      <Link
        to="/specs/$month/$day/review"
        params={params}
        search={{ rv: evaluation.line, ...(current ? {} : { finding: row.id }) }}
        state={{ fromList: true }}
        resetScroll={false}
        onClick={(event) => {
          // A click that opens a tab elsewhere leaves this page where it is.
          const plain =
            event.button === 0 &&
            !event.metaKey &&
            !event.ctrlKey &&
            !event.shiftKey &&
            !event.altKey;
          clicked = plain
            ? { id: row.id, top: event.currentTarget.getBoundingClientRect().top }
            : undefined;
        }}
        id={`review-finding-${row.id}`}
        aria-expanded={current}
        className={`min-h-11 flex-wrap items-center gap-x-2 gap-y-1 px-3 py-2 text-sm text-ink hover:bg-hover ${current ? "hidden desk:grid" : "flex"} ${shared}`}
        data-chosen={current ? "" : undefined}
        data-finding={row.id}
      >
        <code className="font-semibold text-blue-ink">{row.id}</code>
        <span className="flex">{row.finding && <Severity token={row.finding.severity} />}</span>
        <span
          className={`w-full min-w-0 desk:w-auto ${current ? "break-words" : rowText}`}
          data-written=""
        >
          {row.finding ? <Inline text={row.finding.title} /> : ""}
        </span>
        <span className="hidden desk:flex">{fate}</span>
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
    <div className="space-y-3 desk:col-span-full desk:space-y-0" data-finding-detail={row.id}>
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
      <div className="space-y-4 rounded-lg border border-line bg-panel px-4 py-3 desk:col-span-full desk:rounded-none desk:border-0 desk:border-t desk:bg-sunk desk:px-3">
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
          <section aria-labelledby="review-passage" className="space-y-1.5">
            <div className="flex items-center gap-2">
              <h5 id="review-passage" className="text-sm font-semibold">
                {l.finding}
              </h5>
              <span className="ml-auto">
                <LineLink params={params} record="review" line={finding.line} />
              </span>
            </div>
            <div
              className="record max-w-[72ch] text-sm/[1.65]"
              data-written=""
              data-passage=""
              dangerouslySetInnerHTML={{ __html: finding.passage.html }}
            />
          </section>
        ) : (
          <p className="text-sm text-grey-ink">
            <Phrase label={l.undescribed} values={{ id: <code>{row.id}</code> }} />
          </p>
        )}
        {row.decision && (
          <DecisionPart
            id="review-decision"
            title={l.decisionHere}
            decision={row.decision}
            params={params}
            data="here"
          />
        )}
        {row.after && (
          <DecisionPart
            id="review-decision-after"
            title={fill(l.decisionIn, { n: row.after.number })}
            decision={row.after.decision}
            params={params}
            data="after"
          />
        )}
      </div>
    </div>
  );
}

// DecisionPart is a decision written of a finding: its status, its line and
// its reason.
function DecisionPart({
  id,
  title,
  decision,
  params,
  data,
}: {
  id: string;
  title: string;
  decision: Decision;
  params: SpecParams;
  data: "here" | "after";
}) {
  return (
    <section aria-labelledby={id} className="space-y-1.5" data-decision={data}>
      <div className="flex flex-wrap items-center gap-2">
        <h5 id={id} className="text-sm font-semibold">
          {title}
        </h5>
        <Mark token={decision.status} />
        <span className="ml-auto">
          <LineLink params={params} record="review" line={decision.line} />
        </span>
      </div>
      {decision.text && (
        <p className="max-w-[72ch] text-sm/[1.65] break-words" data-written="">
          <Inline text={decision.text} />
        </p>
      )}
    </section>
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
      <Heading
        id="review-criteria"
        title={l.criteriaAtThis}
        aside={count(l, "results", evaluation.results.length)}
      />
      {evaluation.results.length === 0 ? (
        <p className="text-sm text-grey-ink">{l.noResults}</p>
      ) : (
        <>
          <ul className="flex flex-wrap gap-2" data-tallies="">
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
          <div className="overflow-clip rounded-md border border-line desk:grid desk:grid-cols-[auto_auto_minmax(0,1fr)_auto] desk:gap-x-3">
            <ul className={sharedResults} data-not-passing="">
              {results.notPassing.map((result) => (
                <ResultRow key={result.id} params={params} result={result} />
              ))}
            </ul>
            {results.passes.length > 0 && (
              <>
                <button
                  type="button"
                  onClick={() => setPasses(!passes)}
                  aria-expanded={passes}
                  id="review-passes"
                  className={`flex min-h-11 w-full items-center gap-2 px-3 text-left text-sm font-semibold text-blue-ink hover:bg-hover desk:col-span-full ${results.notPassing.length > 0 ? "border-t border-line" : ""}`}
                  data-row=""
                >
                  {passes ? l.hidePasses : fill(l.showPasses, { n: results.passes.length })}
                  <span className={`ml-auto flex ${passes ? "rotate-90" : ""}`}>
                    <Icon name="chevron-right" />
                  </span>
                </button>
                {passes && (
                  <ul className={`border-t border-line ${sharedResults}`} data-passes="">
                    {results.passes.map((result) => (
                      <ResultRow key={result.id} params={params} result={result} />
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

// The results of an evaluation share their columns on a desk, the passes
// with the others: the criterion, the status, what the review says and its
// line, so every explanation starts at one edge.
const sharedResults = "desk:col-span-full desk:grid desk:grid-cols-subgrid";

// ResultRow is the result an evaluation gave a criterion, whole.
function ResultRow({ params, result }: { params: SpecParams; result: Result }) {
  return (
    <li
      className={`flex flex-wrap items-start gap-x-3 gap-y-1 border-b border-line px-3 py-2 last:border-b-0 desk:items-baseline ${sharedResults}`}
      data-criterion-result={result.id}
    >
      <span className="flex items-center gap-2 desk:contents">
        <span className="flex">
          <CriterionChip id={result.id} />
        </span>
        <span className="flex">
          <Mark token={result.status} />
        </span>
      </span>
      <span className="min-w-0 flex-1 basis-60 text-sm break-words" data-written="">
        <Inline text={result.text} />
      </span>
      <LineLink params={params} record="review" line={result.line} bare />
    </li>
  );
}
