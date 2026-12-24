import type { Document, Event, Item } from "../../api.gen";
import {
  blockAt,
  mountHead,
  mountLines,
  mountSection,
  partOf,
  rowParts,
  shorten,
  slotIn,
  splitLine,
  withoutProof,
  type LineTarget,
  type RowTarget,
} from "./mount-row";

// The places an execution gives to React: the board of its progress, the
// limits that stand, the items with the entry behind each mark, and the
// entries. The text stays the Markdown the record holds.
export type ExecutionTargets = {
  // What stays open in each milestone, as the record compacts it.
  board: Map<string, { label: HTMLElement; open: HTMLElement; ids: string[] }>;
  limits: { title: HTMLElement; rows: { links: HTMLElement; ids: string[] }[] } | undefined;
  milestones: Map<string, RowTarget>;
  items: Map<string, RowTarget>;
  entries: Map<string, EntryTarget>;
};

type EntryTarget = RowTarget & { words: LineTarget[]; recorded: HTMLElement | undefined };

type Restore = (() => void)[];

export const noExecution = (): ExecutionTargets => ({
  board: new Map(),
  limits: undefined,
  milestones: new Map(),
  items: new Map(),
  entries: new Map(),
});

export function mountExecution(
  root: HTMLElement,
  { kind, events, limits }: Document,
  items: Item[],
  restore: Restore,
): ExecutionTargets {
  const targets = noExecution();
  if (kind !== "execution") return targets;
  const board = root.querySelector<HTMLElement>(".record > h2 + table");
  if (board) {
    mountBoard(board, targets, restore);
    const list = board.nextElementSibling;
    if (limits.length && list?.matches("ul")) mountLimits(list, targets, restore);
  }
  for (const item of items) mountItem(root, item, targets, restore);
  for (const event of events) mountEntry(root, event, targets, restore);
  mountHeads(root, targets, restore);
  return targets;
}

// The table of the record becomes one row per milestone, with what stays open.
function mountBoard(table: HTMLElement, { board }: ExecutionTargets, restore: Restore) {
  table.dataset.board = "";
  restore.push(() => delete table.dataset.board);
  for (const row of table.querySelectorAll<HTMLTableRowElement>("tbody > tr")) {
    const [name, , open] = row.cells;
    const id = /^(M\d+|FINAL): /.exec(name?.textContent ?? "")?.[1];
    if (!name || !open || !id || !shorten(name, `${id}: `, restore)) continue;
    const original = [...name.childNodes];
    const label = document.createElement("span");
    const title = document.createElement("span");
    title.append(...original);
    name.replaceChildren(label, title);
    restore.push(() => name.replaceChildren(...original));
    const ids = runsOf([...open.childNodes]);
    board.set(id, { label, open: slotIn(open, restore), ids });
  }
}

// runsOf reads the IDs as the record compacts them, "M01.VAL03–VAL06" for four.
function runsOf(nodes: Node[]): string[] {
  const text = nodes.map((node) => node.textContent).join("");
  return text.match(/(M\d+\.[A-Z]+|FINAL)\d+(–[A-Z]+\d+)?/g) ?? [];
}

function mountLimits(list: Element, targets: ExecutionTargets, restore: Restore) {
  const title = mountSection(list, "limits", restore);
  const rows = [...list.children].map((line) => {
    withoutProof(line, restore);
    const parts = splitLine(line, restore);
    const row = rowParts();
    row.prose.append(...parts.text);
    line.replaceChildren(row.prose, row.links);
    return { links: row.links, ids: runsOf(parts.about) };
  });
  targets.limits = { title, rows };
}

// The names of the phases stand under the final checks alone.
function mountHeads(root: HTMLElement, { milestones }: ExecutionTargets, restore: Restore) {
  for (const heading of root.querySelectorAll<HTMLElement>(".record > :is(h3, h4)")) {
    if (heading.matches("h4")) {
      heading.dataset.group = "FINAL";
      restore.push(() => delete heading.dataset.group);
      continue;
    }
    const id = /^(M\d+|FINAL): /.exec(heading.textContent)?.[1];
    const head = id && mountHead(heading, id, restore);
    if (head) milestones.set(id, head);
  }
}

// An item keeps the box its line holds. The criteria, the impacts and the
// proof written around its text become links beside it.
function mountItem(root: HTMLElement, item: Item, { items }: ExecutionTargets, restore: Restore) {
  const line = blockAt(root, "ul > li", item.mark);
  if (!line?.textContent.trimStart().startsWith(item.id)) return;
  withoutProof(line, restore);
  const { word: box, text } = splitLine(line, restore);
  if (!(box instanceof HTMLInputElement)) return;
  const { label, prose, links } = rowParts();
  prose.dataset.requirementBody = "";
  links.dataset.requirementLinks = "";
  box.setAttribute("aria-label", item.id);
  label.append(box);
  prose.append(...text);
  line.dataset.requirement = item.id;
  line.replaceChildren(label, prose, links);
  items.set(item.id, { label, links });
  restore.push(() => {
    box.removeAttribute("aria-label");
    delete line.dataset.requirement;
  });
}

// An entry opens with its title. Its lines stand in two columns, the word and
// what it says, and a word that repeats is written once.
function mountEntry(root: HTMLElement, event: Event, targets: ExecutionTargets, restore: Restore) {
  const heading = blockAt(root, "h3", event.line);
  const blocks = heading ? partOf(heading) : [];
  const [title, list] = blocks;
  if (!heading || !title || !list?.matches("ul")) return;
  const row = document.createElement("article");
  const { label, prose, links } = rowParts();
  row.dataset.entry = event.id;
  row.dataset.line = String(event.line);
  title.id = `read-entry-${event.id}`;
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
  // A repair stands beside the entry, as a link of both.
  for (const line of Array.from(list.children)) {
    if (line.firstElementChild?.textContent !== "Repairs") continue;
    const next = line.nextSibling;
    line.remove();
    restore.push(() => list.insertBefore(line, next));
  }
  const words = mountLines(list, () => true, restore);
  const recorded = words.find(({ word }) => word === "Recorded")?.text;
  targets.entries.set(event.id, {
    label: slotIn(heading, restore),
    links,
    words,
    recorded: recorded && slotIn(recorded, restore),
  });
}
