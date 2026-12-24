import { settles, type Since } from "../../domain/entries";
import { count, fill, type Labels } from "../../i18n/labels";

// openLeft says how much of what an entry reopened, or saw fail, still waits.
export function openLeft(l: Labels, { open }: Since): string | undefined {
  if (open.n === 0) return undefined;
  return open.n === open.total ? l.notRepaired : fill(l.someNotRepaired, { ...open });
}

// headLeft says what is left of an entry in its own head, under the words it
// writes: what waits, or else how many of the marks it gave still rest on it. An
// entry that only transcribes marks of older work proves none.
export function headLeft(l: Labels, words: string[], since: Since): string | undefined {
  const { proves } = since;
  const open = openLeft(l, since);
  if (open) return open;
  if (words.filter(settles).join() === "Archived") return l.archiveNotice;
  if (proves.n === 0) return undefined;
  return proves.n === proves.total
    ? count(l, "provesItsItems", proves.total)
    : fill(l.provesSomeItems, { ...proves });
}
