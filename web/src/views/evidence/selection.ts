import type { Spec } from "../../api.gen";
import { choicesOf, logKeys, logShown } from "../../domain/log";
import type { EvidenceSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";

// The log opens on its newest entry, and the address can ask for the order of
// the record instead. A filter shows where the entries differ, or where the
// address chose.
export function selectEvidence(spec: Spec, search: EvidenceSearch) {
  const events = spec.records.execution.events;
  const shown = logShown(events, search);
  const rows = search.order === "oldest" ? shown : shown.toReversed();
  const entry = rows.find((event) => event.id === search.entry);
  const filters = logKeys
    .map((by) => ({ by, choices: choicesOf(events, by, search) }))
    .filter(
      ({ by, choices }) => search[by] !== undefined || choices.length > (by === "links" ? 0 : 1),
    );
  return {
    selected: { spec, search, rows, filters, entry },
    filtered: !entry && events.some((event) => event.id === search.entry),
    opened: entry ?? rows[0],
  };
}

export type Chosen = ReturnType<typeof selectEvidence>["selected"] & { params: SpecParams };
