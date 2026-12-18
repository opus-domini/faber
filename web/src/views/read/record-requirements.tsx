import { Link } from "@tanstack/react-router";
import { Fragment, useRef } from "react";
import { createPortal } from "react-dom";
import type { Criterion } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Pill } from "../../components/pill";
import { useLabels } from "../../i18n/labels";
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
  const l = useLabels();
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
        related
          .get(id)
          ?.map((criterion) => (
            <CriterionLink
              key={criterion.id}
              requirement={id}
              criterion={criterion}
              preview={preview}
            />
          )) ?? <span className="text-sm text-muted">{l.noLinkedAC}</span>,
        target.links,
      )}
    </Fragment>
  ));
}

function CriterionLink({
  requirement,
  criterion,
  preview,
}: {
  requirement: string;
  criterion: Criterion;
  preview: Preview;
}) {
  const id = `read-${requirement}-to-${criterion.id}`;
  const title = useRef<HTMLSpanElement>(null);
  const show = (source: HTMLAnchorElement) => title.current?.showPopover({ source });
  const hide = () => title.current?.hidePopover();

  return (
    <span className="flex" onPointerLeave={hide}>
      <Link
        from="/specs/$month/$day/read/$record"
        search={{ line: criterion.line }}
        id={id}
        aria-haspopup="dialog"
        aria-describedby={`${id}-title`}
        onPointerEnter={(event) => {
          if (event.pointerType !== "touch") show(event.currentTarget);
        }}
        onFocus={(event) => {
          if (event.currentTarget.matches(":focus-visible")) show(event.currentTarget);
        }}
        onBlur={hide}
        onClick={(event) => {
          if (!isPlainClick(event)) return;
          event.preventDefault();
          hide();
          preview(criterion.id);
        }}
        className="text-accent"
      >
        <span className="font-mono font-semibold" translate="no">
          {criterion.id}
        </span>
        <Icon name="arrow-up-right" />
      </Link>
      <span ref={title} id={`${id}-title`} role="tooltip" popover="hint" className="criterion-hint">
        <span data-written="">
          <Inline text={criterion.text} />
        </span>
      </span>
    </span>
  );
}
