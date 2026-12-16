import type { Event } from "../api.gen";

// The evidence is narrowed by two filters, the phase and the action. An entry
// outside the form faber plan record writes has neither, and the empty value
// chooses it: such an entry is never left out of a count.

export type LogKey = "phase" | "action";

export interface LogFilter {
  phase?: string;
  action?: string;
}

export interface Choice {
  value: string;
  count: number;
}

function keeps(event: Event, filter: LogFilter, except?: LogKey): boolean {
  return (
    (except === "phase" || filter.phase === undefined || event.phase === filter.phase) &&
    (except === "action" || filter.action === undefined || event.action === filter.action)
  );
}

// logShown are the entries both filters keep, in record order.
export function logShown(events: Event[], filter: LogFilter): Event[] {
  return events.filter((event) => keeps(event, filter));
}

// choicesOf gives each value of one key, in the order the record first
// writes it, with the entries it holds under the other filter. Their counts
// add up to all, the entries the other filter keeps.
export function choicesOf(
  events: Event[],
  key: LogKey,
  filter: LogFilter,
): { all: number; choices: Choice[] } {
  const under = events.filter((event) => keeps(event, filter, key));
  const values = [...new Set(events.map((event) => event[key]))];
  return {
    all: under.length,
    choices: values.map((value) => ({
      value,
      count: under.filter((event) => event[key] === value).length,
    })),
  };
}

// earlierOn are the entries before this one that name one of its items,
// newest first.
export function earlierOn(entry: Event, events: Event[]): Event[] {
  return events
    .filter((event) => event.line < entry.line && event.ids.some((id) => entry.ids.includes(id)))
    .reverse();
}
