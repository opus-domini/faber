import { bounds } from "../../domain/entries";
import type { Labels } from "../../i18n/labels";

// titlesOf names the parts of an entry after the words it writes: the items it
// is about, and the text that says how or why.
export function titlesOf(words: string[]): { items: keyof Labels; text: keyof Labels } {
  const own = words.filter((word) => !bounds(word));
  const only = (...those: string[]) => own.length > 0 && own.every((word) => those.includes(word));
  if (only("Reopened")) return { items: "itemsReopenedBy", text: "whyReopened" };
  if (only("Failed")) return { items: "itemsFailed", text: "whatFailed" };
  if (only("Done", "Passed")) return { items: "itemsMarkedBy", text: "howChecked" };
  if (only("Archived")) return { items: "itemsMarkedBy", text: "entrySays" };
  if (only("Observed")) return { items: "entryAbout", text: "whatObserved" };
  return { items: "entryAbout", text: "entrySays" };
}
