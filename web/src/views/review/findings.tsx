import { Link, useLocation } from "@tanstack/react-router";
import type { Finding } from "../../api.gen";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import type { Fate } from "../../domain/verdicts";
import { count, fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useReveal } from "../../navigation/place";
import { Severity } from "../../spec/marks";
import type { Chosen } from "./selection";

// Findings lists all that the evaluations found by where it stands now: what is
// open first, and then what each evaluation resolved.
export function Findings({
  chosen,
  current,
  implicit,
}: {
  chosen: Chosen;
  current: Finding;
  implicit: boolean;
}) {
  const fromList = useLocation({ select: (location) => location.state.fromList });
  useReveal(fromList ? undefined : `review-finding-${current.id}`, "center", implicit);
  return (
    <ol className="space-y-2 p-1.5" data-findings="">
      {chosen.fates.map((fate) => (
        <li key={`${fate.state}-${fate.evaluation}`} data-fate={fate.evaluation ?? fate.state}>
          <h4
            className={`flex min-h-8 items-center px-2.5 text-xs font-semibold ${fate.evaluation ? "text-muted" : "text-ink"}`}
          >
            <span>
              <FateLabel fate={fate} />
            </span>
          </h4>
          <ul className="space-y-0.5">
            {fate.findings.map((finding) => (
              <li key={finding.id}>
                <Row
                  chosen={chosen}
                  finding={finding}
                  chosenAs={finding === current ? (implicit ? "first" : "") : undefined}
                />
              </li>
            ))}
          </ul>
        </li>
      ))}
    </ol>
  );
}

// FateLabel says how many findings share one fate, and where they got it.
export function FateLabel({ fate: { state, evaluation, findings } }: { fate: Fate }) {
  const l = useLabels();
  const n = findings.length;
  if (state === "open") return fill(l.openCount, { n });
  if (state === "repaired") return fill(l.repairWaits, { n });
  return (
    <Phrase
      label={count(l, "resolvedIn", n)}
      values={{ id: <code translate="no">{evaluation}</code> }}
    />
  );
}

// Row is a finding in the list: its ID over its severity, and its whole title.
// A resolved one steps back.
function Row({
  chosen: { params },
  finding,
  chosenAs,
}: {
  chosen: Chosen;
  finding: Finding;
  chosenAs: "" | "first" | undefined;
}) {
  const past = finding.word === "Resolved";
  return (
    <Link
      to="/specs/$month/$day/review"
      params={params}
      search={{ finding: finding.id }}
      state={{ fromList: true }}
      resetScroll={false}
      id={`review-finding-${finding.id}`}
      className={`grid min-h-target grid-cols-1 items-baseline gap-x-2.5 gap-y-0.5 rounded-control px-2.5 py-2 text-sm hover:bg-hover @min-[22rem]:grid-cols-[4.25rem_minmax(0,1fr)] ${past ? "text-muted" : "text-ink"}`}
      data-chosen={chosenAs}
      data-finding={finding.id}
      data-past={past ? "" : undefined}
    >
      <span className="flex gap-x-2.5 text-xs/5 @min-[22rem]:flex-col [&>span]:leading-5">
        <code className="font-semibold" translate="no">
          {finding.id}
        </code>
        <Severity finding={finding} size="sm" />
      </span>
      <span className={`min-w-0 font-medium ${rowText}`} data-written="">
        <Inline text={finding.title} />
      </span>
    </Link>
  );
}
