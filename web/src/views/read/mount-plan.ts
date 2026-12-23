import type { Boundary, Document, Milestone } from "../../api.gen";
import { mountFacts, strategyFields, type FactTargets } from "./mount-facts";
import { blockAt, rowParts, type RowTarget } from "./mount-row";

// The places a plan gives to React: the branch, and the head of each milestone.
export type PlanTargets = {
  branch: FactTargets | undefined;
  milestones: Map<string, RowTarget>;
};

type Restore = (() => void)[];

export const noPlan = (): PlanTargets => ({ branch: undefined, milestones: new Map() });

export function mountPlan(
  root: HTMLElement,
  { branch, boundaries, milestones }: Document,
  restore: Restore,
): PlanTargets {
  const targets = noPlan();
  if (branch) {
    const item = blockAt(root, "ul > li", branch.line);
    targets.branch = mountFacts(item?.parentElement, strategyFields, restore);
  }
  mountBoundaries(root, boundaries, restore);
  for (const milestone of milestones) mountMilestone(root, milestone, targets, restore);
  return targets;
}

// labelled splits an item into the nodes of its label and those of its text.
function labelled(item: Element): [Node[], Node[]] {
  const line = item.querySelector(":scope > p:first-child") ?? item;
  const [label, ...text] = line.cloneNode(true).childNodes;
  return [[...(label?.childNodes ?? [])], text];
}

// The boundaries become two columns, the part and its role. The list of the
// record waits aside, and comes back as it was.
function mountBoundaries(root: HTMLElement, boundaries: Boundary[], restore: Restore) {
  const lists = new Set(
    boundaries.flatMap(({ line }) => blockAt(root, "ul > li", line)?.parentElement ?? []),
  );
  for (const list of lists) {
    const parts = document.createElement("dl");
    parts.dataset.parts = "";
    for (const item of list.children) {
      const [name, role] = labelled(item);
      const [dash] = role;
      if (dash instanceof Text) dash.data = dash.data.replace(/^\s*—\s*/, "");
      const row = document.createElement("div");
      row.dataset.line = item.getAttribute("data-line") ?? "";
      const term = document.createElement("dt");
      const text = document.createElement("dd");
      term.append(...name);
      text.append(...role);
      row.append(term, text);
      parts.append(row);
    }
    list.replaceWith(parts);
    restore.push(() => parts.replaceWith(list));
  }
}

// A milestone keeps its title, and under it what it delivers. The ID stands
// beside them, so the names of its groups do not repeat it.
function mountMilestone(
  root: HTMLElement,
  { id, line, delivers }: Milestone,
  { milestones }: PlanTargets,
  restore: Restore,
) {
  const heading = blockAt(root, "h3", line);
  if (!heading || !shorten(heading, `${id}: `, restore)) return;
  const head = document.createElement("header");
  const { label, prose, links } = rowParts();
  head.dataset.milestone = id;
  heading.before(head);
  prose.append(heading);
  head.append(label, prose, links);
  restore.push(() => head.replaceWith(heading));
  const item = delivers && blockAt(root, "ul > li", delivers.line);
  const list = item?.parentElement;
  if (item && list) {
    const text = document.createElement("p");
    text.dataset.line = String(delivers.line);
    text.append(...labelled(item)[1]);
    prose.append(text);
    item.remove();
    const emptied = !list.children.length;
    if (emptied) list.remove();
    restore.push(() => {
      if (emptied) head.after(list);
      list.prepend(item);
    });
  }
  for (const group of root.querySelectorAll<HTMLElement>(".record > h4")) {
    const name = group.textContent;
    if (!shorten(group, `${id} `, restore)) continue;
    group.dataset.group = id;
    group.setAttribute("aria-label", name);
    restore.push(() => {
      delete group.dataset.group;
      group.removeAttribute("aria-label");
    });
  }
  milestones.set(id, { label, links });
}

function shorten(heading: HTMLElement, prefix: string, restore: Restore): boolean {
  const first = heading.firstChild;
  if (!(first instanceof Text) || !first.data.startsWith(prefix)) return false;
  const full = first.data;
  first.data = full.slice(prefix.length);
  restore.push(() => {
    first.data = full;
  });
  return true;
}
