import type { Choice, Document, Item, ScopeItem } from "../../api.gen";
import { useCallback, useRef, useState } from "react";
import { linkedLines } from "./criterion-links";
import { mountFacts, recordFields, type FactTargets } from "./mount-facts";
import { mountRow, type RowTarget } from "./mount-row";
import { mountPlan, noPlan, type PlanTargets } from "./mount-plan";
import { mountExecution, noExecution, type ExecutionTargets } from "./mount-execution";
import { mountReview, noReview, type ReviewTargets } from "./mount-review";
import { mountResearch, noResearch, type ResearchTargets } from "./mount-research";

type CriterionTarget = { slot: HTMLElement; lines: ReturnType<typeof linkedLines> };
export type DeclarationTargets = {
  facts: FactTargets | undefined;
  criteria: Map<string, CriterionTarget>;
  choices: Map<string, ChoiceTarget>;
  scope: Map<string, ScopeItem>;
  responses: Map<number, RowTarget>;
  requirements: Map<string, RowTarget>;
  plan: PlanTargets;
  execution: ExecutionTargets;
  review: ReviewTargets;
  research: ResearchTargets;
};

// The server marks only inspected declarations. Keep the original list items
// as line anchors and restore their content when React releases the portals.
// The items are those whose marks the record holds.
export function useDeclarationTargets(record: Document, items: Item[], source: boolean) {
  const { choices, scope } = record;
  const html = source ? "" : record.html;
  const body = useRef<HTMLDivElement>(null);
  const [mounted, setMounted] = useState<{ html: string; targets: DeclarationTargets }>();
  const bindBody = useCallback(
    (root: HTMLDivElement | null) => {
      body.current = root;
      if (!root || !html || record.state === "unrecognized") {
        setMounted(undefined);
        return;
      }
      const restore: (() => void)[] = [];
      const targets: DeclarationTargets = {
        facts: mountFacts(root.querySelector(".record > h1 + ul"), recordFields, restore),
        criteria: new Map(),
        scope: new Map(scope.map((item) => [item.id, item])),
        responses: new Map(),
        requirements: new Map(),
        choices: new Map(),
        plan: noPlan(),
        execution: noExecution(),
        review: noReview(),
        research: noResearch(),
      };
      for (const item of root.querySelectorAll<HTMLElement>("li[data-criterion]")) {
        const slot = document.createElement("div");
        const original = [...item.childNodes];
        const lines = linkedLines(item);
        item.replaceChildren(slot);
        targets.criteria.set(item.dataset.criterion!, { slot, lines });
        restore.push(() => item.replaceChildren(...original));
      }
      for (const item of root.querySelectorAll<HTMLElement>("li[data-requirement]")) {
        const id = item.dataset.requirement!;
        const risk = targets.scope.get(id);
        if (risk) {
          for (const response of risk.responses) {
            const row = item.querySelector<HTMLElement>(
              `:scope > ul > li[data-line="${response.line}"]`,
            );
            if (row) mountRow(row, response.kind, targets.responses, response.line, restore);
          }
        }
        const rows = record.kind === "research" ? targets.research.rows : targets.requirements;
        mountRow(item, id, rows, id, restore);
      }
      for (const choice of choices) {
        const heading = root.querySelector<HTMLElement>(`.record > h4[data-line="${choice.line}"]`);
        if (heading) restore.push(mountChoice(heading, choice, targets));
      }
      targets.plan = mountPlan(root, record, restore);
      targets.execution = mountExecution(root, record, items, restore);
      targets.review = mountReview(root, record, restore);
      targets.research = mountResearch(root, record, targets.research.rows, restore);
      setMounted({ html, targets });
      return () => {
        body.current = null;
        // What was changed last is given back first.
        for (const release of restore.reverse()) release();
      };
    },
    [html, record, choices, scope, items],
  );
  return { body, bindBody, targets: mounted?.html === html ? mounted.targets : undefined };
}

type ChoiceTarget = {
  label: HTMLElement;
  head: HTMLElement;
  links: HTMLElement;
  fields: Map<string, HTMLElement>;
};

// Keep rich Markdown, including tables, nested lists and inert code, in the DOM.
// Only the title and metadata list are replaced by the inspected facts.
function mountChoice(heading: HTMLElement, choice: Choice, targets: DeclarationTargets) {
  const row = document.createElement("article");
  row.dataset.choice = choice.id;
  row.dataset.line = String(choice.line);
  row.setAttribute("aria-labelledby", `choice-${choice.id}`);
  const head = document.createElement("header");
  const label = document.createElement("div");
  const links = document.createElement("div");
  links.className = "declaration-links";
  const prose = document.createElement("div");
  prose.dataset.choiceBody = "";
  prose.append(head);
  row.append(label, prose, links);
  const fields = new Map<string, HTMLElement>();
  const original = [heading];
  heading.before(row);
  for (
    let element = heading.nextElementSibling;
    element instanceof HTMLElement;
    element = element.nextElementSibling
  ) {
    const line = Number(element.dataset.line);
    if (choice.end && line >= choice.end) break;
    original.push(element);
  }
  const restored = new Map<Element, Node[]>();
  for (const block of original) {
    if (block === heading || (Number(block.dataset.line) < choice.body && block.matches("p,ul"))) {
      block.remove();
      continue;
    }
    const field = block.querySelector<HTMLElement>(":scope > strong:first-child");
    if (
      field &&
      Object.hasOwn(choice.fields, field.textContent) &&
      !fields.has(field.textContent)
    ) {
      const key = field.textContent;
      const slot = document.createElement("span");
      fields.set(key, slot);
      restored.set(field, [...field.childNodes]);
      field.replaceChildren(slot);
      block.dataset.choiceField = key;
    }
    prose.append(block);
  }
  targets.choices.set(choice.id, { label, head, links, fields });
  return () => {
    for (const [field, children] of restored) {
      field.replaceChildren(...children);
      field.parentElement!.removeAttribute("data-choice-field");
    }
    row.replaceWith(...original);
  };
}
