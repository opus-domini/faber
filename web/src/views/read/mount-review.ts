import type { Document, Evaluation, Finding } from "../../api.gen";
import { evaluationFields, mountFacts, type FactTargets } from "./mount-facts";
import { blockAt, mountRow, partOf, rowParts, slotIn, type RowTarget } from "./mount-row";

// The places a review gives to React: the ID of each part, its facts and its
// links. The text stays the Markdown the record holds.
export type ReviewTargets = {
  evaluations: Map<string, { label: HTMLElement; facts: FactTargets }>;
  findings: Map<string, RowTarget>;
  // The results and the decisions, by line: evaluations repeat their IDs.
  judged: Map<number, RowTarget>;
  // The words of the record drawn as a chip where they stand.
  tokens: { slot: HTMLElement; token: string }[];
};

type Restore = (() => void)[];

export const noReview = (): ReviewTargets => ({
  evaluations: new Map(),
  findings: new Map(),
  judged: new Map(),
  tokens: [],
});

export function mountReview(
  root: HTMLElement,
  { evaluations, findings }: Document,
  restore: Restore,
): ReviewTargets {
  const targets = noReview();
  if (evaluations.length) mountIndex(root, evaluations, targets, restore);
  for (const evaluation of evaluations) mountEvaluation(root, evaluation, targets, restore);
  for (const finding of findings) mountFinding(root, finding, targets, restore);
  return targets;
}

// mountToken takes a word off the start or the end of a text and leaves its
// place beside it.
function mountToken(
  text: Text,
  token: string,
  end: "start" | "end",
  { tokens }: ReviewTargets,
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

// The index of the review names the verdict of each evaluation in one column.
function mountIndex(
  root: HTMLElement,
  evaluations: Evaluation[],
  targets: ReviewTargets,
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
  targets: ReviewTargets,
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
function mountFinding(
  root: HTMLElement,
  finding: Finding,
  targets: ReviewTargets,
  restore: Restore,
) {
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
