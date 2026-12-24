import { Link } from "@tanstack/react-router";
import type { Evaluation } from "../api.gen";
import { Inline } from "../components/inline";
import { limitsOf } from "../domain/verdicts";
import { useLabels } from "../i18n/labels";
import { useSpec } from "./context";
import { DeclarationPill } from "./marks";

// Limits says what the verdict of an evaluation does not cover: what it states
// itself, then what the evaluations state that its carried results rest on,
// each of those with its ID. A criterion that it puts off stands among the
// criteria. An evaluation without a limit claims that everything was checked,
// so that shows too.
export function Limits({ evaluation, origin }: { evaluation: Evaluation; origin: string }) {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const limits = limitsOf(spec, evaluation);
  if (limits.length === 0) {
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
              className="inline-flex min-h-target items-center rounded-control align-middle hover:underline desk:min-h-0"
            >
              <DeclarationPill id={limit.evaluation} size="sm" />
            </Link>
          )}
        </li>
      ))}
    </ul>
  );
}
