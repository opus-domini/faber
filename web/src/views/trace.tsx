import { Link, useRouter, useSearch } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Passage, Spec } from "../api.gen";
import { chainOf, criteriaShown, type Check, type Judgement } from "../chain";
import { latestResult, stateOf } from "../checklist";
import { locks, milestoneOf, shortRevision } from "../facts";
import { Locked, useSpec, type SpecParams } from "../frame";
import { Icon } from "../icons";
import { count, fill, useLabels } from "../labels";
import { CriterionChip, StateChip } from "../marks";
import { Inline, Mark, Notice, Panel, Phrase, useTitle } from "../parts";
import { BackRow, useScreen } from "../screen";
import type { TraceSearch } from "../search";
import { inkClass, lookOf } from "../states";
import { Timeline } from "../timeline";

interface Chosen {
  spec: Spec;
  params: SpecParams;
  search: TraceSearch;
  visible: Passage[];
}

// Trace shows the criteria and the chain of the chosen one in four steps: the
// criterion, the items of the plan that declare it, their evidence entries,
// and the result each evaluation gave it. The results stand apart from the
// entries: no line joins them. At 760 px and under the chain is a screen of
// its own.
export function Trace() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/trace" });
  useTitle(l.trace, spec.title);
  if (locks(spec).trace) {
    return <Locked title={l.trace} />;
  }
  const criteria = spec.records.requirements.criteria;
  const criterion = search.ac ? criteria.find((c) => c.id === search.ac) : undefined;
  const chosen: Chosen = { spec, params, search, visible: criteriaShown(spec, search.filter) };
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.trace}
      </h2>
      {search.ac && !criterion && (
        <Notice data="missing">
          <Phrase label={l.noCriterion} values={{ id: <code>{search.ac}</code> }} />
        </Notice>
      )}
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-[minmax(17rem,22rem)_minmax(0,1fr)] trio:grid-cols-[minmax(20rem,28rem)_minmax(0,1fr)]">
        <div
          className={`min-w-0 desk:sticky desk:top-4 desk:max-h-[calc(100dvh-2rem)] desk:overflow-y-auto ${criterion ? "hidden desk:block" : ""}`}
          data-list-column=""
        >
          <Criteria chosen={chosen} current={criterion} />
        </div>
        <div className={`min-w-0 ${criterion ? "" : "hidden desk:block"}`} data-detail-column="">
          {criterion ? (
            <ChainView chosen={chosen} criterion={criterion} />
          ) : (
            <Panel title={l.trace} id="trace-chain">
              <p className="px-4 py-3 text-grey-ink">{l.chooseCriterion}</p>
            </Panel>
          )}
        </div>
      </div>
    </main>
  );
}

// Criteria lists the criteria with the result the latest completed evaluation
// gave each, under the filter of those that do not pass.
function Criteria({ chosen, current }: { chosen: Chosen; current: Passage | undefined }) {
  const l = useLabels();
  const { spec, params, search, visible } = chosen;
  const all = spec.records.requirements.criteria.length;
  const failing = criteriaShown(spec, "failing").length;
  const choice = (filter: "failing" | undefined, label: string, n: number) => {
    const on = search.filter === filter;
    return (
      <Link
        to="/specs/$month/$day/trace"
        params={params}
        search={{ ...(search.ac ? { ac: search.ac } : {}), ...(filter ? { filter } : {}) }}
        resetScroll={false}
        id={`trace-filter-${filter ?? "all"}`}
        aria-current={on ? "true" : undefined}
        className="flex min-h-11 items-center gap-1.5 rounded px-3 text-sm font-medium text-ink hover:bg-panel desk:min-h-9"
        data-chosen={on ? "" : undefined}
        data-filter={filter ?? "all"}
      >
        {label}
        <b data-filter-count="">{n}</b>
      </Link>
    );
  };
  return (
    <Panel
      title={l.criteria}
      id="trace-criteria"
      head="flex flex-wrap"
      aside={
        <span role="group" aria-label={l.filterItems} className="flex rounded-md bg-sunk p-0.5">
          {choice(undefined, l.filterAll, all)}
          {choice("failing", l.filterFailing, failing)}
        </span>
      }
    >
      {visible.length === 0 ? (
        <p className="px-4 py-3 text-sm text-grey-ink" data-none="">
          {l.everyCriterionPasses}
        </p>
      ) : (
        <ul className="p-1.5" data-criteria="">
          {visible.map((criterion) => {
            const result = latestResult(spec, criterion.id);
            const look = lookOf(result?.status ?? "");
            return (
              <li key={criterion.id}>
                <Link
                  to="/specs/$month/$day/trace"
                  params={params}
                  search={{ ac: criterion.id, ...(search.filter ? { filter: search.filter } : {}) }}
                  state={{ fromList: true }}
                  resetScroll={false}
                  id={`trace-ac-${criterion.id}`}
                  className="flex min-h-11 items-center gap-2.5 rounded-md px-2.5 py-1.5 text-sm text-ink hover:bg-sunk"
                  data-chosen={criterion === current ? "" : undefined}
                  data-criterion={criterion.id}
                >
                  <span
                    className={`flex shrink-0 ${inkClass[look.tone]}`}
                    data-result={result?.status ?? ""}
                  >
                    <Icon name={look.icon} />
                    <span className="sr-only" translate="no">
                      {result?.status}
                    </span>
                  </span>
                  <code className="shrink-0 text-xs font-semibold">{criterion.id}</code>
                  <span className="min-w-0 flex-1 truncate" data-written="">
                    <Inline text={criterion.text} />
                  </span>
                  <span className="text-grey-ink desk:hidden">
                    <Icon name="chevron-right" />
                  </span>
                </Link>
              </li>
            );
          })}
        </ul>
      )}
    </Panel>
  );
}

