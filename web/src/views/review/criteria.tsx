import { Link } from "@tanstack/react-router";
import { useState } from "react";
import type { Result } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Heading } from "../../components/panel";
import { inkClass, resultLook } from "../../components/states";
import { runsOf } from "../../domain/verdicts";
import { useLabels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { useNavigation } from "../../navigation/place";
import { CriterionDetails } from "../../spec/criterion";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, FindingPill } from "../../spec/marks";
import { Proof } from "../../spec/proof";
import { returningToCriterion } from "../../spec/requirement-links";
import type { Chosen } from "./selection";

// Criteria shows the results of the evaluation as it wrote them, each with the
// criteria it is about. What a result rests on opens on request, and is open
// from the start for one that does not pass.
export function Criteria({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { results } = chosen.evaluation;
  return (
    <section aria-labelledby="review-criteria" className="space-y-1.5" data-results="">
      <Heading id="review-criteria" title={l.criteria} />
      {results.length === 0 ? (
        <p className="text-sm text-muted">{l.noResults}</p>
      ) : (
        <ul className="divide-y divide-line">
          {results.map((result) => (
            <ResultRow key={result.line} chosen={chosen} result={result} />
          ))}
        </ul>
      )}
    </section>
  );
}

const passed = new Set(["Passed", "Carried"]);

function ResultRow({ chosen, result }: { chosen: Chosen; result: Result }) {
  const l = useLabels();
  const { returnFocus } = useNavigation();
  const { spec, params } = chosen;
  const { criteria } = spec.records.requirements;
  const { word, ids, findings, from, line } = result;
  const origin = `review-result-${line}`;
  const [open, setOpen] = useState(
    () =>
      !passed.has(word) ||
      returnFocus.includes(`${origin}-`) ||
      ids.some((id) => returningToCriterion(returnFocus, id)),
  );
  const { tone } = resultLook(word);
  const runs = runsOf(ids);
  return (
    <li data-result={word}>
      <div className="relative grid min-h-target grid-cols-[5rem_minmax(0,1fr)_auto] items-center gap-x-3 rounded-control py-1.5 hover:bg-hover">
        <span
          className={`text-sm font-semibold ${passed.has(word) ? "text-ink" : inkClass[tone]}`}
          id={`${origin}-word`}
          data-tone={passed.has(word) ? "grey" : tone}
        >
          {statusLabel(l, word)}
        </span>
        <span id={`${origin}-ids`} className="flex flex-wrap items-center gap-x-1.5 gap-y-1">
          {runs.map((run) => (
            <DeclarationPill key={run} id={run} size="sm" tone="grey" />
          ))}
          {spec.records.review.findings
            .filter(({ id }) => findings.includes(id))
            .map((finding) => (
              <Link
                key={finding.id}
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: chosen.evaluation.id, finding: finding.id }}
                resetScroll={false}
                id={`${origin}-${finding.id}`}
                className="relative z-1 inline-flex min-h-target min-w-target items-center rounded-control hover:underline desk:min-h-0 desk:min-w-0"
              >
                <FindingPill finding={finding} size="sm" />
              </Link>
            ))}
          {from && (
            <Link
              to="/specs/$month/$day/review"
              params={params}
              search={{ rv: from }}
              id={`${origin}-${from}`}
              className="relative z-1 ml-1 inline-flex min-h-target items-center font-mono text-xs text-accent hover:underline desk:min-h-0"
              translate="no"
            >
              {from}
            </Link>
          )}
        </span>
        <button
          type="button"
          id={`${origin}-toggle`}
          aria-expanded={open}
          aria-controls={open ? `${origin}-text` : undefined}
          aria-labelledby={`${origin}-word ${origin}-ids`}
          onClick={() => setOpen(!open)}
          className="flex size-target cursor-pointer items-center justify-center rounded-control text-muted after:absolute after:inset-0 aria-expanded:rotate-90 desk:size-8"
        >
          <Icon name="chevron-right" />
        </button>
      </div>
      {open && (
        <div id={`${origin}-text`} className="space-y-2 pt-1 pb-3 text-sm" data-result-text="">
          {result.text && (
            <div className="flex items-start gap-3">
              <p
                className="max-w-measure min-w-0 flex-1 leading-relaxed break-words"
                data-written=""
              >
                <Proof
                  origin={origin}
                  text={result.text}
                  sources={result.sources}
                  params={params}
                />
              </p>
              <LineLink id={`${origin}-source`} params={params} record="review" line={line} bare />
            </div>
          )}
          <ul className="space-y-1">
            {criteria
              .filter(({ id }) => ids.includes(id))
              .map((criterion) => (
                <li key={criterion.id} data-criterion-result={criterion.id}>
                  <CriterionDetails criterion={criterion} />
                </li>
              ))}
          </ul>
        </div>
      )}
    </li>
  );
}
