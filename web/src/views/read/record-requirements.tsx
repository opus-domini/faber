import { Fragment } from "react";
import { createPortal } from "react-dom";
import type { Criterion } from "../../api.gen";
import { milestoneOf } from "../../domain/facts";
import { useSpec } from "../../spec/context";
import { responseState } from "../../spec/impact";
import { DeclarationPill } from "../../spec/marks";
import { useLabels } from "../../i18n/labels";
import { ReadPlanLink, ReadTraceLink } from "./read-exits";
import { RiskResponses } from "./record-scope";
import { DeclarationSource, planItem } from "./related-link";
import { RelationGroups, choiceRelationsOf, scopeRelationsOf } from "./relations";
import type { DeclarationTargets } from "./use-declaration-targets";

type Preview = ((id: string) => void) | undefined;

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
  const {
    data: { records },
  } = useSpec();
  const requirements = records.requirements;
  return [...targets.requirements].map(([id, target]) => {
    const scope = targets.scope.get(id);
    const impact = requirements.impacts.find((impact) => impact.id === id);
    const task = planItem(records, id);
    const declaration = scope ?? impact ?? task;
    const state = impact && responseState(l, requirements, id);
    return (
      <Fragment key={id}>
        {createPortal(
          declaration ? <DeclarationSource item={declaration} /> : <DeclarationPill id={id} />,
          target.label,
        )}
        {createPortal(
          <>
            {!declaration && !related.has(id) && (
              <span className="text-sm text-muted">{l.noLinkedAC}</span>
            )}
            <RelationGroups
              origin={id}
              preview={preview}
              links={[
                ...(related.get(id) ?? []).map(
                  (criterion) => ({ id: criterion.id, label: "coveredByCriterion" }) as const,
                ),
                ...(impact?.sources ?? []).map((id) => ({ id, label: "impactSource" }) as const),
                ...(task?.criteria ?? []).map((id) => ({ id, label: "validates" }) as const),
                ...(task?.impacts ?? []).map((id) => ({ id, label: "impactAddresses" }) as const),
                ...scopeRelationsOf(records, id),
                ...choiceRelationsOf(records, id),
              ]}
            />
            {state && (
              <span className="text-sm text-muted" data-response-state={requirements.impact_plan}>
                {state}
              </span>
            )}
            {impact && <ReadTraceLink id={id} />}
            {/* The head of a milestone leads there for all its items. */}
            {task && !targets.plan.milestones.has(milestoneOf(id)) && <ReadPlanLink id={id} />}
          </>,
          target.links,
        )}
        <RiskResponses item={scope} targets={targets} preview={preview} />
      </Fragment>
    );
  });
}
