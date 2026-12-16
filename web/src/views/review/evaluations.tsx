import { Link } from "@tanstack/react-router";
import { useEffect } from "react";
import type { Evaluation } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Mark } from "../../components/mark";
import { Panel } from "../../components/panel";
import { shortRevision } from "../../domain/facts";
import { resolutions } from "../../domain/verdicts";
import { count, fill, useLabels } from "../../i18n/labels";
import { useNavigation } from "../../navigation/place";
import type { Chosen } from "./selection";

// Evaluations is the list of the evaluations, oldest first.
export function Evaluations({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { revealInColumn } = useNavigation();
  const { evaluations, params, evaluation } = chosen;
  // The chosen evaluation is brought into sight in its column.
  useEffect(
    () => revealInColumn(() => document.getElementById(`review-rv-${evaluation.line}`)),
    [evaluation.line, revealInColumn],
  );
  return (
    <Panel
      title={l.evaluations}
      id="review-evaluations"
      aside={count(l, "evaluations", evaluations.length)}
    >
      <ul className="p-1.5">
        {evaluations.map((evaluation, i) => (
          <li key={evaluation.line}>
            <Link
              to="/specs/$month/$day/review"
              params={params}
              search={{ rv: evaluation.line }}
              resetScroll={false}
              id={`review-rv-${evaluation.line}`}
              className="block space-y-1 rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover"
              data-chosen={i === chosen.index ? "" : undefined}
              data-evaluation-line={evaluation.line}
            >
              <span className="flex items-center gap-2">
                <b className="whitespace-nowrap">{fill(l.evaluation, { n: i + 1 })}</b>
                <code className="min-w-0 truncate text-xs" title={evaluation.revision}>
                  {shortRevision(evaluation.revision)}
                </code>
                {i === chosen.latest && (
                  <span className="ml-auto text-xs font-semibold text-accent">{l.latest}</span>
                )}
              </span>
              <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
                <Mark token={evaluation.verdict} />
                <span className="text-xs text-muted">
                  {fill(l.openCount, { n: evaluation.open.length })} ·{" "}
                  {count(l, "resolved", resolutions(evaluation))}
                </span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </Panel>
  );
}

// useArrows gives the links to the evaluation before and after the one shown,
// where the list of the evaluations does not stand beside it, or a faint
// place where there is none. A single evaluation has no arrows.
export function useArrows(chosen: Chosen, place: "selector" | "head") {
  const l = useLabels();
  const { evaluations, params, index } = chosen;
  const size = place === "selector" ? "size-target" : "size-8";
  const arrow = (to: Evaluation | undefined, label: string, which: "previous" | "next") => {
    const icon = which === "previous" ? "chevron-left" : "chevron-right";
    return to ? (
      <Link
        to="/specs/$month/$day/review"
        params={params}
        search={{ rv: to.line }}
        resetScroll={false}
        id={place === "selector" ? `review-${which}` : `review-head-${which}`}
        aria-label={label}
        title={label}
        className={`flex ${size} shrink-0 items-center justify-center rounded-control border border-line hover:bg-hover`}
      >
        <Icon name={icon} />
      </Link>
    ) : (
      <span
        aria-disabled="true"
        className={`flex ${size} shrink-0 items-center justify-center rounded-control border border-line text-muted opacity-50`}
      >
        <Icon name={icon} />
      </span>
    );
  };
  return evaluations.length < 2
    ? undefined
    : {
        previous: arrow(evaluations[index - 1], l.previousEvaluation, "previous"),
        next: arrow(evaluations[index + 1], l.nextEvaluation, "next"),
      };
}

// Selector stands for the list on a phone, where the findings need the
// width: the evaluation shown, and the one before and after it. On a desk
// narrower than the list and the evaluation side by side, the head of the
// evaluation holds the arrows.
export function Selector({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { evaluations, finding, evaluation, index } = chosen;
  const arrows = useArrows(chosen, "selector");
  return (
    <div
      className={`${finding ? "hidden" : "flex"} items-center gap-2 rounded-panel border border-line bg-panel p-2 desk:hidden`}
      data-selector=""
    >
      {arrows?.previous}
      <div className="min-w-0 flex-1 space-y-1 px-1">
        <span className="block text-xs text-muted">
          {fill(l.evaluationPlace, { n: index + 1, total: evaluations.length })}
        </span>
        <code className="block truncate text-sm font-semibold" title={evaluation.revision}>
          {shortRevision(evaluation.revision)}
        </code>
        <Mark token={evaluation.verdict} />
      </div>
      {arrows?.next}
    </div>
  );
}
