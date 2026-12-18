import { useCallback, useRef, useState } from "react";
import { linkedLines } from "./criterion-links";

type CriterionTarget = { slot: HTMLElement; lines: ReturnType<typeof linkedLines> };
type RequirementTarget = { label: HTMLElement; links: HTMLElement };
export type DeclarationTargets = {
  criteria: Map<string, CriterionTarget>;
  requirements: Map<string, RequirementTarget>;
};

// The server marks only inspected declarations. Keep the original list items
// as line anchors and restore their content when React releases the portals.
export function useDeclarationTargets(html: string) {
  const body = useRef<HTMLDivElement>(null);
  const [mounted, setMounted] = useState<{ html: string; targets: DeclarationTargets }>();
  const bindBody = useCallback(
    (root: HTMLDivElement | null) => {
      body.current = root;
      if (!root || !html.includes("data-criterion=")) {
        setMounted(undefined);
        return;
      }
      const targets: DeclarationTargets = { criteria: new Map(), requirements: new Map() };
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
      setMounted({ html, targets });
      return () => {
        body.current = null;
        for (const release of restore) release();
      };
    },
    [html],
  );
  return { body, bindBody, targets: mounted?.html === html ? mounted.targets : undefined };
}
