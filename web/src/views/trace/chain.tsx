import { Link, useRouter } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Criterion } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { linkedBy } from "../../domain/attention";
import { chainOf, type Chain } from "../../domain/chain";
import type { RecordKind } from "../../domain/facts";
import { count, fill, useLabels } from "../../i18n/labels";
import { BackRow, useScreen } from "../../navigation/screen";
import { useSpec } from "../../spec/context";
import { CriterionBody, CriterionTitle } from "../../spec/criterion";
import { LineLink } from "../../spec/line-link";
import { Status } from "../../spec/marks";
import { nestedContent, resultContent } from "../../spec/nested";
import { CheckCard, ItemEntries, JudgementCard, Words } from "./cards";
import { Declaration, Links, Part, Thread } from "./parts";
import type { Chosen } from "./selection";

// ChainView follows one criterion through the four records: what it requires,
// the items of the plan that validate it, the entries of each, and the result
// each evaluation gave it. The counts of the four stand first, and every part
// leads to the line that writes it.
export function ChainView({ chosen, criterion }: { chosen: Chosen; criterion: Criterion }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, search, visible } = chosen;
  const chain = chainOf(spec, criterion.id);
  const at = visible.findIndex((c) => c.id === criterion.id);
  const planDetails = nestedContent(spec.records.plan.html);
  const reviewDetails = resultContent(spec.records.review.html);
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
        className="inline-flex items-center gap-0.5 font-mono text-sm text-accent hover:underline"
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
      <Thread
        id={criterion.id}
        kind={l.familyAC}
        line={criterion.line}
        lineId="trace-criterion"
        steps={
          <>
            {around(at < 0 ? undefined : visible[at - 1], l.previousCriterion, "previous")}
            {around(at < 0 ? undefined : visible[at + 1], l.nextCriterion, "next")}
          </>
        }
        data-chain={criterion.id}
        sections={
          <>
            <Glance chain={chain} criterion={criterion} />
            <Part record="requirements" title={l.whatItRequires} step="criterion">
              <Requires criterion={criterion} />
            </Part>
            <Part record="plan" title={l.validatedBy} step="plan">
              {chain.checks.length === 0 ? (
                <p className="text-sm text-muted" data-no-check="">
                  {l.noCheck}
                </p>
              ) : (
                chain.checks.map(({ item }) => (
                  <CheckCard
                    key={item.id}
                    item={item}
                    criterion={criterion.id}
                    details={planDetails.get(item.line)}
                  />
                ))
              )}
            </Part>
            {chain.checks.length > 0 && (
              <Part record="execution" title={l.marksAndEntries} step="evidence">
                {chain.checks.map((check) => (
                  <ItemEntries key={check.item.id} check={check} />
                ))}
              </Part>
            )}
            <Part record="review" title={l.resultsTitle} step="reviews">
              {chain.judgements.length === 0 ? (
                <p className="text-sm text-muted" data-no-judgement="">
                  {l.noJudgement}
                </p>
              ) : (
                chain.judgements.map((judgement) => (
                  <JudgementCard
                    key={judgement.number}
                    judgement={judgement}
                    details={reviewDetails.get(judgement.result.line)}
                  />
                ))
              )}
            </Part>
          </>
        }
      >
        <p className="flex text-lg">
          <CriterionTitle criterion={criterion} />
        </p>
      </Thread>
    </div>
  );
}

