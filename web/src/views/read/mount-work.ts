import type { Document, Evaluation, Event, Finding, Item } from "../../api.gen";
import { evaluationFields, mountFacts, type FactTargets } from "./mount-facts";
import { mountRow, rowParts, type RowTarget } from "./mount-row";

// The places the execution and the review give to React: the ID of each part,
// its facts and its links. The text stays the Markdown the record holds.
export type WorkTargets = {
  // The items of the checklist, by ID.
  items: Map<string, RowTarget>;
  entries: Map<string, { label: HTMLElement; head: HTMLElement; findings?: HTMLElement }>;
  evaluations: Map<string, { label: HTMLElement; facts: FactTargets }>;
  findings: Map<string, RowTarget>;
  // The results and the decisions, by line: evaluations repeat their IDs.
  judged: Map<number, RowTarget>;
  // The words of the record drawn as a chip where they stand.
  tokens: { slot: HTMLElement; token: string }[];
};

type Restore = (() => void)[];

export const noWork = (): WorkTargets => ({
  items: new Map(),
  entries: new Map(),
  evaluations: new Map(),
  findings: new Map(),
  judged: new Map(),
  tokens: [],
});

export function mountWork(
  root: HTMLElement,
  { events, evaluations, findings }: Document,
  items: Item[],
  restore: Restore,
): WorkTargets {
  const targets = noWork();
  for (const item of items) mountItem(root, item, targets, restore);
  for (const event of events) mountEntry(root, event, targets, restore);
  if (evaluations.length) mountIndex(root, evaluations, targets, restore);
  for (const evaluation of evaluations) mountEvaluation(root, evaluation, targets, restore);
  for (const finding of findings) mountFinding(root, finding, targets, restore);
  return targets;
}

function blockAt(root: HTMLElement, tag: string, line: number) {
  return root.querySelector<HTMLElement>(`.record > ${tag}[data-line="${line}"]`);
}

// partOf gives an entry or a finding the blocks under its heading, up to the
// next one of its level. The text of a finding can hold smaller headings.
function partOf(heading: HTMLElement): HTMLElement[] {
  const blocks: HTMLElement[] = [];
  for (
    let next = heading.nextElementSibling;
    next instanceof HTMLElement && !/^H[1-4]$/.test(next.tagName);
    next = next.nextElementSibling
  ) {
    blocks.push(next);
  }
  return blocks;
}

function slotIn(parent: HTMLElement, restore: Restore): HTMLElement {
  const slot = document.createElement("span");
  const original = [...parent.childNodes];
  parent.replaceChildren(slot);
  restore.push(() => parent.replaceChildren(...original));
  return slot;
}

// mountToken takes a word off the start or the end of a text and leaves its
// place beside it.
function mountToken(
  text: Text,
  token: string,
  end: "start" | "end",
  { tokens }: WorkTargets,
  restore: Restore,
) {
  const full = text.data;
  if (end === "start" ? !full.startsWith(token) : !full.endsWith(token)) return;
  const slot = document.createElement("span");
  if (end === "start") {
    text.data = full.slice(token.length);
    text.before(slot);
  } else {
    text.data = full.slice(0, -token.length);
    text.after(slot);
  }
  tokens.push({ slot, token });
  restore.push(() => {
    slot.remove();
    text.data = full;
  });
}

// An item keeps the box its line holds. The criteria and the impacts written
// after its text become links beside it.
function mountItem(root: HTMLElement, item: Item, { items }: WorkTargets, restore: Restore) {
  const row = blockAt(root, "ul > li", item.mark);
  const box = row?.firstElementChild;
  const name = box?.nextElementSibling;
  if (!row || !(box instanceof HTMLInputElement) || name?.textContent !== item.id) return;
  const original = [...row.childNodes];
  const { label, prose, links } = rowParts();
  prose.dataset.requirementBody = "";
  links.dataset.requirementLinks = "";
  const text = original.at(-1);
  const declared = ` (${[...item.criteria, ...item.impacts].join(", ")})`;
  const full = text instanceof Text && text.data.endsWith(declared) ? text.data : undefined;
  if (full !== undefined) (text as Text).data = full.slice(0, -declared.length);
  box.setAttribute("aria-label", item.id);
  label.append(box);
  prose.append(...original.filter((node) => node !== box && node !== name));
  row.dataset.requirement = item.id;
  row.replaceChildren(label, prose, links);
  items.set(item.id, { label, links });
  restore.push(() => {
    if (full !== undefined) (text as Text).data = full;
    box.removeAttribute("aria-label");
    delete row.dataset.requirement;
    row.replaceChildren(...original);
  });
}

