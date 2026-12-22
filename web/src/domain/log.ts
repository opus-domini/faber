import type { Event } from "../api.gen";
import { entriesOf } from "./checklist";

// The filters of the log, in the order the view lists them.
export const logKeys = ["action", "group", "links", "phase"] as const;
export type LogKey = (typeof logKeys)[number];

export interface LogFilter {
  action?: string;
  group?: string;
  links?: string;
  phase?: string;
  item?: string;
}

export interface Choice {
  value: string;
  count: number;
}

// An observation can stand in one group and name others, and it belongs to
// each of them.
const holds: Record<LogKey, (event: Event, value: string) => boolean> = {
  action: (event, value) => event.action === value,
  group: (event, value) => event.group === value || event.milestones.includes(value),
  links: (event, value) => (value === "finding" ? event.findings.length > 0 : !event.ids.length),
  phase: (event, value) => event.phase === value,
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

// valuesOf are the values one key can filter by: those the record writes, in
// the order it first writes them, and the groups in the order of the plan.
function valuesOf(events: Event[], key: LogKey): string[] {
  switch (key) {
    case "links":
      return ["finding", "no-item"].filter((value) => events.some((e) => holds.links(e, value)));
    case "group":
      return [...new Set(events.flatMap((event) => [event.group, ...event.milestones]))].sort(
        (a, b) =>
          Number(a === "FINAL") - Number(b === "FINAL") ||
          a.localeCompare(b, "en", { numeric: true }),
      );
    default:
      return [...new Set(events.map((event) => event[key]))];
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

// earlierOn are the entries before this one that name one of its items,
// newest first.
export function earlierOn(entry: Event, events: Event[]): Event[] {
  const at = events.findIndex((event) => event.id === entry.id);
  if (at < 1) return [];
  return events
    .slice(0, at)
    .filter((event) => event.ids.some((id) => entry.ids.includes(id)))
    .reverse();
}

// actionsOf counts the entries of each action, the most frequent first.
export function actionsOf(entries: Event[]): { action: string; count: number }[] {
  return [...Map.groupBy(entries, (entry) => entry.action)]
    .map(([action, group]) => ({ action, count: group.length }))
    .sort((a, b) => b.count - a.count);
}
