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
