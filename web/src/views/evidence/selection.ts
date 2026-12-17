import type { Spec } from "../../api.gen";
import { choicesOf, logShown } from "../../domain/log";
import type { EvidenceSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";

export function selectEvidence(spec: Spec, search: EvidenceSearch) {
  const events = spec.records.execution.events;
  const rows = logShown(events, search);
  const entry = rows.find((event) => event.id === search.entry);
  const filters = (["phase", "action"] as const)
    .map((by) => ({ by, ...choicesOf(events, by, search) }))
    .filter(({ by, choices }) => search[by] !== undefined || choices.length > 1);
  return {
    selected: { spec, search, rows, filters, entry },
    filtered: !entry && events.some((event) => event.id === search.entry),
    opened: entry ?? rows.at(-1),
  };
}

export type Chosen = ReturnType<typeof selectEvidence>["selected"] & { params: SpecParams };
