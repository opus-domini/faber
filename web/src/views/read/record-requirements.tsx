import { Link } from "@tanstack/react-router";
import { Fragment } from "react";
import { createPortal } from "react-dom";
import type { Criterion } from "../../api.gen";
import { Icon } from "../../components/icons";
import { useSpec } from "../../spec/context";
import { responseState } from "../../spec/impact";
import { DeclarationPill } from "../../spec/marks";
import { useLabels } from "../../i18n/labels";
import { ChoiceBacklinks, LinkGroups } from "./record-choices";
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
  const {
    data: { records },
  } = useSpec();
  const requirements = records.requirements;
  return [...targets.requirements].map(([id, target]) => {
    const scope = targets.scope.get(id);
    const impact = requirements.impacts.find((impact) => impact.id === id);
    const task = records.plan.items.find((item) => item.id === id);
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
              (!declaration && <span className="text-sm text-muted">{l.noLinkedAC}</span>)}
            {impact && (
              <LinkGroups
                origin={id}
                links={impact.sources.map((id) => ({ id, label: "impactSource" }))}
              />
            )}
            {task && (
              <LinkGroups
                origin={id}
                links={task.impacts.map((id) => ({ id, label: "impactAddresses" }))}
              />
            )}
            <ScopeLinks id={id} />
            <ChoiceBacklinks id={id} />
            {state && (
              <span
                className="text-right text-sm text-muted"
                data-response-state={requirements.impact_plan}
              >
                {state}
              </span>
            )}
            {impact && <ReadTraceLink id={id} />}
          </>,
          target.links,
        )}
        <RiskResponses item={scope} targets={targets} preview={preview} />
      </Fragment>
    );
  });
}

export function ReadTraceLink({ id }: { id: string }) {
  const { params } = useSpec();
  const l = useLabels();
  return (
    <Link
      to="/specs/$month/$day/trace"
      params={params}
      search={id.startsWith("IMP-") ? { impact: id } : { ac: id }}
      id={`read-trace-${id}`}
      title={l.trace}
      className="font-medium text-accent"
    >
      <span>
        {l.trace}
        <span className="sr-only"> {id}</span>
      </span>
      <Icon name="waypoints" />
    </Link>
  );
}
