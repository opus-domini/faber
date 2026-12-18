import { Link, useRouter } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Criterion } from "../../api.gen";
import { Icon } from "../../components/icons";
import { CriterionBody, CriterionTitle } from "../../spec/criterion";
import { Heading, Panel } from "../../components/panel";
import { inkClass } from "../../components/states";
import { chainOf } from "../../domain/chain";
import { milestoneOf } from "../../domain/facts";
import { count, fill, useLabels } from "../../i18n/labels";
import { BackRow, useScreen } from "../../navigation/screen";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Status } from "../../spec/marks";
import { RequirementLinks } from "../../spec/requirement-links";
import { nestedContent } from "../../spec/nested";
import { CheckCard, JudgementCard } from "./cards";
import type { Chosen } from "./selection";

// ChainView shows the chain of one criterion. The keyboard reaches the
// criterion, each item with its entries, then each result, and every one leads
// to the line that writes it.
export function ChainView({ chosen, criterion }: { chosen: Chosen; criterion: Criterion }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, search, visible } = chosen;
  const chain = chainOf(spec, criterion.id);
  const at = visible.findIndex((c) => c.id === criterion.id);
  const before = visible[at - 1];
  const after = visible[at + 1];
  const evaluations = spec.records.review.evaluations.length;
  const latest = chain.judgements.find((j) => j.latest) ?? chain.judgements.at(-1);
  const planDetails = nestedContent(spec.records.plan.html);
  const reviewDetails = nestedContent(spec.records.review.html);
  useScreen("trace-back", criterion.id);
  const toList = () =>
    void router.navigate({
      to: "/specs/$month/$day/trace",
      params,
      search: search.filter ? { filter: search.filter } : {},
    });
  // The criterion before and after the chosen one in the list, or a faint
  // arrow where there is none, so neither moves.
  const around = (passage: Criterion | undefined, label: string, which: "previous" | "next") =>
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
          <div
            className="flex flex-wrap items-center gap-x-2 gap-y-1 text-left"
            data-step="criterion"
          >
            <DeclarationPill size="sm" id={criterion.id} />
            <CriterionTitle criterion={criterion} />
            <RequirementLinks criterion={criterion} />
          </div>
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
                    id={`trace-summary-${check.item.id}`}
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
                  <Status token={latest.result.status} />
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
          <CriterionBody criterion={criterion} />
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
                    details={planDetails.get(check.item.line)}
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
                    details={reviewDetails.get(judgement.result.line)}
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
