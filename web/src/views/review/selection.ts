import type { Spec } from "../../api.gen";
import { fatesOf } from "../../domain/verdicts";
import type { ReviewSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";

// Review is unlocked when it has at least one evaluation, and opens the latest.
// The findings of the whole review stand in a list of their own, which a finding
// of the address opens. An unknown ID uses the same choice as an address with
// no ID, with a notice about it.
export function selectReview(spec: Spec, search: ReviewSearch) {
  const { evaluations, findings } = spec.records.review;
  const named = evaluations.find(({ id }) => id === search.rv);
  const finding = findings.find(({ id }) => id === search.finding);
  const fates = fatesOf(spec, findings);
  const rows = fates.flatMap((fate) => fate.findings);
  const listed = (search.finding !== undefined || search.group) && rows.length > 0;
  return {
    selected: {
      spec,
      // The newest first, as the list has them.
      evaluations: evaluations.toReversed(),
      evaluation: named ?? evaluations.at(-1)!,
      latest: evaluations.at(-1)!,
      fates,
      rows,
    },
    // The finding whose detail is shown, or none beside the list of evaluations.
    opened: listed ? (finding ?? rows[0]) : undefined,
    implicit: listed ? !finding : !named,
    missingEvaluation: named ? undefined : search.rv,
    missingFinding: finding ? undefined : search.finding,
  };
}

export type Chosen = ReturnType<typeof selectReview>["selected"] & { params: SpecParams };
