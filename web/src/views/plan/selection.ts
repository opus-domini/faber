import type { Spec } from "../../api.gen";
import { shown } from "../../domain/checklist";
import { milestoneOf } from "../../domain/facts";
import type { PlanSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";
import type { Nested } from "../../spec/nested";

// The milestone "final" is the final checks of the plan, outside the count of
// the milestones.
export const final = "final";

// An item link takes precedence over a milestone in the same URL. An address
// that names neither opens where work is left: the first milestone with an open
// item, or the final checks when only they have one. Filtering narrows the list
// but must not lose an explicitly linked detail.
export function selectPlan(spec: Spec, search: PlanSearch) {
  const { plan } = spec.records;
  const { reopenings } = spec.summary;
  const item = search.item
    ? plan.items.concat(plan.final).find((row) => row.id === search.item)
    : undefined;
  const named = search.m === final ? final : plan.milestones.find((m) => m.id === search.m)?.id;
  const left = plan.items.concat(plan.final).find((row) => !row.checked);
  const start = left ? milestoneOf(left.id) : (plan.milestones[0]?.id ?? final);
  const milestone = item ? milestoneOf(item.id) : (named ?? start);
  const rows =
    milestone === final
      ? plan.final
      : plan.items.filter((row) => milestoneOf(row.id) === milestone);
  const visible = shown(rows, search.filter, reopenings);
  const opened = item ?? visible.find((row) => !row.checked) ?? visible[0];
  return {
    selected: { spec, search, milestone, rows, visible, reopenings },
    opened,
    implicit: !item,
    missingItem: item ? undefined : search.item,
    missingMilestone: item || named ? undefined : search.m,
  };
}

export type Chosen = ReturnType<typeof selectPlan>["selected"] & {
  params: SpecParams;
  nested: Map<number, Nested>;
};
