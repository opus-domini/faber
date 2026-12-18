import type { Choice } from "../../api.gen";
import { useCallback, useRef, useState } from "react";
import { linkedLines } from "./criterion-links";

type CriterionTarget = { slot: HTMLElement; lines: ReturnType<typeof linkedLines> };
type RequirementTarget = { label: HTMLElement; links: HTMLElement };
export type DeclarationTargets = {
  criteria: Map<string, CriterionTarget>;
  choices: Map<string, ChoiceTarget>;
  requirements: Map<string, RequirementTarget>;
};

// The server marks only inspected declarations. Keep the original list items
// as line anchors and restore their content when React releases the portals.
export function useDeclarationTargets(html: string, choices: Choice[]) {
  const body = useRef<HTMLDivElement>(null);
  const [mounted, setMounted] = useState<{ html: string; targets: DeclarationTargets }>();
  const bindBody = useCallback(
    (root: HTMLDivElement | null) => {
      body.current = root;
      if (!root || !html || (!choices.length && !html.includes("data-criterion="))) {
        setMounted(undefined);
        return;
      }
      const targets: DeclarationTargets = {
        criteria: new Map(),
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
        // A loose list wraps its first line in a paragraph. Move the original
        // nodes intact so tables, links, code and later paragraphs still work.
        const first = (item.querySelector(":scope > p:first-child") ?? item).firstChild;
        if (!(first instanceof Text) || !first.data.startsWith(id + ":")) continue;
        const full = first.data;
        first.data = full.slice(id.length + 1).trimStart();
        const label = document.createElement("span");
        const prose = document.createElement("div");
        const links = document.createElement("div");
        prose.dataset.requirementBody = "";
        links.dataset.requirementLinks = "";
        links.className = "declaration-links";
        prose.append(...item.childNodes);
        item.replaceChildren(label, prose, links);
        targets.requirements.set(id, { label, links });
        restore.push(() => {
          first.data = full;
          item.replaceChildren(...prose.childNodes);
        });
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
    [html, choices],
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
