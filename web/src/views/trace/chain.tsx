import { useRouter } from "@tanstack/react-router";
import type { Criterion } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { linkedBy } from "../../domain/attention";
import { chainOf, runsAcross } from "../../domain/chain";
import { count, fill, useLabels } from "../../i18n/labels";
import { BackRow, useScreen } from "../../navigation/screen";
import { useSpec } from "../../spec/context";
import { CriterionBody, CriterionTitle } from "../../spec/criterion";
import { LineLink } from "../../spec/line-link";
import { ResultWord } from "../../spec/marks";
import { nestedContent } from "../../spec/nested";
import { Judgement, Validation } from "./cards";
import { Part } from "../../spec/part";
import { Declaration, Relation, Relations, Thread } from "./parts";
import type { Chosen } from "./selection";

// Up to this many validations show whole, and a longer list opens each one on
// request.
const few = 3;

// ChainView follows one criterion through the records: what it requires, the
// items of the plan that validate it with the entries of each, and the result
// each evaluation gave it. Where it stands comes first, under its title, and
// every part leads to the line that writes it.
export function ChainView({ chosen, criterion }: { chosen: Chosen; criterion: Criterion }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, search, visible } = chosen;
  const { checks, entries, judgements } = chainOf(spec, criterion.id);
  const at = visible.findIndex((c) => c.id === criterion.id);
  const planDetails = nestedContent(spec.records.plan.html);
  const marked = checks.filter(({ item }) => item.checked).length;
  const evaluated = spec.records.review.evaluations.length;
  const filter = search.filter ? { filter: search.filter } : {};
  useScreen("trace-back", criterion.id);
  return (
    <div className="space-y-3">
      <BackRow
        id="trace-back"
        label={l.backToCriteria}
        toList={() =>
          void router.navigate({ to: "/specs/$month/$day/trace", params, search: filter })
        }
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
        ids={visible.map(({ id }) => id)}
        searchOf={(id) => ({ ac: id, ...filter })}
        data-chain={criterion.id}
        parts={
          <>
            <Part
              icon="file-text"
              title={l.whatItRequires}
              records={["requirements"]}
              step="criterion"
            >
              <Requires criterion={criterion} />
            </Part>
            <Part
              icon="list-checks"
              title={l.validatedBy}
              aside={
                checks.length > 1 && (
                  <>
                    {fill(count(l, "markedOf", checks.length), { marked })} ·{" "}
                    {count(l, "entries", entries.length)}
                  </>
                )
              }
              records={["plan", "execution"]}
              step="checks"
            >
              {checks.length === 0 ? (
                <p className="text-sm text-muted" data-no-check="">
                  {l.noCheck}
                </p>
              ) : (
                <ul className="divide-y divide-line">
                  {checks.map((check) => (
                    <Validation
                      key={check.item.id}
                      check={check}
                      criterion={criterion.id}
                      details={planDetails.get(check.item.line)}
                      whole={checks.length <= few}
                    />
                  ))}
                </ul>
              )}
            </Part>
            <Part
              icon="clipboard-check"
              title={l.resultsTitle}
              aside={
                judgements.length > 0 &&
                (judgements.length < evaluated
                  ? fill(l.judgedIn, { k: judgements.length, n: evaluated })
                  : count(l, "evaluations", evaluated))
              }
              records={["review"]}
              step="reviews"
            >
              {judgements.length === 0 ? (
                <p className="text-sm text-muted" data-no-judgement="">
                  {l.noJudgement}
                </p>
              ) : (
                <ol className="divide-y divide-line">
                  {judgements.toReversed().map((judgement, i) => (
                    <Judgement key={judgement.number} judgement={judgement} opens={i === 0} />
                  ))}
                </ol>
              )}
            </Part>
          </>
        }
      >
        <p className="flex text-lg/snug">
          <CriterionTitle criterion={criterion} />
        </p>
        <Standing criterion={criterion.id} />
      </Thread>
    </div>
  );
}

// Standing is the result of the criterion and the ones it changed from, each
// with the evaluations that gave it.
function Standing({ criterion }: { criterion: string }) {
  const l = useLabels();
  const { data: spec } = useSpec();
  const runs = runsAcross(spec, criterion);
  if (runs.length === 0) return null;
  return (
    <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm" data-standing-result="">
      {runs.map(({ word, from, to }, i) => (
        <span key={from} className="inline-flex items-center gap-2">
          {i > 0 && (
            <span className="flex text-muted [&>svg]:size-3.5">
              <Icon name="chevron-right" />
            </span>
          )}
          <span className="inline-flex items-baseline gap-2">
            <ResultWord word={word} />
            <code className="text-xs text-muted">
              {from === to ? from : fill(l.idRange, { first: from, last: to })}
            </code>
          </span>
        </span>
      ))}
    </p>
  );
}

// Requires shows the text of the criterion, the rules it covers and the risks
// it checks, each as the requirements write it. Scenarios open on request, and
// a criterion without one shows whole.
function Requires({ criterion }: { criterion: Criterion }) {
  const l = useLabels();
  const { data: spec, params } = useSpec();
  const { rules, scope } = spec.records.requirements;
  const steps = criterion.scenarios.reduce((n, scenario) => n + scenario.steps.length, 0);
  const risks = linkedBy(spec, criterion.id, "Checks").flatMap(
    (id) => scope.find((item) => item.id === id) ?? [],
  );
  return (
    <>
      {criterion.scenarios.length > 0 ? (
        <details className="group text-sm" data-criterion-details={criterion.id}>
          <summary className="flex min-h-target cursor-pointer list-none items-center gap-1.5 rounded-control font-medium text-accent hover:underline desk:min-h-0">
            <span className="flex group-open:rotate-90">
              <Icon name="chevron-right" />
            </span>
            {l.criterionText} · {count(l, "steps", steps)}
          </summary>
          <div className="pt-3">
            <CriterionBody criterion={criterion} />
          </div>
        </details>
      ) : (
        criterion.constraints.length + criterion.notes.length > 0 && (
          <div className="max-w-measure text-sm">
            <CriterionBody criterion={criterion} />
          </div>
        )
      )}
      {criterion.requirements.length + risks.length > 0 && (
        <Relations>
          {criterion.requirements.length > 0 && (
            <Relation label={l.covers} data="covers">
              <ul className="space-y-3">
                {criterion.requirements.map((id) => (
                  <Declaration key={id} id={id} {...rules[id]!} />
                ))}
              </ul>
            </Relation>
          )}
          {risks.length > 0 && (
            <Relation label={l.scopeChecks} data="checks">
              <ul className="space-y-3">
                {risks.map((risk) => (
                  <Declaration
                    key={risk.id}
                    id={risk.id}
                    line={risk.line}
                    text={risk.text}
                    search={{ risk: risk.id }}
                  >
                    {risk.responses
                      .filter(
                        (each) => each.kind === "Check" && each.targets.includes(criterion.id),
                      )
                      .map((check) => (
                        <p
                          key={check.line}
                          className="flex items-baseline justify-between gap-x-3"
                          data-response="Check"
                        >
                          <span className="min-w-0 break-words text-muted">
                            {l.scopeCheck}:{" "}
                            <span className="text-ink" data-written="">
                              <Inline text={check.text} />
                            </span>
                          </span>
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
              </ul>
            </Relation>
          )}
        </Relations>
      )}
    </>
  );
}
