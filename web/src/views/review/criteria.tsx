import { useState } from "react";
import type { Result } from "../../api.gen";
import type { SpecParams } from "../../frame";
import { Icon } from "../../components/icons";
import { count, fill, useLabels } from "../../i18n/labels";
import { CriterionChip } from "../../spec/marks";
import { Heading, Inline, LineLink, Mark } from "../../parts";
import { lookOf, toneClass } from "../../components/states";
import { resultsOf } from "../../domain/verdicts";
import type { Chosen } from "./selection";

// Criteria shows the results of the evaluation: a count of each status, the
// results that do not pass with their explanation, and the passes behind
// their count.
export function Criteria({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const [passes, setPasses] = useState(false);
  const { params, finding, evaluation } = chosen;
  const results = resultsOf(evaluation.results);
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
              <li
                key={tally.status}
                className={`flex items-center gap-2 rounded-control px-3 py-2 ${toneClass[lookOf(tally.status).tone]}`}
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
          <div className="overflow-clip rounded-control border border-line desk:grid desk:grid-cols-[auto_auto_minmax(0,1fr)_auto] desk:gap-x-3">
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
                  className={`flex min-h-target w-full items-center gap-2 px-3 text-left text-sm font-semibold text-accent hover:bg-hover desk:col-span-full ${results.notPassing.length > 0 ? "border-t border-line" : ""}`}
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
