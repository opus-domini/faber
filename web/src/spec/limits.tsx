import { Link } from "@tanstack/react-router";
import type { Evaluation } from "../api.gen";
import { Inline } from "../components/inline";
import { deferredAt, limitsOf, runsOf } from "../domain/verdicts";
import { useLabels } from "../i18n/labels";
import { useSpec } from "./context";
import { DeclarationPill } from "./marks";

// Limits says what the verdict of an evaluation does not cover: what it states
// itself, then what the evaluations state that its carried results rest on,
// each of those with its ID, and the criteria it puts off. An evaluation that
// leaves nothing out claims that everything was checked, so that shows too.
export function Limits({ evaluation, origin }: { evaluation: Evaluation; origin: string }) {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const limits = limitsOf(spec, evaluation);
  const deferred = deferredAt(evaluation);
  if (limits.length + deferred.length === 0) {
    return (
      <p className="text-sm text-muted" data-limits={evaluation.id}>
        {l.noLimits}
      </p>
    );
  }
  return (
    <ul className="space-y-1.5" data-limits={evaluation.id} data-written="">
      {limits.map((limit, i) => (
        <li key={i} className="max-w-measure break-words">
          <Inline text={limit.text} />{" "}
          {limit.evaluation !== evaluation.id && (
            <Link
              to="/specs/$month/$day/review"
              params={params}
              search={{ rv: limit.evaluation }}
              id={`${origin}-limit-${i}`}
              className="inline-flex min-h-target items-center font-mono text-xs text-accent hover:underline desk:min-h-0"
              translate="no"
            >
              {limit.evaluation}
            </Link>
          )}
        </li>
      ))}
      {deferred.map(({ line, ids, text }) => (
        <li key={line} className="max-w-measure break-words" data-deferred="">
          <span className="mr-2 inline-flex flex-wrap items-center gap-x-1.5 align-middle">
            <b className="text-sm font-semibold">{l.wordDeferred}</b>
            {runsOf(ids).map((run) => (
              <DeclarationPill key={run} id={run} size="sm" />
            ))}
          </span>
          <Inline text={text} />
        </li>
      ))}
    </ul>
  );
}
