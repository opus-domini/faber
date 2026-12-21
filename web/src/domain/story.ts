import type { Choice, Event, Evaluation, Spec } from "../api.gen";
import type { RecordKind } from "./facts";

// The story of a spec is what each day holds, record by record. The records
// carry dates and no times, so nothing here says which came first in a day.
export interface Day {
  // date is empty for what carries no date.
  date: string;
  choices: { record: RecordKind; ids: string[] }[];
  entries: Event[];
  evaluations: { number: number; evaluation: Evaluation }[];
}

const isDate = /^\d{4}-\d{2}-\d{2}$/;

function dateOf(choice: Choice): string | undefined {
  return ["Date", "Recorded", "Confirmed"]
    .map((field) => choice.fields[field])
    .find((value) => value !== undefined && isDate.test(value));
}

export function storyOf(spec: Spec): Day[] {
  const days = new Map<string, Day>();
  const at = (date: string) => {
    const key = isDate.test(date) ? date : "";
    let day = days.get(key);
    if (!day) {
      day = { date: key, choices: [], entries: [], evaluations: [] };
      days.set(key, day);
    }
    return day;
  };
  for (const record of ["requirements", "plan"] as const) {
    const dated = spec.records[record].choices.flatMap((choice) => {
      const date = dateOf(choice);
      return date ? [{ id: choice.id, date }] : [];
    });
    for (const [date, group] of Map.groupBy(dated, (choice) => choice.date)) {
      at(date).choices.push({ record, ids: group.map((choice) => choice.id) });
    }
  }
  for (const event of spec.records.execution.events) at(event.date).entries.push(event);
  spec.records.review.evaluations.forEach((evaluation, i) =>
    at(evaluation.date).evaluations.push({ number: i + 1, evaluation }),
  );
  return [...days.values()].sort((a, b) =>
    a.date === "" ? 1 : b.date === "" ? -1 : a.date.localeCompare(b.date),
  );
}

export interface Range {
  first: string;
  last: string;
}

// rangesOf folds the IDs that follow each other into their first and last, so
// that DEC-01, DEC-02, DEC-03 and DEC-07 are DEC-01 to DEC-03 and DEC-07.
export function rangesOf(ids: string[]): Range[] {
  const parts = (id: string) => /^(.*?)(\d+)$/.exec(id);
  const out: Range[] = [];
  for (const id of ids) {
    const range = out.at(-1);
    const last = range && parts(range.last);
    const next = parts(id);
    if (last && next && last[1] === next[1] && Number(next[2]) === Number(last[2]) + 1) {
      range.last = id;
    } else {
      out.push({ first: id, last: id });
    }
  }
  return out;
}

// actionsOf counts the entries of each action, the most frequent first.
export function actionsOf(entries: Event[]): { action: string; count: number }[] {
  return [...Map.groupBy(entries, (entry) => entry.action)]
    .map(([action, group]) => ({ action, count: group.length }))
    .sort((a, b) => b.count - a.count);
}
