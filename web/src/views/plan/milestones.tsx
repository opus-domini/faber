import { Link } from "@tanstack/react-router";
import { useEffect } from "react";
import type { Spec } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Meter } from "../../components/meter";
import { Panel } from "../../components/panel";
import { count, fill, useLabels, type Labels } from "../../i18n/labels";
import { useNavigation } from "../../navigation/place";
import { planAt } from "../../navigation/search";
import { Reopenings, StateIcon } from "../../spec/marks";
import { final, type Chosen } from "./selection";

export interface MilestoneRow {
  id: string;
  text: string;
  marked: number;
  total: number;
  reopenings: number;
}

// milestoneRows gives the milestones in order and the final checks last.
export function milestoneRows(spec: Spec, l: Labels): MilestoneRow[] {
  const plan = spec.records.plan;
  const progress = new Map(spec.summary.milestones.map((m) => [m.id, m]));
  return [
    ...plan.milestones.map((m) => ({
      id: m.id,
      text: m.text,
      marked: progress.get(m.id)?.marked ?? 0,
      total: progress.get(m.id)?.total ?? 0,
      reopenings: progress.get(m.id)?.reopenings ?? 0,
    })),
    {
      id: final,
      text: l.finalChecks,
      marked: spec.summary.final.marked,
      total: spec.summary.final.total,
      reopenings: spec.summary.final.reopenings,
    },
  ];
}

export const milestoneLink =
  "block min-h-target rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover";

// MilestoneLabel is a milestone as the index and the menu show it: its ID, its
// whole title, its count, and whether every item is marked. A milestone with
// work left also draws its share, so the ones to finish stand out.
export function MilestoneLabel({ m }: { m: MilestoneRow }) {
  const l = useLabels();
  const complete = m.marked === m.total;
  return (
    <span className="grid grid-cols-[1.75rem_minmax(0,1fr)] items-baseline gap-x-2.5">
      {m.id === final ? (
        <span className="self-center">
          <Icon name="list-checks" />
        </span>
      ) : (
        <code className="text-xs font-semibold" translate="no">
          {m.id}
        </code>
      )}
      <span
        className="min-w-0 font-medium break-words"
        data-written={m.id === final ? undefined : ""}
      >
        <Inline text={m.text} />
      </span>
      <span className="col-start-2 mt-0.5 flex items-center gap-x-1.5 text-xs text-muted [&>[data-state]>svg]:size-3.5">
        <StateIcon state={complete ? "marked" : "open"} />
        <span className={complete ? undefined : "font-semibold text-ink"}>
          {fill(l.itemsMarked, { marked: m.marked, total: m.total })}
        </span>
        {!complete && (
          <Meter className="mx-1 max-w-20 min-w-4 flex-1" marked={m.marked} total={m.total} />
        )}
        {m.reopenings > 0 && (
          <Reopenings n={m.reopenings} words={count(l, "reopenedInEntries", m.reopenings)} />
        )}
      </span>
    </span>
  );
}

// MilestoneIndex lists the milestones with their counts, and the final checks apart.
// The chosen one is brought into sight in its column.
export function MilestoneIndex({ chosen, rows }: { chosen: Chosen; rows: MilestoneRow[] }) {
  const l = useLabels();
  const { revealInColumn } = useNavigation();
  useEffect(
    () => revealInColumn(() => document.getElementById(`plan-m-${chosen.milestone}`)),
    [chosen.milestone, revealInColumn],
  );
  return (
    <Panel title={l.milestones} id="plan-milestones" aside={rows.length - 1}>
      <ul className="space-y-0.5 p-1.5">
        {rows.map((m) => (
          <li key={m.id} className={m.id === final ? "mt-1 border-t border-line pt-1" : ""}>
            <Link
              to="/specs/$month/$day/plan"
              params={chosen.params}
              search={planAt({ m: m.id, item: undefined, filter: chosen.search.filter })}
              resetScroll={false}
              id={`plan-m-${m.id}`}
              className={milestoneLink}
              data-chosen={m.id === chosen.milestone ? "" : undefined}
              data-plan-milestone={m.id}
            >
              <MilestoneLabel m={m} />
            </Link>
          </li>
        ))}
      </ul>
    </Panel>
  );
}
