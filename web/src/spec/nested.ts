// The inspection exposes a short title. The rendered Markdown keeps any
// paragraphs and lists that follow the title inside the same item.
export interface Nested {
  html: string;
  // Only list entries are counted in the checklist.
  count: number;
}

// read caches the details of recent records, by their HTML, so a view
// that shows the plan and the review reads each once.
const read = new Map<string, Map<number, Nested>>();

// Resolve supporting detail by the source line of the parent item.
export function nestedContent(html: string): Map<number, Nested> {
  const known = read.get(html);
  if (known) {
    return known;
  }
  const details = new Map<number, Nested>();
  const page = new DOMParser().parseFromString(html, "text/html");
  for (const item of page.querySelectorAll<HTMLElement>("li[data-line]")) {
    const held = [...item.children].filter((child) => child.matches("ul, ol, p:not(:first-child)"));
    if (held.length > 0) {
      details.set(Number(item.dataset.line), {
        html: held.map((list) => list.outerHTML).join(""),
        count: held.reduce((n, list) => n + list.querySelectorAll(":scope > li").length, 0),
      });
    }
  }
  read.set(html, details);
  if (read.size > 4) {
    read.delete(read.keys().next().value!);
  }
  return details;
}
