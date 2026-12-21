import type { Event, Item, Spec } from "../api.gen";
import { milestoneOf } from "./facts";

// The three kinds of item of a milestone, in the order of the checklist. The
// inspection gives no other: an ID is M<nn>.TASK<nn>, .VAL<nn> or .CLOSE<nn>.
const kinds = ["TASK", "VAL", "CLOSE"] as const;
export type Kind = (typeof kinds)[number];

export const planFilters = ["open", "reopened"] as const;
export type PlanFilter = (typeof planFilters)[number];

export type Reopenings = Record<string, number>;

export function kindOf(id: string): Kind {
  return (/\.(TASK|VAL|CLOSE)\d+$/.exec(id)?.[1] ?? "TASK") as Kind;
}

// waits tells whether an item is an open closure check whose milestone still
// has an open task or validation: the check cannot close before them.
export function waits(item: Item, items: Item[]): boolean {
  if (item.checked || kindOf(item.id) !== "CLOSE") {
    return false;
  }
  const milestone = milestoneOf(item.id);
  return items.some(
    (other) =>
      !other.checked && kindOf(other.id) !== "CLOSE" && milestoneOf(other.id) === milestone,
  );
}

export type ItemState = "marked" | "reopened" | "waiting" | "open";

// stateOf gives the state the mark of an item shows: marked, or open and then
// reopened, waiting for its milestone, or open.
export function stateOf(item: Item, items: Item[], reopenings: Reopenings): ItemState {
  if (item.checked) {
    return "marked";
  }
  if ((reopenings[item.id] ?? 0) > 0) {
    return "reopened";
  }
  return waits(item, items) ? "waiting" : "open";
}

// shown gives the items a filter keeps, in their order.
export function shown(
  items: Item[],
  filter: PlanFilter | undefined,
  reopenings: Reopenings,
): Item[] {
  switch (filter) {
    case "open":
      return items.filter((item) => !item.checked);
    case "reopened":
      return items.filter((item) => (reopenings[item.id] ?? 0) > 0);
    default:
      return items;
  }
}

export function filterCounts(
  items: Item[],
  reopenings: Reopenings,
): Record<"all" | PlanFilter, number> {
  return {
    all: items.length,
    open: shown(items, "open", reopenings).length,
    reopened: shown(items, "reopened", reopenings).length,
  };
}

export interface Group {
  kind: Kind;
  // The items the filter keeps.
  items: Item[];
  // The marked items and all the items of the kind, whatever the filter.
  marked: number;
  total: number;
}

// groupsOf splits the items of a milestone by kind. A kind with no item has no
// group; a group keeps its counts when the filter leaves none of its items.
export function groupsOf(items: Item[], visible: Item[]): Group[] {
  return kinds
    .map((kind) => {
      const all = items.filter((item) => kindOf(item.id) === kind);
      return {
        kind,
        items: visible.filter((item) => kindOf(item.id) === kind),
        marked: all.filter((item) => item.checked).length,
        total: all.length,
      };
    })
    .filter((group) => group.total > 0);
}

// A correction follows the original on the same timeline without changing the mark.
export function entriesOf(id: string, events: Event[]): Event[] {
  const related = new Set<string>();
  return events.filter((event) => {
    if (!event.ids.includes(id) && !related.has(event.corrects)) return false;
    related.add(event.id);
    return true;
  });
}

export interface History {
  // now starts at the entry that says where the item stands and holds what
  // came after it, in record order.
  now: Event[];
  // earlier holds the others, newest first.
  earlier: Event[];
}

// historyOf splits the entries of an item: a marked item stands at its last
// completion and an open one at its last reopening. An item with neither
// stands at its last entry. keeps names entries that a view shows with the
// ones of now wherever they are.
export function historyOf(
  item: Item,
  entries: Event[],
  keeps: (entry: Event) => boolean = () => false,
): History {
  const settles = item.checked ? ["Completed", "Archived"] : ["Reopened"];
  const at = entries.findLastIndex(
    (entry) => settles.includes(entry.action) && entry.ids.includes(item.id),
  );
  const from = at < 0 ? entries.length - 1 : at;
  const shown = (entry: Event, i: number) => i >= from || keeps(entry);
  return {
    now: entries.filter(shown),
    earlier: entries.filter((entry, i) => !shown(entry, i)).toReversed(),
  };
}

export interface Latest {
  status: string;
  revision: string;
  evaluation: number;
}

// latestResult gives the result the latest completed evaluation gave a
// criterion, with its revision, or nothing when it gave none.
export function latestResult(spec: Spec, criterion: string): Latest | undefined {
  const evaluation = spec.records.review.evaluations[spec.summary.latest];
  const result = evaluation?.results.find((each) => each.id === criterion);
  if (!evaluation || !result) {
    return undefined;
  }
  return {
    status: result.status,
    revision: evaluation.revision,
    evaluation: spec.summary.latest + 1,
  };
}

export interface Place {
  index: number;
  total: number;
  previous?: string;
  next?: string;
}

// placeOf gives the place of an item among the items shown, and the items
// before and after it, or nothing when the filter hides it.
export function placeOf(visible: Item[], id: string): Place | undefined {
  const index = visible.findIndex((item) => item.id === id);
  if (index < 0) {
    return undefined;
  }
  return {
    index: index + 1,
    total: visible.length,
    ...(index > 0 ? { previous: visible[index - 1]!.id } : {}),
    ...(index < visible.length - 1 ? { next: visible[index + 1]!.id } : {}),
  };
}
