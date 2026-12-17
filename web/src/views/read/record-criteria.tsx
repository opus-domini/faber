import { Link } from "@tanstack/react-router";
import { useCallback, useRef, useState } from "react";
import { createPortal } from "react-dom";
import type { Document } from "../../api.gen";
import { Icon } from "../../components/icons";
import { locks } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { CriterionBody, CriterionTitle } from "../../spec/criterion";

// Only the inspector can identify a declaration. Keep its original list item
// as the anchor. Prose, fenced examples and unrecognized records stay intact.
export function useCriterionTargets(html: string) {
  const body = useRef<HTMLDivElement>(null);
  const [mounted, setMounted] = useState<{ html: string; slots: Map<string, HTMLElement> }>();
  const bindBody = useCallback(
    (root: HTMLDivElement | null) => {
      body.current = root;
      if (!root || !html.includes("data-criterion=")) {
        setMounted(undefined);
        return;
      }
      const slots = new Map<string, HTMLElement>();
      const restore: (() => void)[] = [];
      for (const item of root.querySelectorAll<HTMLElement>("li[data-criterion]")) {
        const slot = document.createElement("div");
        const original = [...item.childNodes];
        item.replaceChildren(slot);
        slots.set(item.dataset.criterion!, slot);
        restore.push(() => item.replaceChildren(...original));
      }
      setMounted({ html, slots });
      return () => {
        body.current = null;
        for (const release of restore) release();
      };
    },
    [html],
  );
  return { body, bindBody, targets: mounted?.html === html ? mounted.slots : undefined };
}

export function RecordCriteria({
  document,
  targets,
}: {
  document: Document;
  targets: Map<string, HTMLElement>;
}) {
  const { params, data } = useSpec();
  const l = useLabels();
  const trace = !locks(data).trace;
  return document.criteria.map((criterion) => {
    const slot = targets.get(criterion.id);
    return (
      slot &&
      createPortal(
        <div className="space-y-3 rounded-panel border border-line p-3 desk:p-4">
          <CriterionTitle
            criterion={criterion}
            action={
              trace && (
                <Link
                  to="/specs/$month/$day/trace"
                  params={params}
                  search={{ ac: criterion.id }}
                  id={`read-trace-${criterion.id}`}
                  className="inline-flex min-h-target items-center gap-1 text-sm text-accent hover:underline desk:min-h-6"
                >
                  <Icon name="waypoints" />
                  {l.trace}
                  <span className="sr-only"> {criterion.id}</span>
                </Link>
              )
            }
          />
          <CriterionBody criterion={criterion} />
        </div>,
        slot,
        criterion.id,
      )
    );
  });
}
