import type { Document, Evaluation, Finding } from "../../api.gen";
import {
  blockAt,
  mountLines,
  mountSection,
  partOf,
  rowParts,
  slotIn,
  splitLine,
  withoutProof,
  type LineTarget,
  type RowTarget,
} from "./mount-row";

// The places a review gives to React: what the review says now, every
// evaluation and every finding. The text stays the Markdown the record holds.
export type ReviewTargets = {
  // The line that says the verdict, over the title of the latest evaluation.
  verdict: HTMLElement | undefined;
  limits: { title: HTMLElement; none: HTMLElement | undefined; rows: LimitRow[] } | undefined;
  // The findings beside their heading, and each one in its row.
  tally: HTMLElement | undefined;
  board: Map<string, RowTarget & { severity: HTMLElement }>;
  criteria: CriteriaRow[];
  history: Map<string, { label: HTMLElement; cells: HTMLElement[] }>;
  evaluations: Map<string, RowTarget & { verdict: HTMLElement; words: LineTarget[] }>;
  findings: Map<string, RowTarget & { severity: HTMLElement; words: LineTarget[] }>;
  // The decisions and the results, by their line.
  judged: Map<number, LineTarget>;
};

// A criterion that waits stands with the limits, after its word.
type LimitRow = { word: HTMLElement; criteria: string[]; evaluation: string; links: HTMLElement };
type CriteriaRow = LineTarget & { criteria: string[]; findings: string[]; evaluation: string };

type Restore = (() => void)[];

export const noReview = (): ReviewTargets => ({
  verdict: undefined,
  limits: undefined,
  tally: undefined,
  board: new Map(),
  criteria: [],
  history: new Map(),
  evaluations: new Map(),
  findings: new Map(),
  judged: new Map(),
});

export function mountReview(
  root: HTMLElement,
  { kind, evaluations, findings }: Document,
  restore: Restore,
): ReviewTargets {
  const targets = noReview();
  if (kind !== "review" || !evaluations.length) return targets;
  mountVerdict(root, evaluations, targets, restore);
  for (const finding of findings) mountFinding(root, finding, targets, restore);
  for (const evaluation of evaluations) mountEvaluation(root, evaluation, targets, restore);
  return targets;
}

const criteriaIn = (text: string) => text.match(/AC-\d+(–AC-\d+)?/g) ?? [];
const findingsIn = (text: string) => [...new Set(text.match(/REV-\d+/g))];

// placeBefore puts one place for React before a block.
function placeBefore(block: Element, restore: Restore): HTMLElement {
  const slot = document.createElement("div");
  block.before(slot);
  restore.push(() => slot.remove());
  return slot;
}

// withoutLines takes off the lines that open with a word that React writes.
// A list with no other line leaves too.
function withoutLines(list: Element, words: string[], restore: Restore) {
  const original = [...list.childNodes];
  for (const line of Array.from(list.children)) {
    if (words.includes(line.firstElementChild?.textContent ?? "")) line.remove();
  }
  restore.push(() => list.replaceChildren(...original));
  if (list.children.length) return;
  const after = document.createComment("");
  list.replaceWith(after);
  restore.push(() => after.replaceWith(list));
}

