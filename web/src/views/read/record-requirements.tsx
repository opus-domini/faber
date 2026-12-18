import { Link } from "@tanstack/react-router";
import { Fragment, useState } from "react";
import { createPortal } from "react-dom";
import type { Criterion } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Pill } from "../../components/pill";
import { count, useLabels } from "../../i18n/labels";
import { isPlainClick } from "../../navigation/place";
import type { DeclarationTargets } from "./use-declaration-targets";

type Preview = (id: string) => void;

export function DeclarationPill({ id }: { id: string }) {
  return (
    <Pill tone={id.startsWith("NFR-") ? "context" : "accent"}>
      <code translate="no">{id}</code>
    </Pill>
  );
}

export function RecordRequirements({
  criteria,
  targets,
  preview,
}: {
  criteria: Criterion[];
  targets: DeclarationTargets;
  preview: Preview;
}) {
  const related = new Map<string, Criterion[]>();
  for (const criterion of criteria) {
    for (const id of criterion.requirements) {
      const links = related.get(id) ?? [];
      links.push(criterion);
      related.set(id, links);
    }
  }
  return [...targets.requirements].map(([id, target]) => (
    <Fragment key={id}>
      {createPortal(<DeclarationPill id={id} />, target.label)}
      {createPortal(
        <LinkedCriteria id={id} criteria={related.get(id) ?? []} preview={preview} />,
        target.links,
      )}
    </Fragment>
  ));
}

function LinkedCriteria({
  id,
  criteria,
  preview,
}: {
  id: string;
  criteria: Criterion[];
  preview: Preview;
}) {
  const l = useLabels();
  const [expanded, setExpanded] = useState(false);
  const list = `read-criteria-${id}`;
  function link(c: Criterion, withTitle: boolean) {
    return (
      <Link
        key={c.id}
        from="/specs/$month/$day/read/$record"
        search={{ line: c.line }}
        id={`read-${id}-to-${c.id}`}
        aria-haspopup="dialog"
        aria-label={`${c.id} · ${c.text}`}
        title={c.text}
        onClick={(event) => {
          if (!isPlainClick(event)) return;
          event.preventDefault();
          preview(c.id);
        }}
        className="flex min-h-target items-center gap-2 rounded-control px-1 text-left text-sm text-accent hover:bg-hover desk:min-h-7"
      >
        <span className="font-mono font-semibold" translate="no">
          {c.id}
        </span>
        {withTitle && (
          <span className="min-w-0 flex-1 text-ink" data-written="">
            <Inline text={c.text} />
          </span>
        )}
        <Icon name="arrow-up-right" />
      </Link>
    );
  }
  return (
    <>
      <div data-requirement-links="" className="flex min-h-7 items-center justify-end text-sm">
        {criteria.length === 0 && <span className="text-muted">{l.noLinkedAC}</span>}
        {criteria.length === 1 && link(criteria[0]!, false)}
        {criteria.length > 1 && (
          <button
            type="button"
            aria-expanded={expanded}
            aria-controls={list}
            className="group flex min-h-target cursor-pointer items-center gap-1.5 rounded-control px-1 text-accent hover:bg-hover desk:min-h-7"
            onClick={() => setExpanded(!expanded)}
          >
            <Icon name="link" />
            {count(l, "criteria", criteria.length)}
            <span className="group-aria-expanded:rotate-180">
              <Icon name="chevron-down" />
            </span>
          </button>
        )}
      </div>
      {criteria.length > 1 && (
        <div
          id={list}
          hidden={!expanded}
          data-linked-criteria=""
          className="divide-y divide-line rounded-control bg-sunk px-2 py-1"
        >
          {expanded && criteria.map((c) => link(c, true))}
        </div>
      )}
    </>
  );
}
