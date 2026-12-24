import { Link, useLocation } from "@tanstack/react-router";
import type { Finding } from "../../api.gen";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { Heading } from "../../components/panel";
import { useLabels } from "../../i18n/labels";
import { useReveal } from "../../navigation/place";
import { FindingPill, Severity } from "../../spec/marks";
import type { Chosen } from "./selection";

// Findings lists what the evaluation raised, what it left open from before and
// what it resolved. The detail of the chosen one stands beside them, and one
// chosen by a link of another view is brought into sight. One the view opens by
// itself leaves the page at the verdict.
export function Findings({ chosen, opened }: { chosen: Chosen; opened: string | undefined }) {
  const l = useLabels();
  const { groups, rows } = chosen;
  const fromList = useLocation({ select: (location) => location.state.fromList });
  useReveal(chosen.finding && !fromList ? `review-finding-${chosen.finding}` : undefined, "center");
  const parts = [
    { name: "raised", title: l.newHere, findings: groups.raised },
    { name: "kept", title: l.stillOpen, findings: groups.kept },
    { name: "resolved", title: l.resolvedAtThis, findings: groups.resolved },
  ];
  return (
    <section aria-labelledby="review-findings" className="space-y-2" data-findings="">
      <Heading id="review-findings" title={l.findingsTitle} />
      {rows.length === 0 && <p className="text-sm text-muted">{l.nothingOpen}</p>}
      {parts
        .filter(({ findings }) => findings.length > 0)
        .map(({ name, title, findings }) => (
          <div key={name} data-group={name}>
            <h5 id={`review-${name}`} className="text-sm text-muted">
              {title} <span className="tabular-nums">{findings.length}</span>
            </h5>
            <ul aria-labelledby={`review-${name}`} className="-mx-2.5 mt-1 space-y-0.5">
              {findings.map((finding) => (
                <FindingRow key={finding.id} chosen={chosen} opened={opened} finding={finding} />
              ))}
            </ul>
          </div>
        ))}
    </section>
  );
}

function FindingRow({
  chosen,
  opened,
  finding,
}: {
  chosen: Chosen;
  opened: string | undefined;
  finding: Finding;
}) {
  const { id, title } = finding;
  // The row whose detail the view opened by itself is told from a chosen one.
  const mark = chosen.finding ? "" : "first";
  return (
    <li>
      <Link
        to="/specs/$month/$day/review"
        params={chosen.params}
        search={{ rv: chosen.evaluation.id, finding: id }}
        state={{ fromList: true }}
        resetScroll={false}
        id={`review-finding-${id}`}
        className="grid min-h-target grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 rounded-control px-2.5 py-1.5 text-ink hover:bg-hover @md:grid-cols-[4.5rem_minmax(0,1fr)_auto]"
        data-chosen={opened === id ? mark : undefined}
        data-finding={id}
      >
        <span className="flex">
          <FindingPill finding={finding} size="sm" />
        </span>
        <span className={`${rowText} @max-md:order-last @max-md:col-span-full`} data-written="">
          <Inline text={title} />
        </span>
        <Severity finding={finding} />
      </Link>
    </li>
  );
}