// The first section says what the last evaluation concluded, and where every
// finding and every criterion stands after it.
function mountVerdict(
  root: HTMLElement,
  evaluations: Evaluation[],
  targets: ReviewTargets,
  restore: Restore,
) {
  const section = root.querySelector<HTMLElement>(".record > h2");
  const blocks = section ? partOf(section) : [];
  const [title, list] = blocks;
  if (!title?.matches("p") || !list?.matches("ul")) return;
  targets.verdict = placeBefore(title, restore);
  title.dataset.verdictTitle = "";
  restore.push(() => delete title.dataset.verdictTitle);
  withoutLines(list, ["Verdict", "Reviewed"], restore);
  mountLimits(list, targets, restore);
  const [findings, criteria, history] = blocks.filter((block) => block.matches("h3"));
  if (findings) {
    targets.tally = document.createElement("span");
    findings.append(targets.tally);
    const { tally } = targets;
    restore.push(() => tally.remove());
    const rows = findings.nextElementSibling;
    if (rows?.matches("ul")) mountBoard(rows as HTMLElement, targets, restore);
  }
  const standing = criteria?.nextElementSibling;
  if (standing?.matches("ul")) {
    const proofs = [...standing.children].map((line) => {
      const [evaluation = ""] = withoutProof(line, restore);
      const text = line.textContent;
      return { criteria: criteriaIn(text), findings: findingsIn(text), evaluation };
    });
    // Nothing here says why, so the whole line is what it is about.
    targets.criteria = mountLines(standing as HTMLElement, () => true, restore).map((line, i) => {
      line.about.replaceChildren();
      return { ...line, ...proofs[i]! };
    });
  }
  const table = history?.nextElementSibling;
  if (history && table?.matches("table")) {
    mountHistory(history, table as HTMLElement, evaluations, targets, restore);
  }
}

function mountLimits(list: Element, targets: ReviewTargets, restore: Restore) {
  const title = mountSection(list, "limits", restore);
  let none: HTMLElement | undefined;
  const rows: LimitRow[] = [];
  for (const line of list.children) {
    const [evaluation = ""] = withoutProof(line, restore);
    const word = line.firstElementChild?.textContent;
    if (["Limit none stated", "Limit nenhum declarado"].includes(line.textContent)) {
      none = slotIn(line as HTMLElement, restore);
      continue;
    }
    const original = [...line.childNodes];
    const parts = word === "Deferred" ? splitLine(line, restore) : undefined;
    const criteria = criteriaIn(parts?.about.map((node) => node.textContent).join("") ?? "");
    const { label, prose, links } = rowParts();
    if (parts) prose.append(label);
    prose.append(...(parts?.text ?? original.slice(1)));
    line.replaceChildren(prose, links);
    restore.push(() => line.replaceChildren(...original));
    rows.push({ word: label, criteria, evaluation, links });
  }
  targets.limits = { title, none, rows };
}

function mountBoard(list: HTMLElement, { board }: ReviewTargets, restore: Restore) {
  list.dataset.findings = "";
  restore.push(() => delete list.dataset.findings);
  for (const line of [...list.children] as HTMLElement[]) {
    withoutProof(line, restore);
    const { word: box, about, text } = splitLine(line, restore);
    const [id] = findingsIn(about.map((node) => node.textContent).join(""));
    if (!id || !(box instanceof HTMLInputElement)) continue;
    const { label, prose, links } = rowParts();
    const pill = document.createElement("span");
    const severity = document.createElement("span");
    box.setAttribute("aria-label", id);
    label.append(box, pill);
    prose.append(...text);
    line.replaceChildren(label, prose, severity, links);
    restore.push(() => box.removeAttribute("aria-label"));
    board.set(id, { label: pill, severity, links });
  }
}

// One evaluation has no history: the verdict over it says the same.
function mountHistory(
  heading: HTMLElement,
  table: HTMLElement,
  evaluations: Evaluation[],
  { history }: ReviewTargets,
  restore: Restore,
) {
  if (evaluations.length === 1) {
    heading.hidden = table.hidden = true;
    restore.push(() => (heading.hidden = table.hidden = false));
    return;
  }
  table.dataset.history = "";
  restore.push(() => delete table.dataset.history);
  for (const row of table.querySelectorAll<HTMLTableRowElement>("tbody > tr")) {
    const [name, ...cells] = row.cells;
    const link = name?.firstElementChild;
    if (!name || !link) continue;
    const original = [...name.childNodes];
    const label = document.createElement("span");
    const title = document.createElement("span");
    title.append(...original.slice(1));
    name.replaceChildren(label, title);
    restore.push(() => name.replaceChildren(...original));
    history.set(link.textContent, { label, cells: cells.map((cell) => slotIn(cell, restore)) });
  }
}