// An entry is a card: what it did and to which items stands in its head, over
// the date, the revision and the text as written.
function mountEntry(root: HTMLElement, event: Event, targets: WorkTargets, restore: Restore) {
  const heading = blockAt(root, "h4", event.line);
  const blocks = heading ? partOf(heading) : [];
  const [action, , names] = blocks;
  if (!heading || !action) return;
  const entry = document.createElement("article");
  entry.dataset.entry = event.id;
  entry.dataset.line = String(event.line);
  heading.id = `read-entry-${event.id}`;
  entry.setAttribute("aria-labelledby", heading.id);
  const card = document.createElement("div");
  card.dataset.card = "";
  const head = document.createElement("header");
  heading.before(entry);
  card.append(head, ...blocks.slice(1));
  entry.append(heading, card);
  action.remove();
  restore.push(() => {
    heading.removeAttribute("id");
    entry.replaceWith(heading, ...blocks);
  });
  targets.entries.set(event.id, {
    label: slotIn(heading, restore),
    head,
    ...(event.findings.length && names ? { findings: slotIn(names, restore) } : {}),
  });
}

// The index of the review names the verdict of each evaluation in one column.
function mountIndex(
  root: HTMLElement,
  evaluations: Evaluation[],
  targets: WorkTargets,
  restore: Restore,
) {
  const index = root.querySelector(".record > table");
  if (!index || Number(index.getAttribute("data-line")) > evaluations[0]!.line) return;
  const verdicts = new Set(evaluations.map(({ verdict }) => verdict));
  for (const cell of index.querySelectorAll("tbody td")) {
    const text = cell.firstChild;
    if (text instanceof Text && verdicts.has(text.data)) {
      mountToken(text, text.data, "start", targets, restore);
    }
  }
}

function mountEvaluation(
  root: HTMLElement,
  evaluation: Evaluation,
  targets: WorkTargets,
  restore: Restore,
) {
  const heading = blockAt(root, "h2", evaluation.line);
  const facts = mountFacts(heading?.nextElementSibling, evaluationFields, restore);
  if (!heading || !facts) return;
  const row = document.createElement("div");
  row.dataset.evaluation = evaluation.id;
  row.dataset.line = String(evaluation.line);
  heading.before(row);
  row.append(heading, facts.strip);
  restore.push(() => row.replaceWith(heading, facts.strip));
  targets.evaluations.set(evaluation.id, { label: slotIn(heading, restore), facts });
  for (const { id, status, line } of [...evaluation.results, ...evaluation.decisions]) {
    const item = blockAt(root, "ul > li", line);
    if (!item) continue;
    item.dataset.requirement = id;
    const text = mountRow(item, `${id}:`, targets.judged, line, restore);
    if (text) mountToken(text, status, "start", targets, restore);
    restore.push(() => delete item.dataset.requirement);
  }
}

// A finding keeps its title, without the ID beside it, and its severity.
function mountFinding(root: HTMLElement, finding: Finding, targets: WorkTargets, restore: Restore) {
  const heading = blockAt(root, "h4", finding.line);
  const first = heading?.firstChild;
  const prefix = `${finding.id}: `;
  if (!heading || !(first instanceof Text) || !first.data.startsWith(prefix)) return;
  const blocks = partOf(heading);
  const row = document.createElement("article");
  row.dataset.recordFinding = finding.id;
  row.dataset.line = String(finding.line);
  heading.id = `read-finding-${finding.id}`;
  row.setAttribute("aria-labelledby", heading.id);
  const { label, prose, links } = rowParts();
  prose.dataset.findingBody = "";
  heading.before(row);
  prose.append(heading, ...blocks);
  row.append(label, prose, links);
  const full = first.data;
  first.data = full.slice(prefix.length);
  restore.push(() => {
    first.data = full;
    heading.removeAttribute("id");
    row.replaceWith(heading, ...blocks);
  });
  const last = heading.lastChild;
  if (last instanceof Text) {
    mountToken(last, `[${finding.severity}]`, "end", targets, restore);
  }
  targets.findings.set(finding.id, { label, links });
}