// ChainView shows the chain of one criterion. The keyboard reaches the
// criterion, each item with its entries, then each result, and every one leads
// to the line that writes it.
function ChainView({ chosen, criterion }: { chosen: Chosen; criterion: Passage }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, search, visible } = chosen;
  const chain = chainOf(spec, criterion.id);
  const at = visible.findIndex((c) => c.id === criterion.id);
  const before = visible[at - 1];
  const after = visible[at + 1];
  const evaluations = spec.records.review.evaluations.length;
  const latest = chain.judgements.find((j) => j.latest) ?? chain.judgements.at(-1);
  useScreen("trace-back", criterion.id);
  const toList = () =>
    void router.navigate({
      to: "/specs/$month/$day/trace",
      params,
      search: search.filter ? { filter: search.filter } : {},
    });
  const around = (passage: Passage | undefined, label: string, which: "previous" | "next") =>
    passage && (
      <Link
        to="/specs/$month/$day/trace"
        params={params}
        search={{ ac: passage.id, ...(search.filter ? { filter: search.filter } : {}) }}
        resetScroll={false}
        id={`trace-${which}`}
        aria-label={fill(label, { id: passage.id })}
        className="inline-flex min-h-11 items-center gap-0.5 font-mono text-sm text-blue-ink hover:underline desk:min-h-0"
      >
        {which === "previous" && <Icon name="chevron-left" />}
        <span translate="no">{passage.id}</span>
        {which === "next" && <Icon name="chevron-right" />}
      </Link>
    );
  return (
    <div className="space-y-3">
      <BackRow
        id="trace-back"
        label={l.backToCriteria}
        toList={toList}
        place={
          at >= 0
            ? { index: at + 1, text: fill(l.criterionPlace, { n: at + 1, total: visible.length }) }
            : undefined
        }
      >
        {l.criteria}
      </BackRow>
      <Panel
        title={fill(l.chainOf, { id: criterion.id })}
        id="trace-chain"
        aside={
          <span className="hidden items-center gap-3 desk:flex">
            {around(before, l.previousCriterion, "previous")}
            {around(after, l.nextCriterion, "next")}
          </span>
        }
      >
        <div className="space-y-4 px-4 py-3" data-chain={criterion.id}>
          <div className="space-y-2" data-step="criterion">
            <div className="flex flex-wrap items-center gap-2">
              <CriterionChip id={criterion.id} />
              <span className="hidden text-sm text-grey-ink desk:inline">
                {l.acceptanceCriterion}
              </span>
              <Link
                to="/specs/$month/$day/read/$record"
                params={{ ...params, record: "requirements" }}
                search={{ line: criterion.line }}
                id="trace-criterion"
                className="ml-auto inline-flex min-h-11 items-center font-mono text-sm text-blue-ink desk:min-h-0"
                translate="no"
              >
                requirements.md L{criterion.line}
              </Link>
            </div>
            <p className="leading-relaxed desk:text-lg" data-written="">
              <Inline text={criterion.text} />
            </p>
          </div>
          <ol
            className="grid grid-cols-1 gap-px overflow-hidden rounded-lg border border-line bg-line desk:grid-cols-4"
            data-steps=""
          >
            <Step title={l.stepCriterion}>
              <b translate="no">{criterion.id}</b>
              <span className="text-xs text-grey-ink" translate="no">
                requirements.md
              </span>
            </Step>
            <Step title={l.stepPlan}>
              <b>{count(l, "items", chain.checks.length)}</b>
              <span className="truncate text-xs text-grey-ink" translate="no">
                {chain.checks.map((check) => check.item.id).join(" · ")}
              </span>
            </Step>
            <Step title={l.stepEvidence}>
              <b className={chain.reopenings > 0 ? inkClass.amber : ""}>
                {count(l, "entries", chain.entries)}
              </b>
              {chain.reopenings > 0 && (
                <span className="text-xs text-grey-ink">
                  {count(l, "reopenings", chain.reopenings)}
                </span>
              )}
            </Step>
            <Step title={l.stepReview}>
              {latest ? (
                <span>
                  <Mark token={latest.result.status} />
                </span>
              ) : (
                <span className="text-sm text-grey-ink">{l.noJudgement}</span>
              )}
              {latest && (
                <span className="text-xs text-grey-ink">
                  {fill(l.judgedIn, { k: chain.judgements.length, n: evaluations })}
                </span>
              )}
            </Step>
          </ol>
          <div className="grid grid-cols-1 items-start gap-4 trio:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
            <section aria-labelledby="trace-plan" className="space-y-3" data-step="plan">
              <h4
                id="trace-plan"
                className="text-xs font-semibold tracking-wider text-grey-ink uppercase"
              >
                {l.checkedWithEvidence}
              </h4>
              {chain.checks.length === 0 ? (
                <p className="text-sm text-grey-ink" data-no-check="">
                  {l.noCheck}
                </p>
              ) : (
                chain.checks.map((check) => (
                  <CheckCard key={check.item.id} spec={spec} params={params} check={check} />
                ))
              )}
            </section>
            <section aria-labelledby="trace-reviews" className="space-y-3" data-step="reviews">
              <h4
                id="trace-reviews"
                className="text-xs font-semibold tracking-wider text-grey-ink uppercase"
              >
                {l.stepReview}
              </h4>
              {chain.judgements.length === 0 ? (
                <p className="text-sm text-grey-ink" data-no-judgement="">
                  {l.noJudgement}
                </p>
              ) : (
                chain.judgements.map((judgement) => (
                  <JudgementCard key={judgement.number} params={params} judgement={judgement} />
                ))
              )}
            </section>
          </div>
        </div>
      </Panel>
    </div>
  );
}

