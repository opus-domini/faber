import type { Spec } from "../../api.gen";
import { findingsAt } from "../../domain/verdicts";
import type { ReviewSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";

// Review is unlocked when it has at least one evaluation, and opens the latest.
// A finding alone opens the evaluation that raised it, and one named beside an
// evaluation can stand beside any. An unknown ID uses the same choice as an
// address with no ID, with a notice about it.
export function selectReview(spec: Spec, search: ReviewSearch) {
  const { evaluations, findings } = spec.records.review;
  const finding = findings.find(({ id }) => id === search.finding);
  const at = (id: string | undefined) => evaluations.findIndex((each) => each.id === id);
  const named = at(search.rv);
  const raised = search.rv ? -1 : at(finding?.raised);
  const index = named >= 0 ? named : raised >= 0 ? raised : evaluations.length - 1;
  const evaluation = evaluations[index]!;
  const groups = findingsAt(spec, evaluation);
  const rows = [...groups.raised, ...groups.kept, ...groups.resolved];
  return {
    selected: { spec, evaluations, evaluation, index, groups, rows, finding: finding?.id },
    opened: finding ?? rows[0],
    missingEvaluation: named < 0 ? search.rv : undefined,
    missingFinding: finding ? undefined : search.finding,
  };
}

export type Chosen = ReturnType<typeof selectReview>["selected"] & { params: SpecParams };
