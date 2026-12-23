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
  return unique(lines.map(({ word }) => (word === "Also reopened" ? "Reopened" : word)));
}

// aboutItem are the lines of an entry that name an item.
export function aboutItem(entry: Event, id: string): Outcome[] {
  return entry.outcomes.filter(({ ids }) => ids.includes(id));
}

// standingOn are the items whose mark rests on the entry now.
export function standingOn(entry: Event, items: Item[]): Item[] {
  return items.filter((item) => item.entry === entry.id);
}

const settling = new Set(["Done", "Passed", "Failed", "Reopened", "Archived"]);

// superseded tells whether later entries took the place of everything this one
// had settled. An observation settles nothing, so nothing takes its place.
export function superseded(entry: Event, items: Item[], limits: { entry: string }[]): boolean {
  return (
    entry.outcomes.some(({ word }) => settling.has(word)) &&
    standingOn(entry, items).length === 0 &&
    !limits.some((limit) => limit.entry === entry.id)
  );
}

// tallyOf counts the items each word of an entry settles, in its order.
export function tallyOf(entry: Event): { word: string; count: number }[] {
  return [...Map.groupBy(entry.outcomes, ({ word }) => word)]
    .filter(([word]) => settling.has(word))
    .map(([word, lines]) => ({ word, count: unique(lines.flatMap(({ ids }) => ids)).length }));
}

// wordsAcross counts the entries that use each word about one of the items, the
// most frequent first.
export function wordsAcross(entries: Event[], items: string[]): { word: string; count: number }[] {
  const words = entries.flatMap((entry) => wordsIn(items.flatMap((id) => aboutItem(entry, id))));
  return [...Map.groupBy(words, (word) => word)]
    .map(([word, uses]) => ({ word, count: uses.length }))
    .sort((a, b) => b.count - a.count);
}
