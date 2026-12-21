import { Link } from "@tanstack/react-router";
import { milestoneOf } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { ExitLabel } from "../../spec/exit";

// Read shows the record as written. What became of an item, its marks, its
// history and its results, stands in the tab each of these links opens.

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
      className="relation-exit"
    >
      <ExitLabel id={id}>{l.trace}</ExitLabel>
    </Link>
  );
}

export function ReadPlanLink({ id }: { id: string }) {
  const { params } = useSpec();
  const l = useLabels();
  return (
    <Link
      to="/specs/$month/$day/plan"
      params={params}
      search={{ m: milestoneOf(id), item: id }}
      id={`read-plan-${id}`}
      className="relation-exit"
    >
      <ExitLabel id={id}>{l.plan}</ExitLabel>
    </Link>
  );
}

export function ReadEvidenceLink({ id }: { id: string }) {
  const { params } = useSpec();
  const l = useLabels();
  return (
    <Link
      to="/specs/$month/$day/evidence"
      params={params}
      search={{ entry: id }}
      id={`read-evidence-${id}`}
      className="relation-exit"
    >
      <ExitLabel id={id}>{l.evidence}</ExitLabel>
    </Link>
  );
}

export function ReadReviewLink({ id }: { id: string }) {
  const { params } = useSpec();
  const l = useLabels();
  return (
    <Link
      to="/specs/$month/$day/review"
      params={params}
      search={id.startsWith("REV-") ? { finding: id } : { rv: id }}
      id={`read-review-${id}`}
      className="relation-exit"
    >
      <ExitLabel id={id}>{l.review}</ExitLabel>
    </Link>
  );
}
