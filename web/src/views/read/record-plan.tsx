import { Fragment } from "react";
import { createPortal } from "react-dom";
import type { Document } from "../../api.gen";
import { ReadPlanLink } from "./read-exits";
import { RecordFacts } from "./record-facts";
import { DeclarationSource } from "./related-link";
import type { DeclarationTargets } from "./use-declaration-targets";

// RecordPlan names the branch of a plan, and gives each milestone its ID and
// the one link to its progress.
export function RecordPlan({
  document,
  targets: { plan },
}: {
  document: Document;
  targets: DeclarationTargets;
}) {
  return (
    <>
      {plan.branch && <RecordFacts targets={plan.branch} />}
      {document.milestones.map((milestone) => {
        const place = plan.milestones.get(milestone.id);
        return (
          place && (
            <Fragment key={milestone.id}>
              {createPortal(<DeclarationSource item={milestone} />, place.label)}
              {createPortal(<ReadPlanLink id={milestone.id} />, place.links)}
            </Fragment>
          )
        );
      })}
    </>
  );
}
