import type { Document, Event, Item } from "../../api.gen";
import { lineParts } from "../../spec/entry-line";
import { blockAt, mountHead, partOf, rowParts, shorten, slotIn, type RowTarget } from "./mount-row";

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

type EntryTarget = RowTarget & { words: { slot: HTMLElement; word: string }[] };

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

// withoutProof leaves out the links that end a line of the progress, from the
// last middle dot. The same entries stand beside the line, named for what they did.
function withoutProof(line: Element, restore: Restore) {
  const links: ChildNode[] = [];
  let node = line.lastChild;
  if (!(node instanceof HTMLElement) || !node.dataset.recordLink) return;
  while (node && !(node instanceof Text && node.data.includes(" · "))) {
    links.unshift(node);
    node = node.previousSibling;
  }
  if (!(node instanceof Text)) return;
  const text = node;
  const whole = text.data;
  for (const link of links) link.remove();
  text.data = whole.replace(/ · [^·]*$/, "");
  restore.push(() => {
    text.data = whole;
    line.append(...links);
  });
}

function mountLimits(list: Element, targets: ExecutionTargets, restore: Restore) {
  const section = document.createElement("section");
  const title = document.createElement("h3");
  section.dataset.limits = "";
  list.before(section);
  section.append(title, list);
  restore.push(() => section.replaceWith(list));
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

// splitLine takes a line of the record apart and gives it back whole.
function splitLine(line: Element, restore: Restore) {
  const original = [...line.childNodes];
  const parts = lineParts(line);
  restore.push(() => {
    if (parts.cut) parts.cut.node.data = parts.cut.whole;
    line.replaceChildren(...original);
  });
  return parts;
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
  const words: EntryTarget["words"] = [];
  list.dataset.entryLines = "";
  restore.push(() => delete list.dataset.entryLines);
  let last = "";
  for (const line of [...list.children] as HTMLElement[]) {
    const word = line.firstElementChild?.textContent ?? "";
    if (word === "Repairs") {
      const next = line.nextSibling;
      line.remove();
      restore.push(() => list.insertBefore(line, next));
      continue;
    }
    const parts = splitLine(line, restore);
    const slot = document.createElement("span");
    const about = document.createElement("span");
    const text = document.createElement("div");
    slot.dataset.word = word;
    if (word === last) slot.dataset.same = "";
    about.dataset.about = "";
    about.append(...parts.about);
    text.append(about, ...parts.text);
    line.dataset.outcome = word;
    line.replaceChildren(slot, text);
    restore.push(() => delete line.dataset.outcome);
    words.push({ slot, word });
    last = word;
  }
  targets.entries.set(event.id, { label: slotIn(heading, restore), links, words });
}
