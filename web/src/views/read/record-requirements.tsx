import { Fragment } from "react";
import { createPortal } from "react-dom";
import type { Criterion } from "../../api.gen";
import { DeclarationPill } from "../../spec/marks";
import { useLabels } from "../../i18n/labels";
import { ChoiceBacklinks } from "./record-choices";
import { ScopeLinks, RiskResponses } from "./record-scope";
import { DeclarationSource, RelatedLink } from "./related-link";
import type { DeclarationTargets } from "./use-declaration-targets";

type Preview = (id: string) => void;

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
      {createPortal(
        targets.scope.has(id) ? (
          <DeclarationSource item={targets.scope.get(id)!} />
        ) : (
          <DeclarationPill id={id} />
        ),
        target.label,
      )}
      {createPortal(
        <>
          {related.get(id)?.map((criterion) => (
            <RelatedLink
              key={criterion.id}
              id={`read-${id}-to-${criterion.id}`}
              relation={l.coveredByCriterion}
              target={{
                record: "requirements",
                id: criterion.id,
                title: criterion.text,
                line: criterion.line,
              }}
              preview={preview}
            />
          )) ??
            (!targets.scope.has(id) && <span className="text-sm text-muted">{l.noLinkedAC}</span>)}
          <ScopeLinks id={id} />
          <ChoiceBacklinks id={id} />
        </>,
        target.links,
      )}
      <RiskResponses item={targets.scope.get(id)} targets={targets} preview={preview} />
    </Fragment>
  ));
}
