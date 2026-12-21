import { Link, useLocation } from "@tanstack/react-router";
import { useEffect, type ReactNode } from "react";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { Heading, Panel } from "../../components/panel";
import { findingStory, raisedIn, type FindingAt } from "../../domain/verdicts";
import { count, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useNavigation, useReveal } from "../../navigation/place";
import { DeclarationPill, Severity, Status } from "../../spec/marks";
import type { Chosen } from "./selection";

// Findings lists the findings of the evaluation in two groups, those open at
// it and those it resolved. The detail of the chosen one stands beside them,
// and one chosen by a link of another view is brought into sight. One the view
// opens by itself leaves the page at the verdict.
export function Findings({ chosen, opened }: { chosen: Chosen; opened: string | undefined }) {
  const l = useLabels();
  const { open, resolved, index, evaluations } = chosen;
  const later = index < evaluations.length - 1;
  const fromList = useLocation({ select: (location) => location.state.fromList });
  useReveal(chosen.finding && !fromList ? `review-finding-${chosen.finding}` : undefined, "center");
  return (
    <>
      <Group
        chosen={chosen}
        opened={opened}
        id="review-open"
        title={l.openAtThis}
        rows={open}
        none={l.noOpenFinding}
        fate={(row) => <Later chosen={chosen} row={row} later={later} />}
      />
      <Group
        chosen={chosen}
        opened={opened}
        id="review-resolved"
        title={l.resolvedAtThis}
        rows={resolved}
        none={l.noResolution}
        fate={(row) => row.decision && <Status token={row.decision.status} ground={false} />}
      />
    </>
  );
}

// Later says what became of a finding open at the evaluation: its resolution
// or else the last decision a later evaluation wrote. At the last evaluation
// it gives the decision this one wrote, which kept the finding open, or says
// that the evaluation raised it.
function Later({ chosen, row, later }: { chosen: Chosen; row: FindingAt; later: boolean }) {
  const l = useLabels();
  if (!later) {
    if (row.decision) return <Status token={row.decision.status} ground={false} />;
    return raisedIn(chosen.spec, row.id)?.evaluation === chosen.evaluation ? l.newHere : null;
  }
  if (!row.after) return l.noLaterDecision;
  return (
    <Phrase
      label={l.decidedIn}
      values={{
        status: <Status token={row.after.decision.status} ground={false} />,
        id: <code translate="no">{chosen.evaluations[row.after.number - 1]!.id}</code>,
      }}
    />
  );
}

// chosenAs marks the row whose detail stands beside the list, and tells one
// that the view opened by itself.
function chosenAs(chosen: Chosen, opened: string | undefined, id: string) {
  return opened !== id ? undefined : chosen.finding ? "" : "first";
}

function Group({
  chosen,
  opened,
  id,
  title,
  rows,
  none,
  fate,
}: {
  chosen: Chosen;
  opened: string | undefined;
  id: string;
  title: string;
  rows: FindingAt[];
  none: string;
  fate: (row: FindingAt) => ReactNode;
}) {
  const l = useLabels();
  return (
    <section aria-labelledby={id} className="space-y-2" data-group={id}>
      <Heading
        id={id}
        title={title}
        aside={<span data-group-count="">{count(l, "findings", rows.length)}</span>}
      />
      {rows.length === 0 ? (
        <p className="text-sm text-muted">{none}</p>
      ) : (
        <ul className="divide-y divide-line overflow-clip rounded-control border border-line @xl:grid @xl:grid-cols-[auto_auto_minmax(0,1fr)_auto] @xl:gap-x-3">
          {rows.map((row) => (
            <li key={row.id} className="@xl:col-span-full @xl:grid @xl:grid-cols-subgrid">
              <Link
                to="/specs/$month/$day/review"
                params={chosen.params}
                search={{ rv: chosen.evaluation.id, finding: row.id }}
                state={{ fromList: true }}
                resetScroll={false}
                id={`review-finding-${row.id}`}
                className="flex min-h-target flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2 text-sm text-ink hover:bg-hover @xl:col-span-full @xl:grid @xl:grid-cols-subgrid"
                data-chosen={chosenAs(chosen, opened, row.id)}
                data-finding={row.id}
              >
                <DeclarationPill id={row.id} size="sm" />
                <span className="flex">
                  {row.finding && <Severity token={row.finding.severity} />}
                </span>
                <span
                  className={`w-full min-w-0 @max-xl:order-last @xl:w-auto ${rowText}`}
                  data-written=""
                >
                  {row.finding && <Inline text={row.finding.title} />}
                </span>
                <span
                  className="flex flex-wrap items-center gap-x-1.5 text-muted @max-xl:ml-auto"
                  data-fate=""
                >
                  {fate(row)}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

// FindingIndex lists every finding of the review, whatever the evaluation
// shown, with the evaluation that resolved it or the last decision of it. The
// chosen one is brought into sight in its column.
export function FindingIndex({ chosen, opened }: { chosen: Chosen; opened: string | undefined }) {
  const l = useLabels();
  const { revealInColumn } = useNavigation();
  useEffect(
    () =>
      chosen.finding
        ? revealInColumn(() => document.getElementById(`review-all-${chosen.finding}`))
        : undefined,
    [chosen.finding, revealInColumn],
  );
  if (chosen.all.length === 0) return null;
  return (
    <Panel
      title={l.findingsTitle}
      id="review-findings"
      aside={count(l, "findings", chosen.all.length)}
    >
      <ul className="p-1.5">
        {chosen.all.map((id) => {
          const { finding, decisions } = findingStory(chosen.spec, id);
          const last = decisions.at(-1);
          return (
            <li key={id}>
              <Link
                to="/specs/$month/$day/review"
                params={chosen.params}
                search={{ rv: chosen.evaluation.id, finding: id }}
                state={{ fromList: true }}
                resetScroll={false}
                id={`review-all-${id}`}
                className="block space-y-0.5 rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover"
                data-chosen={chosenAs(chosen, opened, id)}
                data-review-finding={id}
              >
                <span className="flex flex-wrap items-center gap-x-2">
                  <DeclarationPill id={id} size="sm" />
                  {finding && <Severity token={finding.severity} />}
                </span>
                {finding && (
                  <span className="line-clamp-2 break-words" data-written="">
                    <Inline text={finding.title} />
                  </span>
                )}
                <span className="flex flex-wrap items-center gap-x-1.5 text-xs text-muted">
                  {last ? (
                    <Phrase
                      label={l.decidedIn}
                      values={{
                        status: <Status token={last.decision.status} ground={false} />,
                        id: <code translate="no">{last.evaluation.id}</code>,
                      }}
                    />
                  ) : (
                    l.noLaterDecision
                  )}
                </span>
              </Link>
            </li>
          );
        })}
      </ul>
    </Panel>
  );
}
