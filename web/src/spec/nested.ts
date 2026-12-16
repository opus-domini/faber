// A list item of a record may hold lists under its first line: an item of
// the plan that reads "Write the tests:" names the tests in a list below it.
// The inspection gives an item its first line alone; the HTML of the record,
// which marks each item with its line, holds the rest.

export interface Nested {
  // The lists under the item, as the HTML of the record draws them.
  html: string;
  // How many entries the lists hold at their first level.
  count: number;
}

// read keeps the lists of the records read last, by their HTML, so a view
// that shows the plan and the review reads each once.
const read = new Map<string, Map<number, Nested>>();

// nestedLists gives the lists that each list item of a record holds, by the
// line of the item. The HTML is read once for each record.
export function nestedLists(html: string): Map<number, Nested> {
  const known = read.get(html);
  if (known) {
    return known;
  }
  const lists = new Map<number, Nested>();
  const page = new DOMParser().parseFromString(html, "text/html");
  for (const item of page.querySelectorAll<HTMLElement>("li[data-line]")) {
    const held = [...item.children].filter((child) => child.matches("ul, ol"));
    if (held.length > 0) {
      lists.set(Number(item.dataset.line), {
        html: held.map((list) => list.outerHTML).join(""),
        count: held.reduce((n, list) => n + list.querySelectorAll(":scope > li").length, 0),
      });
    }
  }
  read.set(html, lists);
  if (read.size > 4) {
    read.delete(read.keys().next().value!);
  }
  return lists;
}
