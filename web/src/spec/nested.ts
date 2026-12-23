import { lineParts } from "./entry-line";

// The inspection exposes a short title. The rendered Markdown keeps the rest
// of the title's paragraph and any paragraphs and lists that follow it inside
// the same item.
export interface Nested {
  html: string;
  // Only list entries are counted in the checklist.
  count: number;
}

// The parts of a record are read from its HTML once: a view that shows two
// records, or the same one again, finds the most recent ones already read.
function remembered<K, V>(read: (page: Document) => Map<K, V>): (html: string) => Map<K, V> {
  const known = new Map<string, Map<K, V>>();
  return (html) => {
    const before = known.get(html);
    if (before) return before;
    const parts = read(new DOMParser().parseFromString(html, "text/html"));
    known.set(html, parts);
    if (known.size > 4) {
      known.delete(known.keys().next().value!);
    }
    return parts;
  };
}

// restOf gives the lines that follow the first one in the first paragraph of
// an item. The inspection reads the first line alone, and the writer may go on
// in the next one.
function restOf(item: HTMLElement): string {
  const first = item.firstElementChild;
  const paragraph = first?.matches("p") && item.firstChild === first ? first : item;
  const end = [...paragraph.children].find((child) => child.matches("ul, ol, p, pre, table"));
  const texts = item.ownerDocument.createTreeWalker(paragraph, NodeFilter.SHOW_TEXT);
  for (let node = texts.nextNode(); node; node = texts.nextNode()) {
    if (end && end.compareDocumentPosition(node) & ~Node.DOCUMENT_POSITION_PRECEDING) break;
    const at = node.nodeValue!.indexOf("\n");
    if (at < 0) continue;
    const range = item.ownerDocument.createRange();
    range.setStart(node, at + 1);
    if (end) range.setEndBefore(end);
    else range.setEnd(paragraph, paragraph.childNodes.length);
    const rest = item.ownerDocument.createElement("p");
    rest.append(range.cloneContents());
    return rest.textContent.trim() ? rest.outerHTML : "";
  }
  return "";
}

function detailsOf(page: Document, before: (item: HTMLElement) => string): Map<number, Nested> {
  const details = new Map<number, Nested>();
  for (const item of page.querySelectorAll<HTMLElement>("li[data-line]")) {
    const rest = before(item);
    const held = [...item.children].filter((child) => child.matches("ul, ol, p:not(:first-child)"));
    if (rest || held.length > 0) {
      details.set(Number(item.dataset.line), {
        html: rest + held.map((list) => list.outerHTML).join(""),
        count: held.reduce((n, list) => n + list.querySelectorAll(":scope > li").length, 0),
      });
    }
  }
  return details;
}

// nestedContent gives the supporting detail of each item by its source line.
export const nestedContent = remembered((page) => detailsOf(page, restOf));

// resultContent gives what stands under the paragraph of each result. The
// inspection joins the lines of that paragraph, so the text of a result
// already holds them.
export const resultContent = remembered((page) => detailsOf(page, () => ""));

// Said is what an entry says: the text of each line, by its line in the record,
// and the blocks under them.
export interface Said {
  lines: Map<number, string>;
  html: string;
}

// entryContent gives what each entry of an execution says by its ID, drawn as
// Read draws it: its title and the word of a line stand apart.
export const entryContent = remembered((page) => {
  const entries = new Map<string, Said>();
  for (const heading of page.querySelectorAll("h3[data-line]")) {
    if (!/^EV-\d+$/.test(heading.textContent)) continue;
    const blocks: Element[] = [];
    let block = heading.nextElementSibling;
    while (block && !/^H[1-6]$/.test(block.tagName)) {
      blocks.push(block);
      block = block.nextElementSibling;
    }
    const [, list, ...said] = blocks;
    const lines = new Map<number, string>();
    for (const line of list?.children ?? []) {
      const text = page.createElement("p");
      text.append(...lineParts(line.cloneNode(true) as Element).text);
      if (text.hasChildNodes()) lines.set(Number(line.getAttribute("data-line")), text.outerHTML);
    }
    entries.set(heading.textContent, {
      lines,
      html: said.map((each) => each.outerHTML).join(""),
    });
  }
  return entries;
});
