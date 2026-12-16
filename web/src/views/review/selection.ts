import type { Spec } from "../../api.gen";
import { openAt, resolvedAt } from "../../domain/verdicts";
import type { ReviewSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";

// Review is unlocked when it has at least one evaluation. An unknown line
// uses the same choice as an address with no line, with a notice about it.
export function selectReview(spec: Spec, search: ReviewSearch) {
  const { evaluations, findings } = spec.records.review;
  const latest = spec.summary.latest;
  const named = search.rv ? evaluations.findIndex((e) => e.line === search.rv) : -1;
  const index = named >= 0 ? named : latest >= 0 ? latest : evaluations.length - 1;
  const evaluation = evaluations[index]!;
  const open = openAt(spec, index);
  const resolved = resolvedAt(spec, index);

  // Only a row this evaluation can actually show may take over the screen
  // on a phone. Even a partial review can have a row without a passage.
  const requested = search.finding;
  const matches = (row: { id: string }) => row.id === requested;
  const finding =
    requested && (open.some(matches) || resolved.some(matches)) ? requested : undefined;
  const unmatched = finding ? undefined : requested;
  const elsewhere = unmatched && findings.some(matches) ? unmatched : undefined;
  const missingFinding = elsewhere ? undefined : unmatched;
  const raised = elsewhere ? evaluations.findIndex((e) => e.open.includes(elsewhere)) : -1;
  return {
    selected: { evaluations, evaluation, index, latest, open, resolved, finding },
    missingEvaluation: named < 0 ? search.rv : undefined,
    missingFinding,
    elsewhere,
    raised: raised >= 0 ? { line: evaluations[raised]!.line, number: raised + 1 } : undefined,
  };
}

export type Chosen = ReturnType<typeof selectReview>["selected"] & { params: SpecParams };
