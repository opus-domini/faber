import { Link } from "@tanstack/react-router";
import { useEffect } from "react";
import type { Evaluation } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Panel } from "../../components/panel";
import { count, fill, useLabels } from "../../i18n/labels";
import { useNavigation } from "../../navigation/place";
import { OpenCount, Verdict } from "../../spec/marks";
import type { Chosen } from "./selection";

// Evaluations is the list of the evaluations, from the latest to the first,
// each with its verdict and what it left open.
export function Evaluations({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { revealInColumn } = useNavigation();
  const { evaluations, params, evaluation: shown } = chosen;
  // The chosen evaluation is brought into sight in its column.
  useEffect(
    () => revealInColumn(() => document.getElementById(`review-rv-${shown.line}`)),
    [shown.line, revealInColumn],
  );
  return (
    <Panel
      title={l.evaluations}
      id="review-evaluations"
      aside={count(l, "evaluations", evaluations.length)}
    >
      <ul className="space-y-0.5 p-1.5">
        {evaluations.toReversed().map((evaluation) => (
          <li key={evaluation.line}>
            <Link
              to="/specs/$month/$day/review"
              params={params}
              search={{ rv: evaluation.id }}
              resetScroll={false}
              id={`review-rv-${evaluation.line}`}
              className="block space-y-1 rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover"
              data-chosen={evaluation === shown ? "" : undefined}
              data-evaluation-line={evaluation.line}
            >
              <span className="flex justify-between gap-2 text-xs text-muted">
                <code translate="no">{evaluation.id}</code>
                {evaluation.date === "unrecorded" ? l.unrecorded : evaluation.date}
              </span>
              <span className="block leading-snug font-semibold break-words" data-written="">
                <Inline text={evaluation.title} />
              </span>
              <span className="flex flex-wrap items-center justify-between gap-x-2">
                <Verdict verdict={evaluation.verdict} ground={false} />
                <OpenCount evaluation={evaluation} />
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
        search={{ rv: to.id }}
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
  const { evaluations, evaluation, index } = chosen;
  const arrows = useArrows(chosen, "selector");
  return (
    <div
      className="flex items-center gap-1 rounded-panel border border-line bg-panel px-1 py-2 desk:hidden"
      data-selector=""
    >
      {arrows?.previous}
      <div className="min-w-0 flex-1 space-y-1">
        <span className="block text-xs text-muted">
          {fill(l.evaluationPlace, { n: index + 1, total: evaluations.length })}
        </span>
        <code className="block truncate text-sm font-semibold" translate="no">
          {evaluation.id}
        </code>
        <Verdict verdict={evaluation.verdict} />
      </div>
      {arrows?.next}
    </div>
  );
}
