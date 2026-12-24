import type { Event, Item, Outcome } from "../api.gen";

// What the lines of an entry say of the items, the findings and the other
// entries they name. An item that falls with another one is reopened too.

const unique = (ids: string[]) => [...new Set(ids)];

export const isItem = (id: string) => /^(M\d+\.|FINAL\d)/.test(id);

export function itemsOf(entry: Event): string[] {
  return unique(entry.outcomes.flatMap(({ ids }) => ids.filter(isItem)));
}

export function findingsOf(entry: Event): string[] {
  return unique(entry.outcomes.flatMap(({ findings }) => findings));
}

// groupsOf are the milestones an entry is about, and FINAL for the final checks.
export function groupsOf(entry: Event): string[] {
  return unique(entry.outcomes.flatMap(({ ids }) => ids.map(groupOf)));
}

function groupOf(id: string): string {
  return id.startsWith("FINAL") ? "FINAL" : id.split(".")[0]!;
}

export function correctsOf(entry: Event): string[] {
  return unique(
    entry.outcomes.flatMap(({ word, entries }) => (word === "Corrects" ? entries : [])),
  );
}

// correctionsOf are the later entries that correct this one.
export function correctionsOf(id: string, entries: Event[]): string[] {
  return entries.filter((other) => correctsOf(other).includes(id)).map((other) => other.id);
}

// wordsOf are the words the entry writes, in its order.
export function wordsOf(entry: Event): string[] {
  return wordsIn(entry.outcomes);
}

function wordsIn(lines: Outcome[]): string[] {
  return unique(lines.map(({ word }) => plain(word)));
}

// An item that falls with another one is reopened like it.
const plain = (word: string) => (word === "Also reopened" ? "Reopened" : word);

// aboutItem are the lines of an entry that name an item.
export function aboutItem(entry: Event, id: string): Outcome[] {
  return entry.outcomes.filter(({ ids }) => ids.includes(id));
}

// standingOn are the items whose mark rests on the entry now.
export function standingOn(entry: Event, items: Item[]): Item[] {
  return items.filter((item) => item.entry === entry.id);
}

const settling = new Set(["Done", "Passed", "Failed", "Reopened", "Archived"]);

// settles tells whether a word says where an item stands from then on.
export const settles = (word: string) => settling.has(plain(word));

// gives and takesAway tell whether a word marks an item or leaves it without
// its mark.
const gives = (word: string) => word === "Done" || word === "Passed";
export const takesAway = (word: string) => plain(word) === "Reopened" || word === "Failed";

const marks = (word: string) => settles(word) && !takesAway(word);

// namedAs are the items the entry names in the lines with some words.
function namedAs(entry: Event, by: (word: string) => boolean): Set<string> {
  return new Set(entry.outcomes.flatMap(({ word, ids }) => (by(word) ? ids.filter(isItem) : [])));
}

// openOn are the items the entry took a mark from that have had none since. A
// later entry that sees one of them fail again marks nothing.
export function openOn(entry: Event, events: Event[], items: Item[]): Item[] {
  const took = namedAs(entry, takesAway);
  if (took.size === 0) return [];
  const later = events.slice(events.findIndex(({ id }) => id === entry.id) + 1);
  const marked = new Set(later.flatMap((event) => [...namedAs(event, marks)]));
  return items.filter(({ id, checked }) => took.has(id) && !checked && !marked.has(id));
}

// superseded tells whether later entries took the place of everything this one
// had settled. An observation settles nothing, so nothing takes its place.
export function superseded(
  entry: Event,
  { events, limits }: { events: Event[]; limits: { entry: string }[] },
  items: Item[],
): boolean {
  return (
    entry.outcomes.some(({ word }) => settles(word)) &&
    standingOn(entry, items).length === 0 &&
    openOn(entry, events, items).length === 0 &&
    !limits.some((limit) => limit.entry === entry.id)
  );
}

// A limit says what the evidence of an item does not cover, and a correction
// is about another entry. Neither says what became of an item.
const aside = new Set(["Limit", "Lifted", "Corrects"]);

export const bounds = (word: string) => word === "Limit" || word === "Lifted";

export interface Named {
  // The milestone, or FINAL for the final checks.
  group: string;
  items: { id: string; item: Item | undefined; word: string }[];
}

// namedBy are the milestones an entry is about, in the order of the plan, each
// with the items the entry names there and its word for each one. A word that
// settles an item says more of it than an observation.
export function namedBy(entry: Event, items: Item[]): Named[] {
  const words = new Map<string, string>();
  for (const { word, ids } of entry.outcomes) {
    if (aside.has(word)) continue;
    for (const id of ids) {
      const written = words.get(id);
      if (!written || (settles(word) && !settles(written))) words.set(id, plain(word));
    }
  }
  const place = new Map(items.map((item, i) => [item.id, i]));
  const named = [...words.keys()]
    .filter(isItem)
    .toSorted((a, b) => (place.get(a) ?? items.length) - (place.get(b) ?? items.length))
    .map((id) => ({ id, item: items[place.get(id) ?? -1], word: words.get(id)! }));
  const groups = Map.groupBy(named, ({ id }) => groupOf(id));
  const about = new Set([...words.keys()].map(groupOf));
  return unique([...items.map(({ id }) => groupOf(id)), ...about])
    .filter((group) => about.has(group))
    .map((group) => ({ group, items: groups.get(group) ?? [] }));
}

// Share is how many of some items are still as an entry left them.
export interface Share {
  n: number;
  total: number;
}

export interface Since {
  // The marks the entry gave that still rest on it.
  proves: Share;
  // The items the entry left without a mark that have had none since.
  open: Share;
  correctedBy: string[];
  repairedBy: string[];
  // The entries the items rest on when none is left on this one and none is
  // still open, and no entry says that it repaired this one.
  replacedBy: string[];
}

// sinceThen tells what the later entries left of one.
export function sinceThen(entry: Event, events: Event[], items: Item[]): Since {
  const own = namedAs(entry, settles);
  const standing = standingOn(entry, items);
  const holders = new Set(items.filter(({ id }) => own.has(id)).map((item) => item.entry));
  const repairedBy = events.filter(({ repairs }) => repairs.includes(entry.id)).map(({ id }) => id);
  const gave = namedAs(entry, gives);
  const open = openOn(entry, events, items);
  return {
    proves: { n: standing.filter(({ id }) => gave.has(id)).length, total: gave.size },
    open: { n: open.length, total: namedAs(entry, takesAway).size },
    correctedBy: correctionsOf(entry.id, events),
    repairedBy,
    replacedBy:
      standing.length === 0 && open.length === 0 && repairedBy.length === 0
        ? events.filter(({ id }) => holders.has(id)).map(({ id }) => id)
        : [],
  };
}

// answerTo is the entry that gave an item back the mark this one took.
export function answerTo(entry: Event, id: string, events: Event[]): string | undefined {
  return events.find(
    ({ repairs, outcomes }) =>
      repairs.includes(entry.id) &&
      outcomes.some(({ word, ids }) => gives(word) && ids.includes(id)),
  )?.id;
}
