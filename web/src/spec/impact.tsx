import type { Document, Impact } from "../api.gen";
import { Inline } from "../components/inline";
import type { Labels } from "../i18n/labels";

export function ImpactText({ impact }: { impact: Impact }) {
  return (
    <span data-written="">
      {impact.area && (
        <>
          <strong>
            <Inline text={impact.area} />
          </strong>{" "}
          —{" "}
        </>
      )}
      <Inline text={impact.text} />
    </span>
  );
}

// Only the inspector can establish that a complete plan has no response.
// Execution may withhold progress independently of these relationships.
export function responseState(l: Labels, requirements: Document, id: string) {
  switch (requirements.impact_plan) {
    case "complete":
      return requirements.scope_links[id]?.some((link) => link.relation === "Addressed by")
        ? undefined
        : l.impactNoResponse;
    case "missing":
      return l.impactMissingPlan;
    case "partial":
      return l.impactPartialPlan;
    case "invalid":
      return l.impactInvalidPlan;
    default:
      return l.impactUnreadablePlan;
  }
}
