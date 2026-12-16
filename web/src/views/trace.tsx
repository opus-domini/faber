import { Link, useLocation, useRouter, useSearch } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Passage, Spec } from "../api.gen";
import { ClampToggle, useClamp } from "../components/clamp";
import { Icon } from "../components/icons";
import { Inline } from "../components/inline";
import { DetailColumn, rowText } from "../components/layout";
import { Mark } from "../components/mark";
import { Notice } from "../components/notice";
import { Heading, Panel } from "../components/panel";
import { Segments, filterBar, segment } from "../components/segments";
import { inkClass, lookOf } from "../components/states";
import { chainOf, criteriaShown, type Check, type Judgement } from "../domain/chain";
import { latestResult, stateOf } from "../domain/checklist";
import { locks, milestoneOf, shortRevision } from "../domain/facts";
import { count, fill, useLabels } from "../i18n/labels";
import { Phrase } from "../i18n/phrase";
import { useReveal } from "../navigation/place";
import { BackRow, useScreen } from "../navigation/screen";
import type { TraceSearch } from "../navigation/search";
import { useTitle } from "../navigation/title";
import { useSpec, type SpecParams } from "../spec/context";
import { LineLink } from "../spec/line-link";
import { Locked } from "../spec/locks";
import { StateChip } from "../spec/marks";
import { nestedLists, type Nested } from "../spec/nested";
import { Lists } from "../spec/record-content";
import { Timeline } from "../spec/timeline";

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
// its own. On a desk the view opens the first criterion that does not pass
// when the address names none, or the first one when all pass.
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
  const failing = new Set(criteriaShown(spec, "failing").map((c) => c.id));
  const opened = criterion ?? chosen.visible.find((c) => failing.has(c.id)) ?? chosen.visible[0];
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
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
        <div
          className={`min-w-0 ${opened ? "" : "desk:col-span-2"} ${criterion ? "hidden desk:block" : ""}`}
          data-list-column=""
        >
          <Criteria chosen={chosen} current={opened} implicit={!criterion} />
        </div>
        {opened && (
          <DetailColumn choice={opened.id} implicit={!criterion}>
            <ChainView chosen={chosen} criterion={opened} />
          </DetailColumn>
        )}
      </div>
    </main>
  );
}

