import type { Document } from "../../api.gen";
import { mountSection, partOf, type RowTarget } from "./mount-row";

// The places a research gives to React: what the answer does not cover, and each
// recommendation and each source beside its ID.
export type ResearchTargets = {
  limits: { title: HTMLElement; none: HTMLElement | undefined } | undefined;
  rows: Map<string, RowTarget>;
};

type Restore = (() => void)[];

export const noResearch = (): ResearchTargets => ({ limits: undefined, rows: new Map() });

export function mountResearch(
  root: HTMLElement,
  { kind, recommendations }: Document,
  rows: ResearchTargets["rows"],
  restore: Restore,
): ResearchTargets {
  const targets: ResearchTargets = { ...noResearch(), rows };
  if (kind !== "research") return targets;
  for (const { id } of recommendations) {
    if (rows.has(id)) mountPoint(root.querySelector(`[data-requirement="${id}"]`)!, restore);
  }
  const section = root.querySelector<HTMLElement>(".record > h2");
  const [question, ...answer] = section ? partOf(section) : [];
  if (!question?.matches("p") || !question.querySelector(":scope > strong:only-child")) {
    return targets;
  }
  question.dataset.question = "";
  restore.push(() => delete question.dataset.question);
  targets.limits = mountLimits(
    answer.findLast((block) => block.matches("ul")),
    answer.at(-1) ?? question,
    restore,
  );
  return targets;
}

const block = "p, ul, ol, pre, blockquote, table, div, hr, h1, h2, h3, h4, h5, h6";

// The word of a recommendation stands beside its ID, so the row opens with the title.
function mountPoint(row: HTMLElement, restore: Restore) {
  const body = row.querySelector<HTMLElement>("[data-requirement-body]")!;
  const line = body.querySelector<HTMLElement>(":scope > p:first-child") ?? body;
  const word = line.querySelector(":scope > strong");
  const dash = word?.nextSibling;
  if (!word || !(dash instanceof Text)) return;
  const original = [...line.childNodes];
  const whole = dash.data;
  const title = document.createElement("p");
  title.dataset.pointTitle = "";
  dash.data = whole.replace(/^\s*—\s*/, "");
  const from = original.indexOf(dash);
  const blocks = original.findIndex((node) => node instanceof Element && node.matches(block));
  title.append(...original.slice(from, blocks < 0 ? undefined : blocks));
  word.remove();
  if (line === body) body.prepend(title);
  else line.replaceWith(title);
  restore.push(() => {
    dash.data = whole;
    if (line !== body) title.replaceWith(line);
    line.replaceChildren(...original);
  });
}

// The limits close the answer. Markdown joins them to a list that comes right
// before, so they get a list of their own. A research without one says so.
function mountLimits(source: HTMLElement | undefined, last: HTMLElement, restore: Restore) {
  const list = document.createElement("ul");
  const lines = source ? limitsOf(source) : [];
  const original = lines.map((line) => [line, [...line.childNodes]] as const);
  let none: HTMLElement | undefined;
  last.after(list);
  for (const [line, nodes] of original) {
    const text = document.createElement("div");
    const holder = textOf(line);
    const kept = [...holder.childNodes];
    text.append(...kept.slice(1));
    line.replaceChildren(text);
    restore.push(() => {
      holder.replaceChildren(...kept);
      line.replaceChildren(...nodes);
    });
  }
  list.append(...lines);
  if (!lines.length) {
    none = document.createElement("li");
    list.append(none);
  }
  const emptied = source && !source.children.length;
  if (emptied) source.hidden = true;
  restore.push(() => {
    source?.append(...lines);
    if (emptied) source.hidden = false;
    list.remove();
  });
  return { title: mountSection(list, "limits", restore), none };
}

const textOf = (line: Element) => line.querySelector(":scope > p:only-child") ?? line;

// A limit is a line that opens with the word.
function limitsOf(list: HTMLElement): HTMLElement[] {
  const lines = [...list.children] as HTMLElement[];
  const other = lines.findLastIndex((line) => {
    const word = textOf(line).firstChild;
    return !(word instanceof Element && word.matches("strong") && word.textContent === "Limit");
  });
  return lines.slice(other + 1);
}
