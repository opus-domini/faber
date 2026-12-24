import type { Event } from "../api.gen";
import { entriesOf } from "./checklist";
import { findingsOf, groupsOf, itemsOf, wordsOf } from "./entries";

// The keys that narrow the log.
const logKeys = ["action", "group", "links"] as const;
export type LogKey = (typeof logKeys)[number];

export interface LogFilter {
  action?: string;
  group?: string;
  links?: string;
  item?: string;
}

export interface Choice {
  value: string;
  count: number;
}

// An entry can write several words and stand in several groups, and it belongs
// to each of them.
const holds: Record<LogKey, (event: Event, value: string) => boolean> = {
  action: (event, value) => wordsOf(event).includes(value),
  group: (event, value) => groupsOf(event).includes(value),
  links: (event) => findingsOf(event).length > 0,
};

function keeps(event: Event, filter: LogFilter, except?: LogKey): boolean {
  return logKeys.every((key) => {
    const value = filter[key];
    return key === except || value === undefined || holds[key](event, value);
  });
}

function about(events: Event[], item: string | undefined): Event[] {
  return item === undefined ? events : entriesOf(item, events);
}

// logShown are the entries every filter keeps, in record order.
export function logShown(events: Event[], filter: LogFilter): Event[] {
  return about(events, filter.item).filter((event) => keeps(event, filter));
}

// The words of an entry, in the order the record writes them.
const words = [
  "Done",
  "Passed",
  "Failed",
  "Reopened",
  "Archived",
  "Observed",
  "Limit",
  "Lifted",
  "Corrects",
];

// valuesOf are the values one key can filter by: those the record writes, with
// the groups in the order of the plan.
function valuesOf(events: Event[], key: LogKey): string[] {
  switch (key) {
    case "links":
      return events.some((event) => holds.links(event, "finding")) ? ["finding"] : [];
    case "group":
      return [...new Set(events.flatMap(groupsOf))].sort(
        (a, b) =>
          Number(a === "FINAL") - Number(b === "FINAL") ||
          a.localeCompare(b, "en", { numeric: true }),
      );
    default:
      return words.filter((word) => events.some((event) => holds.action(event, word)));
  }
}

// choicesOf gives each value of one key with the entries it holds under the
// other filters.
export function choicesOf(events: Event[], key: LogKey, filter: LogFilter): Choice[] {
  const others = about(events, filter.item).filter((event) => keeps(event, filter, key));
  return valuesOf(events, key).map((value) => ({
    value,
    count: others.filter((event) => holds[key](event, value)).length,
  }));
}

// aroundOn are the entries that name an item this one names, before it and
// after it, the nearest first.
export function aroundOn(entry: Event, events: Event[]): { earlier: Event[]; later: Event[] } {
  const own = new Set(itemsOf(entry));
  const at = events.findIndex((event) => event.id === entry.id);
  const same = (event: Event) => itemsOf(event).some((id) => own.has(id));
  return {
    earlier: events.slice(0, at).filter(same).reverse(),
    later: events.slice(at + 1).filter(same),
  };
}