function Step({ title, children }: { title: string; children: ReactNode }) {
  return (
    <li className="flex min-w-0 flex-col gap-0.5 bg-sunk px-3 py-2">
      <span className="text-xs text-grey-ink">{title}</span>
      {children}
    </li>
  );
}

// CheckCard is an item of the plan that declares the criterion: its mark, its
// milestone, its text and its evidence entries in record order.
function CheckCard({ spec, params, check }: { spec: Spec; params: SpecParams; check: Check }) {
  const l = useLabels();
  const { item, entries } = check;
  const plan = spec.records.plan;
  const milestone = milestoneOf(item.id);
  const title = plan.milestones.find((m) => m.id === milestone)?.text ?? "";
  const state = stateOf(item, plan.items, spec.summary.reopenings);
  return (
    <article className="rounded-md border border-line" data-check={item.id}>
      <div className="space-y-1.5 px-3 py-2.5">
        <div className="flex flex-wrap items-center gap-2">
          <Link
            to="/specs/$month/$day/plan"
            params={params}
            search={{ m: milestone, item: item.id }}
            id={`trace-check-${item.id}`}
            className="inline-flex min-h-11 items-center font-mono text-sm font-semibold text-blue-ink hover:underline desk:min-h-0"
            translate="no"
          >
            {item.id}
          </Link>
          <StateChip state={state} />
          <Link
            to="/specs/$month/$day/read/$record"
            params={{ ...params, record: "plan" }}
            search={{ line: item.line }}
            className="ml-auto inline-flex min-h-11 items-center font-mono text-xs text-blue-ink desk:min-h-0"
            translate="no"
          >
            plan.md L{item.line}
          </Link>
        </div>
        <p className="truncate text-xs text-grey-ink">
          <code>{milestone}</code> ·{" "}
          <span data-written="">
            <Inline text={title} />
          </span>
        </p>
        <p className="text-sm" data-written="">
          <Inline text={item.text} />
        </p>
      </div>
      <div className="border-t border-line px-3 py-2.5">
        {entries.length === 0 ? (
          <p className="text-sm text-grey-ink" data-no-entry="">
            {l.noEntryForItem}
          </p>
        ) : (
          <Timeline entries={entries} item={item.id} params={params} />
        )}
      </div>
    </article>
  );
}

// JudgementCard is the result one evaluation gave the criterion, with the
// verdict and the revision of that evaluation and its explanation.
function JudgementCard({ params, judgement }: { params: SpecParams; judgement: Judgement }) {
  const l = useLabels();
  const { evaluation, number, result } = judgement;
  return (
    <article
      className="space-y-1.5 rounded-md border border-line px-3 py-2.5"
      data-judgement={number}
      data-result={result.status}
    >
      <div className="flex flex-wrap items-center gap-2">
        <Mark token={result.status} />
        {judgement.latest && (
          <span className="text-sm font-semibold text-blue-ink" data-latest="">
            {l.latest}
          </span>
        )}
        <Link
          to="/specs/$month/$day/read/$record"
          params={{ ...params, record: "review" }}
          search={{ line: result.line }}
          id={`trace-result-${number}`}
          className="ml-auto inline-flex min-h-11 items-center font-mono text-xs text-blue-ink desk:min-h-0"
          translate="no"
        >
          review.md L{result.line}
        </Link>
      </div>
      <p className="flex flex-wrap items-center gap-x-2 text-sm text-grey-ink">
        {fill(l.evaluation, { n: number })}
        <code title={evaluation.revision}>{shortRevision(evaluation.revision)}</code>
        <span data-verdict={evaluation.verdict}>
          <Mark token={evaluation.verdict} ground={false} />
        </span>
      </p>
      {result.text && (
        <p className="text-sm" data-written="">
          <Inline text={result.text} />
        </p>
      )}
    </article>
  );
}
