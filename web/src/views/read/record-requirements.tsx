import { Fragment } from "react";
import { createPortal } from "react-dom";
import type { Criterion } from "../../api.gen";
import { Pill } from "../../components/pill";
import { useLabels } from "../../i18n/labels";
import { ChoiceBacklinks } from "./record-choices";
import { RelatedLink } from "./related-link";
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
        <>
          {related.get(id)?.map((criterion) => (
            <RelatedLink
              key={criterion.id}
              origin={id}
              target={{
                record: "requirements",
                id: criterion.id,
                title: criterion.text,
                line: criterion.line,
              }}
              preview={preview}
            />
          )) ?? <span className="text-sm text-muted">{l.noLinkedAC}</span>}
          <ChoiceBacklinks id={id} />
        </>,
        target.links,
      )}
    </Fragment>
  ));
}