// Glance says what each record holds of the criterion before its parts do.
function Glance({ chain, criterion }: { chain: Chain; criterion: Criterion }) {
  const l = useLabels();
  const { data: spec } = useSpec();
  const { checks, entries, judgements } = chain;
  const risks = linkedBy(spec, criterion.id, "Checks");
  const ids = (all: string[]) => (
    <code className="text-xs break-words text-muted" translate="no">
      {all.join(" ")}
    </code>
  );
  const evaluated = spec.records.review.evaluations.length;
  return (
    <section className="space-y-2 py-4" aria-labelledby="trace-glance">
      <h4 id="trace-glance" className="text-xs font-semibold tracking-wider text-muted uppercase">
        {l.atAGlance}
      </h4>
      <dl
        className="grid gap-px overflow-clip rounded-control border border-line bg-line text-sm @md:grid-cols-2 @3xl:grid-cols-4"
        data-steps=""
      >
        <Glimpse record="requirements">
          <span>
            {l.covers} {ids(criterion.requirements)}
          </span>
          {risks.length > 0 && (
            <span>
              {l.scopeChecks} {ids(risks)}
            </span>
          )}
        </Glimpse>
        <Glimpse record="plan">
          <span>{count(l, "items", checks.length)}</span>
          {checks.length > 0 && ids(checks.map((check) => check.item.id))}
        </Glimpse>
        <Glimpse record="execution">
          {checks.length > 0 && (
            <span>
              {fill(checks.length === 1 ? l.markedOfOne : l.markedOfOther, {
                marked: checks.filter((check) => check.item.checked).length,
                n: checks.length,
              })}
            </span>
          )}
          <span>{count(l, "entries", entries.length)}</span>
          <Words entries={entries} items={checks.map((check) => check.item)} />
        </Glimpse>
        <Glimpse record="review">
          {judgements.length === 0 && <span className="text-muted">{l.noJudgement}</span>}
          {judgements.map(({ evaluation, result, number }) => (
            <span key={number} className="flex flex-wrap items-center gap-x-2">
              <code className="text-xs" translate="no">
                {evaluation.id}
              </code>
              <Status token={result.status} ground={false} />
            </span>
          ))}
          {judgements.length > 0 && judgements.length < evaluated && (
            <span className="text-muted">
              {fill(l.judgedIn, { k: judgements.length, n: evaluated })}
            </span>
          )}
        </Glimpse>
      </dl>
    </section>
  );
}

function Glimpse({ record, children }: { record: RecordKind; children: ReactNode }) {
  return (
    <div className="bg-sunk px-3 py-2" data-glance={record}>
      <dt className="font-mono text-xs/5 text-muted" translate="no">
        {record}.md
      </dt>
      <dd className="flex flex-col gap-0.5">{children}</dd>
    </div>
  );
}

// Requires shows the steps of the criterion on request, the rules it covers
// and the risks it checks, each as the requirements write it.
function Requires({ criterion }: { criterion: Criterion }) {
  const l = useLabels();
  const { data: spec, params } = useSpec();
  const { rules, scope } = spec.records.requirements;
  const steps = criterion.scenarios.reduce((n, scenario) => n + scenario.steps.length, 0);
  const written =
    criterion.scenarios.length + criterion.constraints.length + criterion.notes.length;
  const risks = linkedBy(spec, criterion.id, "Checks").flatMap(
    (id) => scope.find((item) => item.id === id) ?? [],
  );
  return (
    <>
      {written > 0 && (
        <details className="group text-sm" data-criterion-details={criterion.id}>
          <summary className="flex min-h-target cursor-pointer list-none items-center gap-1.5 rounded-control font-medium text-accent hover:underline desk:min-h-0">
            <span className="flex group-open:rotate-90">
              <Icon name="chevron-right" />
            </span>
            {l.criterionText}
            {steps > 0 && ` · ${count(l, "steps", steps)}`}
          </summary>
          <div className="pt-3">
            <CriterionBody criterion={criterion} />
          </div>
        </details>
      )}
      {criterion.requirements.length > 0 && (
        <Links
          title={`${l.covers} · ${count(l, "rules", criterion.requirements.length)}`}
          data="covers"
        >
          {criterion.requirements.map((id) => {
            const { line, text } = rules[id]!;
            return <Declaration key={id} id={id} line={line} text={<Inline text={text} />} />;
          })}
        </Links>
      )}
      {risks.length > 0 && (
        <Links title={`${l.scopeChecks} · ${count(l, "risks", risks.length)}`} data="checks">
          {risks.map((risk) => (
            <Declaration
              key={risk.id}
              id={risk.id}
              line={risk.line}
              text={<Inline text={risk.text} />}
              search={{ risk: risk.id }}
            >
              {risk.responses
                .filter((each) => each.kind === "Check" && each.targets.includes(criterion.id))
                .map((check) => (
                  <p key={check.line} className="text-muted" data-response="Check">
                    {l.scopeCheck}:{" "}
                    <span className="text-ink" data-written="">
                      <Inline text={check.text} />
                    </span>{" "}
                    <LineLink
                      params={params}
                      record="requirements"
                      line={check.line}
                      id={`trace-response-${check.line}`}
                      bare
                    />
                  </p>
                ))}
            </Declaration>
          ))}
        </Links>
      )}
    </>
  );
}
