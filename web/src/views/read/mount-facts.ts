// The fields that open a record or an evaluation, in the order of the file.
export const recordFields = [
  "Track",
  "Requirements",
  "Plan",
  "Status",
  "Amendment",
  "Decided by",
  "Date",
  "Source",
] as const;
export const evaluationFields = ["Verdict", "Date", "Phase", "Revision"] as const;
// The field that opens the strategy of a plan.
export const strategyFields = ["Branch"] as const;

export type FieldName =
  | (typeof recordFields)[number]
  | (typeof evaluationFields)[number]
  | (typeof strategyFields)[number];

// A field gives React the place of its label, and that of its value when the
// value is one of the words Faber writes.
export type Fact = {
  name: FieldName;
  label: HTMLElement;
  word?: { slot: HTMLElement; token: string };
};
export type FactTargets = { strip: HTMLElement; facts: Fact[]; links: HTMLElement };

const words: readonly FieldName[] = ["Track", "Status", "Verdict", "Phase"];

// mountFacts turns the fields that open a list into the cells of a strip. The
// value stays the Markdown the record holds, and so does any other item.
export function mountFacts(
  list: Element | null | undefined,
  names: readonly FieldName[],
  restore: (() => void)[],
): FactTargets | undefined {
  if (!list?.matches("ul")) return undefined;
  const strip = document.createElement("div");
  const cells = document.createElement("dl");
  const links = document.createElement("div");
  strip.dataset.facts = "";
  const facts: Fact[] = [];
  const taken: Element[] = [];
  for (const item of list.children) {
    const line = item.querySelector(":scope > p:first-child") ?? item;
    const [strong, ...value] = line.childNodes;
    const name = names.find((name) => name === strong?.textContent);
    if (!(strong instanceof HTMLElement) || !strong.matches("strong") || !name) break;
    const cell = document.createElement("div");
    const label = document.createElement("dt");
    const body = document.createElement("dd");
    cell.dataset.fact = name;
    cell.dataset.line = item.getAttribute("data-line") ?? "";
    if (words.includes(name)) {
      const token = value
        .map((node) => node.textContent)
        .join("")
        .trim();
      facts.push({ name, label, word: { slot: body, token } });
    } else {
      body.append(...value);
      facts.push({ name, label });
    }
    cell.append(label, body);
    cells.append(cell);
    taken.push(item);
    restore.push(() => line.replaceChildren(strong, ...value));
  }
  if (!facts.length) return undefined;
  strip.append(cells, links);
  list.before(strip);
  for (const item of taken) item.remove();
  const emptied = !list.children.length;
  if (emptied) list.remove();
  restore.push(() => {
    list.prepend(...taken);
    if (emptied) strip.replaceWith(list);
    else strip.remove();
  });
  return { strip, facts, links };
}
