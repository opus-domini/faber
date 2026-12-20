import type { Choice, ScopeItem } from "../../api.gen";
import { useCallback, useRef, useState } from "react";
import { linkedLines } from "./criterion-links";

type CriterionTarget = { slot: HTMLElement; lines: ReturnType<typeof linkedLines> };
type RequirementTarget = { label: HTMLElement; links: HTMLElement };
export type DeclarationTargets = {
  criteria: Map<string, CriterionTarget>;
  choices: Map<string, ChoiceTarget>;
  scope: Map<string, ScopeItem>;
  responses: Map<number, RequirementTarget>;
  requirements: Map<string, RequirementTarget>;
};

// The server marks only inspected declarations. Keep the original list items
// as line anchors and restore their content when React releases the portals.
export function useDeclarationTargets(html: string, choices: Choice[], scope: ScopeItem[]) {
  const body = useRef<HTMLDivElement>(null);
  const [mounted, setMounted] = useState<{ html: string; targets: DeclarationTargets }>();
  const bindBody = useCallback(
    (root: HTMLDivElement | null) => {
      body.current = root;
      if (
        !root ||
        !html ||
        (!choices.length &&
          !html.includes("data-criterion=") &&
          !html.includes("data-requirement="))
      ) {
        setMounted(undefined);
        return;
      }
      const targets: DeclarationTargets = {
        criteria: new Map(),
        scope: new Map(scope.map((item) => [item.id, item])),
        responses: new Map(),
        requirements: new Map(),
        choices: new Map(),
      };
      const restore: (() => void)[] = [];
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
        mountRow(item, id, targets.requirements, id, restore);
      }
      for (const choice of choices) {
        const heading = root.querySelector<HTMLElement>(`.record > h4[data-line="${choice.line}"]`);
        if (heading) restore.push(mountChoice(heading, choice, targets));
      }
      setMounted({ html, targets });
      return () => {
        body.current = null;
        for (const release of restore) release();
      };
    },
    [html, choices, scope],
  );
  return { body, bindBody, targets: mounted?.html === html ? mounted.targets : undefined };
}

// Keep Markdown nodes (including loose paragraphs and inline code) intact.
// Only the inspected prefix up to the first colon becomes a label.
function mountRow<T extends string | number>(
  item: HTMLElement,
  prefix: string,
  targets: Map<T, RequirementTarget>,
  key: T,
  restore: (() => void)[],
) {
  // A table starting on the declaration line carries the prefix in its first header cell.
  const opener = item.querySelector(
    ":scope > p:first-child, :scope > table:first-child > thead > tr:first-child > th:first-child",
  );
  const first = (opener ?? item).firstChild;
  if (!(first instanceof Text) || !first.data.startsWith(prefix)) return;
  const full = first.data;
  const original = [...item.childNodes];
  first.data = full.slice(full.indexOf(":") + 1).trimStart();
  const label = document.createElement("span");
  const prose = document.createElement("div");
  const links = document.createElement("div");
  links.className = "declaration-links";
  if (typeof key === "number") {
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
