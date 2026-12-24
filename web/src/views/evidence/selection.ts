import type { Spec } from "../../api.gen";
import { findingsOf } from "../../domain/entries";
import { choicesOf, logShown, type LogKey } from "../../domain/log";
import { evidenceAt, type EvidenceSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";

// The log opens on its newest entry, and the address can ask for the order of
// the record instead. A filter shows where the entries differ, or where the
// address chose.
export function selectEvidence(spec: Spec, search: EvidenceSearch) {
  const events = spec.records.execution.events;
  const shown = logShown(events, search);
  const rows = search.order === "oldest" ? shown : shown.toReversed();
  const entry = rows.find((event) => event.id === search.entry);
  const choices = (by: LogKey, differ: boolean) =>
    search[by] !== undefined || differ ? choicesOf(events, by, search) : [];
  const linked = events.filter((event) => findingsOf(event).length > 0).length;
  const words = choicesOf(events, "action", search);
  const groups = choicesOf(events, "group", search);
  return {
    selected: {
      spec,
      search,
      rows,
      entry,
      words,
      tabs: choices("action", words.length > 1),
      milestones: choices("group", groups.length > 1),
      findings: choices("links", linked > 0 && linked < events.length)[0]?.count,
    },
    filtered: !entry && events.some((event) => event.id === search.entry),
    opened: entry ?? rows[0],
  };
}

export type Chosen = ReturnType<typeof selectEvidence>["selected"] & { params: SpecParams };

// narrowedTo gives the query of a choice in the head of the log. It keeps the
// entry of the address only if the choice has it in the list.
export function narrowedTo(
  { spec, search }: Chosen,
  change: Parameters<typeof evidenceAt>[1],
): EvidenceSearch {
  const next = evidenceAt(search, change);
  const stays = logShown(spec.records.execution.events, next).some(({ id }) => id === search.entry);
  return stays ? next : evidenceAt(next, { entry: undefined });
}
