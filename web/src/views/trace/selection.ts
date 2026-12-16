import type { Spec } from "../../api.gen";
import { criteriaShown } from "../../domain/chain";
import type { TraceSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";

export function selectTrace(spec: Spec, search: TraceSearch) {
  const criteria = spec.records.requirements.criteria;
  const failing = criteriaShown(spec, "failing");
  const visible = search.filter === "failing" ? failing : criteria;
  const criterion = criteria.find((c) => c.id === search.ac);
  return {
    selected: { spec, search, visible, failing },
    criterion,
    opened: criterion ?? failing[0] ?? visible[0],
  };
}

export type Chosen = ReturnType<typeof selectTrace>["selected"] & { params: SpecParams };
