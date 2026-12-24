import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Inline } from "../../components/inline";
import { isItem } from "../../domain/entries";
import { milestoneOf } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";

// PlanLink leads from an entry to an item or a milestone it names.
export function PlanLink({
  id,
  origin,
  className,
  children,
}: {
  id: string;
  // The start of the DOM ID of the link.
  origin: string;
  className: string;
  children: ReactNode;
}) {
  const { params } = useSpec();
  return (
    <Link
      to="/specs/$month/$day/plan"
      params={params}
      search={{ m: milestoneOf(id), ...(isItem(id) && { item: id }) }}
      id={`${origin}-${id}`}
      className={className}
    >
      {children}
    </Link>
  );
}

// useMilestoneTitle gives the title of a milestone as the plan writes it, or
// the label of the final checks.
export function useMilestoneTitle(): (group: string) => string | { label: string } {
  const l = useLabels();
  const { milestones } = useSpec().data.records.plan;
  return (group) =>
    group === "FINAL"
      ? { label: l.finalChecks }
      : (milestones.find(({ id }) => id === group)?.text ?? "");
}

// Milestone is the one milestone that a part of an entry is about, beside the
// title of the part.
export function Milestone({ group, origin }: { group: string; origin: string }) {
  const title = useMilestoneTitle()(group);
  return (
    <PlanLink
      id={group}
      origin={origin}
      className="group inline-flex max-w-full items-baseline gap-x-2 py-3 text-muted desk:py-0"
    >
      {typeof title === "string" && (
        <code className="text-xs font-semibold" translate="no">
          {group}
        </code>
      )}
      <span
        className="min-w-0 break-words group-hover:underline"
        data-written={typeof title === "string" ? "" : undefined}
      >
        {typeof title === "string" ? <Inline text={title} /> : title.label}
      </span>
    </PlanLink>
  );
}
