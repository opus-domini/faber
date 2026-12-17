import { Link } from "@tanstack/react-router";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { Panel } from "../../components/panel";
import { shortRevision } from "../../domain/facts";
import { resolutions, resultsOf } from "../../domain/verdicts";
import { count, fill, useLabels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { useSpec } from "../../spec/context";
import { Action, Phase, Verdict } from "../../spec/marks";
import { Revision } from "./rows";

// Evaluations lists every evaluation with its own verdict, its revision, its
// findings and its results. Each colors its own row alone. The verdicts stand
// in one column; the revision opens the line under them, where the counts leave
// it room, so a narrow panel never cuts it to a letter.
export function Evaluations() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { evaluations } = spec.records.review;
  return (
    <Panel
      title={l.review}
      id="overview-evaluations"
      aside={count(l, "evaluations", evaluations.length)}
    >
      <ul className="@container grid grid-cols-[auto_minmax(0,1fr)] gap-x-2 divide-y divide-line">
        {evaluations.map((evaluation, i) => {
          const { tallies } = resultsOf(evaluation.results);
          return (
            <li key={evaluation.line} className="col-span-full grid grid-cols-subgrid">
              <Link
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: evaluation.line }}
                id={`overview-evaluation-${evaluation.line}`}
                className="col-span-full grid grid-cols-subgrid items-center gap-y-1 px-4 py-2.5 text-sm text-ink hover:bg-hover"
                data-evaluation={i + 1}
              >
                <span className="whitespace-nowrap text-muted">
                  {fill(l.evaluation, { n: i + 1 })}
                </span>
                <span className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1 @max-xs:col-span-full">
                  <Verdict verdict={evaluation.verdict} />
                  {i === spec.summary.latest && (
                    <span className="ml-auto font-medium text-accent">{l.latest}</span>
                  )}
                </span>
                <span className="col-span-full flex min-w-0 flex-wrap gap-x-3">
                  <Revision revision={evaluation.revision} row />
                  <b>
                    {fill(l.openCount, { n: evaluation.open.length })} ·{" "}
                    {count(l, "resolved", resolutions(evaluation))}
                  </b>
                  <span className="text-muted">
                    {tallies.map(({ status, count: n }, j) => (
                      <span key={status}>
                        {j > 0 && " · "}
                        {n}{" "}
                        <span title={fill(l.recordedValue, { value: status })}>
                          {statusLabel(l, status, n)}
                        </span>
                      </span>
                    ))}
                  </span>
                </span>
              </Link>
            </li>
          );
        })}
      </ul>
    </Panel>
  );
}

// LatestEvidence shows the latest four evidence entries, newest first, with a
// way to all of them.
export function LatestEvidence() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const events = spec.records.plan.events;
  const latest = events.slice(-4).reverse();
  return (
    <Panel title={l.latestEvidence} id="overview-evidence" aside={l.newestFirst}>
      {latest.length === 0 ? (
        <p className="px-4 py-3 text-sm text-muted">{l.noEntryYet}</p>
      ) : (
        <>
          <ul className="divide-y divide-line">
            {latest.map((event) => (
              <li key={event.line}>
                <Link
                  to="/specs/$month/$day/evidence"
                  params={params}
                  search={{ entry: event.line }}
                  id={`overview-entry-${event.line}`}
                  className="block space-y-1 px-4 py-2.5 text-ink hover:bg-hover"
                  data-entry={event.line}
                >
                  <span className="flex items-start gap-2 text-sm">
                    <span className="flex min-w-0 flex-1 flex-wrap items-center gap-x-2 gap-y-1">
                      <Action action={event.action} />
                      {event.ids.length > 0 && (
                        <code className="font-semibold whitespace-nowrap">
                          {event.ids[0]}
                          {event.ids.length > 1 && ` · ${count(l, "items", event.ids.length)}`}
                        </code>
                      )}
                      {event.phase && <Phase phase={event.phase} />}
                      {event.revision && (
                        <code className="max-w-full truncate" title={event.revision}>
                          {shortRevision(event.revision)}
                        </code>
                      )}
                    </span>
                    <code className="shrink-0 pt-0.5 text-xs text-muted">L{event.line}</code>
                  </span>
                  <span className={`text-sm text-muted ${rowText}`} data-written="">
                    <Inline text={event.text} />
                  </span>
                </Link>
              </li>
            ))}
          </ul>
          <Link
            to="/specs/$month/$day/evidence"
            params={params}
            id="overview-all-entries"
            className="flex min-h-target items-center border-t border-line px-4 font-medium text-accent"
          >
            {fill(l.allEntries, { n: events.length })}
          </Link>
        </>
      )}
    </Panel>
  );
}
