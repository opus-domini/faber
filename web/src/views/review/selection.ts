import type { Spec } from "../../api.gen";
import { findingIDs, openAt, resolvedAt } from "../../domain/verdicts";
import type { ReviewSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";

// Review is unlocked when it has at least one evaluation. An unknown ID
// uses the same choice as an address with no ID, with a notice about it. A
// finding is a part of the whole review, so any of them can stand beside any
// evaluation.
export function selectReview(spec: Spec, search: ReviewSearch) {
  const { evaluations } = spec.records.review;
  const latest = spec.summary.latest;
  const named = search.rv ? evaluations.findIndex((e) => e.id === search.rv) : -1;
  const index = named >= 0 ? named : latest >= 0 ? latest : evaluations.length - 1;
  const evaluation = evaluations[index]!;
  const open = openAt(spec, index);
  const resolved = resolvedAt(spec, index);
  const all = findingIDs(spec);
  const finding = search.finding && all.includes(search.finding) ? search.finding : undefined;
  return {
    selected: { spec, evaluations, evaluation, index, latest, open, resolved, all, finding },
    opened: finding ?? open[0]?.id ?? resolved[0]?.id,
    missingEvaluation: named < 0 ? search.rv : undefined,
    missingFinding: finding ? undefined : search.finding,
  };
}

export type Chosen = ReturnType<typeof selectReview>["selected"] & { params: SpecParams };
