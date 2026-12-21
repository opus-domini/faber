import type { Spec } from "../../api.gen";
import { criteriaShown, resultsAcross, type CriteriaFilter } from "../../domain/chain";
import type { TraceGroup, TraceSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";

export type Kind = "criteria" | TraceGroup;

// kindOf is what the address asks to trace. The criteria need the plan and its
// marks: without them the impacts stand first.
export function kindOf(spec: Spec, search: TraceSearch): Kind {
  if (search.goal) return "goals";
  if (search.risk) return "risks";
  if (search.impact) return "impacts";
  return search.group ?? (spec.summary.plan ? "criteria" : "impacts");
}

// The view opens the criterion of the address, or the first one that does not
// pass, or else the first one of the list. A filter shows when it can keep
// some of the criteria apart, or when the address chose it.
export function selectTrace(spec: Spec, search: TraceSearch) {
  const criteria = spec.records.requirements.criteria;
  const visible = criteriaShown(spec, search.filter);
  const criterion = criteria.find((c) => c.id === search.ac);
  const evaluated = criteria[0] ? resultsAcross(spec, criteria[0].id).length : 0;
  const filters: CriteriaFilter[] =
    evaluated > 1 || search.filter === "changed" ? ["failing", "changed"] : ["failing"];
  const failing = criteriaShown(spec, "failing")[0];
  return {
    selected: { spec, search, visible, filters },
    criterion,
    opened: criterion ?? (failing && visible.includes(failing) ? failing : visible[0]),
  };
}

export type Chosen = ReturnType<typeof selectTrace>["selected"] & { params: SpecParams };
