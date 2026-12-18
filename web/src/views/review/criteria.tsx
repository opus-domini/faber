import { subgridRow } from "../../components/layout";
import { useState } from "react";
import type { Result } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Heading } from "../../components/panel";
import { resultsOf } from "../../domain/verdicts";
import { count, useLabels } from "../../i18n/labels";
import { useSpec, type SpecParams } from "../../spec/context";
import { CriterionDetails } from "../../spec/criterion";
import { returningToCriterion } from "../../spec/requirement-links";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Status } from "../../spec/marks";
import { useNavigation } from "../../navigation/place";
import { Proof } from "../../spec/proof";
import type { Chosen } from "./selection";

// Criteria shows the results of the evaluation: a count of each status, the
// results that do not pass with their explanation, and the passes behind
// their count.
export function Criteria({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { params, finding, evaluation } = chosen;
  const results = resultsOf(evaluation.results);
  const navigation = useNavigation();
  const [passes, setPasses] = useState(() =>
    results.passes.some(
      (result) =>
        navigation.returnFocus.startsWith(`proof-result-${result.line}-`) ||
        returningToCriterion(navigation.returnFocus, result.id),
    ),
  );
  return (
    <section
      aria-labelledby="review-criteria"
      className={`space-y-2 ${finding ? "hidden desk:block" : ""}`}
      data-results=""
    >
      <Heading
        id="review-criteria"
        title={l.criteriaAtThis}
        aside={count(l, "results", evaluation.results.length)}
      />
      {evaluation.results.length === 0 ? (
        <p className="text-sm text-muted">{l.noResults}</p>
      ) : (
        <>
          <ul className="flex flex-wrap gap-2" data-tallies="">
            {results.tallies.map((tally) => (
              <li key={tally.status} data-tally={tally.status}>
                <Status token={tally.status} count={tally.count} />
              </li>
            ))}
          </ul>
          <div className="overflow-clip rounded-control border border-line desk:grid desk:grid-cols-[auto_auto_minmax(0,1fr)_auto] desk:gap-x-3">
            <ul className={subgridRow} data-not-passing="">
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
                  className={`flex min-h-target w-full items-center gap-2 px-3 text-left text-sm font-semibold text-accent hover:bg-hover desk:col-span-full ${results.notPassing.length > 0 ? "border-t border-line" : ""}`}
                  data-row=""
                >
                  {passes ? l.hidePasses : count(l, "showPasses", results.passes.length)}
                  <span className={`ml-auto flex ${passes ? "rotate-90" : ""}`}>
                    <Icon name="chevron-right" />
                  </span>
                </button>
                {passes && (
                  <ul className={`border-t border-line ${subgridRow}`} data-passes="">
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

// ResultRow is the result an evaluation gave a criterion, whole.
function ResultRow({ params, result }: { params: SpecParams; result: Result }) {
  const { data } = useSpec();
  const criterion = data.records.requirements.criteria.find((c) => c.id === result.id);
  // Center both pills and the line link on the first line, even when the details expand.
  return (
    <li
      className={`flex flex-wrap items-start gap-x-3 gap-y-1 border-b border-line px-3 py-2 last:border-b-0 desk:*:min-h-7 ${subgridRow}`}
      data-criterion-result={result.id}
    >
      <span className="flex items-center justify-items-start max-desk:gap-2 desk:col-span-2 desk:grid desk:grid-cols-subgrid">
        <DeclarationPill size="sm" id={result.id} />
        <Status token={result.status} />
      </span>
      <div className="min-w-0 flex-1 basis-60 text-sm break-words">
        {criterion && <CriterionDetails criterion={criterion} />}
        <div className="desk:first:py-1" data-written="" data-review-proof="">
          <Proof
            origin={`result-${result.line}`}
            text={result.text}
            sources={result.sources}
            params={params}
          />
        </div>
      </div>
      <LineLink
        id={`proof-result-${result.line}-source`}
        params={params}
        record="review"
        line={result.line}
        bare
      />
    </li>
  );
}