// An evaluation opens with its title. What follows is what it does not cover,
// the findings, the criteria and how it was checked.
function mountEvaluation(
  root: HTMLElement,
  { id, line, results, decisions }: Evaluation,
  targets: ReviewTargets,
  restore: Restore,
) {
  const heading = blockAt(root, "h3", line);
  const blocks = heading ? partOf(heading) : [];
  const [title, list] = blocks;
  if (!heading || !title || !list?.matches("ul")) return;
  const head = document.createElement("header");
  const { label, prose, links } = rowParts();
  head.dataset.evaluation = id;
  head.dataset.line = String(line);
  heading.before(head);
  label.append(heading);
  prose.append(title);
  head.append(label, prose, links);
  restore.push(() => head.replaceWith(heading, title));
  const verdict = placeBefore(list, restore);
  withoutLines(list, ["Verdict", "Reviewed"], restore);
  const words = mountLines(list, () => false, restore);
  const judged = new Set([...results, ...decisions].map((each) => each.line));
  for (const block of [verdict, ...blocks.slice(1)]) {
    if (block.matches("ul") && judged.has(Number(block.dataset.line))) {
      for (const [i, target] of mountLines(block, () => true, restore).entries()) {
        target.about.replaceChildren();
        targets.judged.set(Number((block.children[i] as HTMLElement).dataset.line), target);
      }
    }
    // Titles alone leave the evaluation and its findings.
    if (!block.matches("[data-record-finding]")) {
      block.dataset.detail = "";
      restore.push(() => delete block.dataset.detail);
    }
  }
  targets.evaluations.set(id, { label: slotIn(heading, restore), links, verdict, words });
}

// A finding stands beside its ID: its title, how much it matters, where it is,
// what the reviewer saw and how to fix it.
function mountFinding(
  root: HTMLElement,
  { id, line }: Finding,
  targets: ReviewTargets,
  restore: Restore,
) {
  const heading = blockAt(root, "h5", line);
  const blocks = heading ? partOf(heading) : [];
  const [title, list] = blocks;
  if (!heading || !title || !list?.matches("ul")) return;
  const row = document.createElement("article");
  const { label, prose, links } = rowParts();
  row.dataset.recordFinding = id;
  row.dataset.line = String(line);
  title.id = `read-finding-${id}`;
  row.setAttribute("aria-labelledby", title.id);
  prose.dataset.entryBody = "";
  heading.before(row);
  label.append(heading);
  prose.append(...blocks);
  row.append(label, prose, links);
  restore.push(() => {
    title.removeAttribute("id");
    row.replaceWith(heading, ...blocks);
  });
  const severity = placeBefore(list, restore);
  withoutLines(list, ["Severity"], restore);
  const fix = fixOf(prose.lastElementChild, restore);
  const words = [list, ...(fix ? [fix] : [])].flatMap((part) =>
    mountLines(part, () => false, restore),
  );
  targets.findings.set(id, { label: slotIn(heading, restore), links, severity, words });
}

// fixOf gives the line that closes a finding a list of its own. A text that ends
// in bullets takes the line into its list, where Markdown wraps it in a paragraph.
function fixOf(last: Element | null, restore: Restore): HTMLElement | undefined {
  const line = last?.matches("ul") ? last.lastElementChild : null;
  const holder = line?.querySelector(":scope > p:only-child") ?? line;
  if (!(line instanceof HTMLElement) || holder?.firstElementChild?.textContent !== "Fix") return;
  if (!holder.firstElementChild.matches("strong")) return;
  if (holder !== line) {
    const whole = [...holder.childNodes];
    line.replaceChildren(...whole);
    restore.push(() => {
      holder.replaceChildren(...whole);
      line.replaceChildren(holder);
    });
  }
  const list = document.createElement("ul");
  last!.after(list);
  list.append(line);
  restore.push(() => {
    last!.append(line);
    list.remove();
  });
  return list;
}
