import { lineParts } from "../../spec/entry-line";

export type RowTarget = { label: HTMLElement; links: HTMLElement };

// mountRow gives a declaration its label, its prose and its links on one grid.
// Keep Markdown nodes (including loose paragraphs and inline code) intact.
// Only the inspected prefix up to the first colon becomes a label. The text
// that follows it is returned.
export function mountRow<T extends string | number>(
  item: HTMLElement,
  prefix: string,
  targets: Map<T, RowTarget>,
  key: T,
  restore: (() => void)[],
): Text | undefined {
  // A table starting on the declaration line carries the prefix in its first header cell.
  const opener = item.querySelector(
    ":scope > p:first-child, :scope > table:first-child > thead > tr:first-child > th:first-child",
  );
  const first = (opener ?? item).firstChild;
  if (!(first instanceof Text) || !first.data.startsWith(prefix)) return undefined;
  const full = first.data;
  const original = [...item.childNodes];
  first.data = full.slice(full.indexOf(":") + 1).trimStart();
  const { label, prose, links } = rowParts();
  if (item.dataset.requirement === undefined) {
    item.dataset.response = prefix;
  } else {
    prose.dataset.requirementBody = "";
    links.dataset.requirementLinks = "";
  }
  const responses = [...item.querySelectorAll(":scope > ul:has(> li[data-response])")];
  prose.append(...original);
  item.replaceChildren(label, prose, links, ...responses);
  targets.set(key, { label, links });
  restore.push(() => {
    first.data = full;
    delete item.dataset.response;
    item.replaceChildren(...original);
  });
  return first;
}

// blockAt finds the block of a rendered record that starts at a line.
export function blockAt(root: HTMLElement, tag: string, line: number) {
  return root.querySelector<HTMLElement>(`.record > ${tag}[data-line="${line}"]`);
}

export function rowParts() {
  const label = document.createElement("span");
  const prose = document.createElement("div");
  const links = document.createElement("div");
  links.className = "declaration-links";
  return { label, prose, links };
}

// partOf gives the blocks under a heading, up to the next one of its level.
export function partOf(heading: HTMLElement): HTMLElement[] {
  const blocks: HTMLElement[] = [];
  const level = Number(heading.tagName.slice(1));
  for (
    let next = heading.nextElementSibling;
    next instanceof HTMLElement &&
    !(/^H[1-6]$/.test(next.tagName) && Number(next.tagName.slice(1)) <= level);
    next = next.nextElementSibling
  ) {
    blocks.push(next);
  }
  return blocks;
}

// slotIn puts one place for React where an element holds its text.
export function slotIn(parent: HTMLElement, restore: (() => void)[]): HTMLElement {
  const slot = document.createElement("span");
  const original = [...parent.childNodes];
  parent.replaceChildren(slot);
  restore.push(() => parent.replaceChildren(...original));
  return slot;
}

// shorten takes off the start of a text what the ID beside it already says.
export function shorten(parent: HTMLElement, prefix: string, restore: (() => void)[]): boolean {
  const first = parent.firstChild;
  if (!(first instanceof Text) || !first.data.startsWith(prefix)) return false;
  const full = first.data;
  first.data = full.slice(prefix.length);
  restore.push(() => {
    first.data = full;
  });
  return true;
}

// mountHead gives the title of a milestone its ID and its links on one row.
export function mountHead(heading: HTMLElement, id: string, restore: (() => void)[]) {
  if (!shorten(heading, `${id}: `, restore)) return undefined;
  const head = document.createElement("header");
  const parts = rowParts();
  head.dataset.milestone = id;
  heading.before(head);
  parts.prose.append(heading);
  head.append(parts.label, parts.prose, parts.links);
  restore.push(() => head.replaceWith(heading));
  return { head, ...parts };
}

// splitLine takes a line of the record apart and gives it back whole.
export function splitLine(line: Element, restore: (() => void)[]) {
  const original = [...line.childNodes];
  const parts = lineParts(line);
  restore.push(() => {
    if (parts.cut) parts.cut.node.data = parts.cut.whole;
    line.replaceChildren(...original);
  });
  return parts;
}

// withoutProof takes off the links that end a line, from the last middle dot,
// and gives the IDs they name. The same links stand beside the line.
export function withoutProof(line: Element, restore: (() => void)[]): string[] {
  const links: ChildNode[] = [];
  let node = line.lastChild;
  if (!(node instanceof HTMLElement) || !node.dataset.recordLink) return [];
  while (node && !(node instanceof Text && node.data.includes(" · "))) {
    links.unshift(node);
    node = node.previousSibling;
  }
  if (!(node instanceof Text)) return [];
  const text = node;
  const whole = text.data;
  for (const link of links) link.remove();
  text.data = whole.replace(/ · [^·]*$/, "");
  restore.push(() => {
    text.data = whole;
    line.append(...links);
  });
  return links.flatMap((link) => (link instanceof HTMLElement ? link.textContent : []));
}

// mountSection gathers a list of the record under a title that Faber writes.
export function mountSection(list: Element, name: string, restore: (() => void)[]) {
  const section = document.createElement("section");
  const title = document.createElement("h3");
  section.dataset[name] = "";
  list.before(section);
  section.append(title, list);
  restore.push(() => section.replaceWith(list));
  return title;
}

// A line in two columns: its word, what it is about and what it says.
export type LineTarget = {
  slot: HTMLElement;
  word: string;
  about: HTMLElement;
  text: HTMLElement;
};

// mountLines draws the lines of a list in two columns. A word that repeats is
// written once. Only a line that is about something holds it before a colon.
export function mountLines(
  list: HTMLElement,
  about: (word: string) => boolean,
  restore: (() => void)[],
): LineTarget[] {
  list.dataset.entryLines = "";
  restore.push(() => delete list.dataset.entryLines);
  let last = "";
  return ([...list.children] as HTMLElement[]).map((line) => {
    const word = line.firstElementChild?.textContent ?? "";
    const original = [...line.childNodes];
    const parts = about(word) ? splitLine(line, restore) : { about: [], text: original.slice(1) };
    const target = {
      slot: document.createElement("span"),
      word,
      about: document.createElement("span"),
      text: document.createElement("div"),
    };
    target.slot.dataset.word = word;
    if (word === last) target.slot.dataset.same = "";
    target.about.dataset.about = "";
    target.about.append(...parts.about);
    target.text.append(target.about, ...parts.text);
    line.dataset.outcome = word;
    line.replaceChildren(target.slot, target.text);
    restore.push(() => {
      delete line.dataset.outcome;
      line.replaceChildren(...original);
    });
    last = word;
    return target;
  });
}