// Criteria lists the criteria with the result the latest completed evaluation
// gave each, under the filter of those that do not pass. A filter that leaves
// the chosen criterion out leaves it unchosen.
function Criteria({
  chosen,
  current,
  implicit,
}: {
  chosen: Chosen;
  current: Passage | undefined;
  implicit: boolean;
}) {
  const l = useLabels();
  const { spec, params, search, visible } = chosen;
  const fromList = useLocation({ select: (location) => location.state.fromList });
  // A criterion chosen by a link of another view or by the steps of the
  // chain, or opened by the view itself, is brought into sight beside its
  // chain.
  useReveal(current && !fromList ? `trace-ac-${current.id}` : undefined, "center", implicit);
  const all = spec.records.requirements.criteria.length;
  const failing = criteriaShown(spec, "failing");
  const choice = (filter: "failing" | undefined, label: string, n: number) => {
    const on = search.filter === filter;
    const kept =
      search.ac && (filter === undefined || failing.some((c) => c.id === search.ac))
        ? { ac: search.ac }
        : {};
    return (
      <Link
        to="/specs/$month/$day/trace"
        params={params}
        search={{ ...kept, ...(filter ? { filter } : {}) }}
        resetScroll={false}
        id={`trace-filter-${filter ?? "all"}`}
        activeOptions={{ exact: true }}
        aria-current={on ? "true" : undefined}
        className={segment}
        data-chosen={on ? "" : undefined}
        data-filter={filter ?? "all"}
      >
        {label}
        <b data-filter-count="">{n}</b>
      </Link>
    );
  };
  return (
    <Panel title={l.criteria} id="trace-criteria" aside={all}>
      <div className={filterBar}>
        <Segments label={l.filterItems}>
          {choice(undefined, l.filterAll, all)}
          {choice("failing", l.filterFailing, failing.length)}
        </Segments>
      </div>
      {visible.length === 0 ? (
        <p className="px-4 py-3 text-sm text-muted" data-none="">
          {l.everyCriterionPasses}
        </p>
      ) : (
        <ul className="space-y-0.5 p-1.5" data-criteria="">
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
                  className="flex min-h-target items-start gap-2.5 rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover"
                  data-chosen={criterion === current ? (implicit ? "first" : "") : undefined}
                  data-criterion={criterion.id}
                >
                  <span
                    className={`flex shrink-0 pt-0.5 ${inkClass[look.tone]}`}
                    data-result={result?.status ?? ""}
                  >
                    <Icon name={look.icon} />
                    <span className="sr-only" translate="no">
                      {result?.status}
                    </span>
                  </span>
                  <code className="shrink-0 pt-0.5 text-xs font-semibold">{criterion.id}</code>
                  <span className={`min-w-0 flex-1 ${rowText}`} data-written="">
                    <Inline text={criterion.text} />
                  </span>
                  <span className="self-center text-muted desk:hidden">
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
  const planLists = nestedLists(spec.records.plan.html);
  const reviewLists = nestedLists(spec.records.review.html);
  useScreen("trace-back", criterion.id);
  const toList = () =>
    void router.navigate({
      to: "/specs/$month/$day/trace",
      params,
      search: search.filter ? { filter: search.filter } : {},
    });
  // The criterion before and after the chosen one in the list, or a faint
  // arrow where there is none, so neither moves.
  const around = (passage: Passage | undefined, label: string, which: "previous" | "next") =>
    passage ? (
      <Link
        to="/specs/$month/$day/trace"
        params={params}
        search={{ ac: passage.id, ...(search.filter ? { filter: search.filter } : {}) }}
        resetScroll={false}
        id={`trace-${which}`}
        aria-label={fill(label, { id: passage.id })}
        className="inline-flex min-h-target items-center gap-0.5 font-mono text-sm text-accent hover:underline desk:min-h-0"
      >
        {which === "previous" && <Icon name="chevron-left" />}
        <span translate="no">{passage.id}</span>
        {which === "next" && <Icon name="chevron-right" />}
      </Link>
    ) : (
      visible.length > 1 && (
        <span aria-disabled="true" className="inline-flex text-muted opacity-50">
          <Icon name={which === "previous" ? "chevron-left" : "chevron-right"} />
        </span>
      )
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
        <div className="@container space-y-4 px-4 py-3" data-chain={criterion.id}>
          <p
            className="max-w-measure leading-relaxed break-words"
            data-step="criterion"
            data-written=""
          >
            <Inline text={criterion.text} />
          </p>
          <ol
            className="grid grid-cols-2 gap-px overflow-clip rounded-panel border border-line bg-line @2xl:grid-cols-[auto_minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)]"
            data-steps=""
          >
            <Step title={l.stepCriterion}>
              <b translate="no">{criterion.id}</b>
              <LineLink
                params={params}
                record="requirements"
                line={criterion.line}
                id="trace-criterion"
              />
            </Step>
            <Step title={l.stepPlan}>
              <b className="text-sm">{count(l, "items", chain.checks.length)}</b>
              <span className="flex flex-wrap gap-x-2 text-xs" translate="no">
                {chain.checks.map((check) => (
                  <Link
                    key={check.item.id}
                    to="/specs/$month/$day/plan"
                    params={params}
                    search={{ m: milestoneOf(check.item.id), item: check.item.id }}
                    className="inline-flex min-h-target items-center font-mono text-accent hover:underline desk:min-h-0"
                  >
                    {check.item.id}
                  </Link>
                ))}
              </span>
            </Step>
            <Step title={l.stepEvidence}>
              <b className={`text-sm ${chain.reopenings > 0 ? inkClass.amber : ""}`}>
                {count(l, "entries", chain.entries)}
              </b>
              {chain.reopenings > 0 && (
                <span className="text-xs text-muted">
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
                <span className="text-sm text-muted">{l.noJudgement}</span>
              )}
              {latest && (
                <span className="text-xs text-muted">
                  {fill(l.judgedIn, { k: chain.judgements.length, n: evaluations })}
                </span>
              )}
            </Step>
          </ol>
          <div className="grid grid-cols-1 items-start gap-4 @3xl:grid-cols-2">
            <section aria-labelledby="trace-plan" className="min-w-0 space-y-3" data-step="plan">
              <Heading id="trace-plan" title={l.checkedWithEvidence} />
              {chain.checks.length === 0 ? (
                <p className="text-sm text-muted" data-no-check="">
                  {l.noCheck}
                </p>
              ) : (
                chain.checks.map((check) => (
                  <CheckCard
                    key={check.item.id}
                    spec={spec}
                    params={params}
                    check={check}
                    lists={planLists.get(check.item.line)}
                  />
                ))
              )}
            </section>
            <section
              aria-labelledby="trace-reviews"
              className="min-w-0 space-y-3"
              data-step="reviews"
            >
              <Heading id="trace-reviews" title={l.stepReview} />
              {chain.judgements.length === 0 ? (
                <p className="text-sm text-muted" data-no-judgement="">
                  {l.noJudgement}
                </p>
              ) : (
                chain.judgements.map((judgement) => (
                  <JudgementCard
                    key={judgement.number}
                    params={params}
                    judgement={judgement}
                    lists={reviewLists.get(judgement.result.line)}
                    whole={judgement === latest}
                  />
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
    <li className="flex min-w-0 flex-col items-start gap-0.5 bg-sunk px-3 py-2">
      <span className="text-xs text-muted">{title}</span>
      {children}
    </li>
  );
}

// CheckCard is an item of the plan that declares the criterion: its mark, its
// milestone, its text with the lists under it, and its evidence entries in
// record order.
function CheckCard({
  spec,
  params,
  check,
  lists,
}: {
  spec: Spec;
  params: SpecParams;
  check: Check;
  lists: Nested | undefined;
}) {
  const l = useLabels();
  const { item, entries } = check;
  const plan = spec.records.plan;
  const milestone = milestoneOf(item.id);
  const title = plan.milestones.find((m) => m.id === milestone)?.text ?? "";
  const state = stateOf(item, plan.items, spec.summary.reopenings);
  return (
    <article className="rounded-control border border-line" data-check={item.id}>
      <div className="space-y-1.5 px-3 py-2.5">
        <div className="flex items-center gap-2">
          <span className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
            <Link
              to="/specs/$month/$day/plan"
              params={params}
              search={{ m: milestone, item: item.id }}
              id={`trace-check-${item.id}`}
              className="inline-flex min-h-target items-center font-mono text-sm font-semibold text-accent hover:underline desk:min-h-0"
              translate="no"
            >
              {item.id}
            </Link>
            <StateChip state={state} />
          </span>
          <LineLink params={params} record="plan" line={item.line} />
        </div>
        <p className="text-xs break-words text-muted">
          <code>{milestone}</code> ·{" "}
          <span data-written="">
            <Inline text={title} />
          </span>
        </p>
        <p className="text-sm break-words" data-written="">
          <Inline text={item.text} />
        </p>
        <Lists lists={lists} className="mt-1" />
      </div>
      <div className="border-t border-line px-3 py-2.5">
        {entries.length === 0 ? (
          <p className="text-sm text-muted" data-no-entry="">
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
// verdict and the revision of that evaluation and its explanation with the
// lists under it. The latest judgement is whole; an earlier one shows its first
// three lines and the rest on request.
function JudgementCard({
  params,
  judgement,
  lists,
  whole,
}: {
  params: SpecParams;
  judgement: Judgement;
  lists: Nested | undefined;
  whole: boolean;
}) {
  const l = useLabels();
  const clamp = useClamp<HTMLDivElement>(whole);
  const { evaluation, number, result } = judgement;
  return (
    <article
      className="space-y-1.5 rounded-control border border-line px-3 py-2.5"
      data-judgement={number}
      data-result={result.status}
    >
      <div className="flex items-center gap-2">
        <span className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
          <Mark token={result.status} />
          {judgement.latest && (
            <span className="text-sm font-semibold text-accent" data-latest="">
              {l.latest}
            </span>
          )}
        </span>
        <LineLink
          params={params}
          record="review"
          line={result.line}
          id={`trace-result-${number}`}
        />
      </div>
      <p className="flex flex-wrap items-center gap-x-2 text-sm text-muted">
        <span className="flex min-w-0 items-center gap-x-2">
          <span className="whitespace-nowrap">{fill(l.evaluation, { n: number })}</span>
          <code className="min-w-0 truncate" title={evaluation.revision}>
            {shortRevision(evaluation.revision)}
          </code>
        </span>
        <span data-verdict={evaluation.verdict}>
          <Mark token={evaluation.verdict} ground={false} />
        </span>
      </p>
      {(result.text || lists) && (
        <div className={clamp.className} ref={clamp.ref}>
          {result.text && (
            <p className="text-sm break-words" data-written="">
              <Inline text={result.text} />
            </p>
          )}
          <Lists lists={lists} className="mt-1" />
        </div>
      )}
      {clamp.offered && <ClampToggle clamp={clamp} less={l.showLess} more={l.showWholeJudgement} />}
    </article>
  );
}
