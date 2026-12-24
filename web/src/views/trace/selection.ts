import type { Spec } from "../../api.gen";
import { criteriaShown, type CriteriaFilter } from "../../domain/chain";
import type { Kind } from "../../domain/links";
import type { TraceSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";

// kindOf is what the address asks to trace. The criteria need the plan and its
// marks: without them the impacts stand first.
export function kindOf(spec: Spec, search: TraceSearch): Kind {
  if (search.goal) return "goals";
  if (search.risk) return "risks";
  if (search.impact) return "impacts";
  return search.group ?? (spec.summary.plan ? "criteria" : "impacts");
}

// The view opens the criterion of the address, or the first one that does not
// pass, or else the first one of the list. A filter that would keep nothing or
// everything is no choice, unless the address made it.
export function selectTrace(spec: Spec, search: TraceSearch) {
  const criteria = spec.records.requirements.criteria;
  const visible = criteriaShown(spec, search.filter);
  const criterion = criteria.find((c) => c.id === search.ac);
  const filters = (["failing", "changed"] satisfies CriteriaFilter[]).filter((filter) => {
    const { length } = criteriaShown(spec, filter);
    return search.filter === filter || (length > 0 && length < criteria.length);
  });
  const failing = criteriaShown(spec, "failing")[0];
  return {
    selected: { spec, search, visible, filters },
    criterion,
    opened: criterion ?? (failing && visible.includes(failing) ? failing : visible[0]),
  };
}

export type Chosen = ReturnType<typeof selectTrace>["selected"] & { params: SpecParams };
