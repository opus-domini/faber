import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Meter } from "../../components/meter";
import { inkClass } from "../../components/states";
import { count, fill, useLabels } from "../../i18n/labels";
import { planAt } from "../../navigation/search";
import { reopened } from "../../spec/marks";
import { MilestoneLabel, milestoneLink, type MilestoneRow } from "./milestones";
import { final, type Chosen } from "./selection";

// MilestoneSelector stands in place of the index under 69.5rem: the chosen milestone
// with its place and progress, the ones before and after it, and the list of
// all of them with a filter.
export function MilestoneSelector({ chosen, rows }: { chosen: Chosen; rows: MilestoneRow[] }) {
  const l = useLabels();
  const [q, setQ] = useState("");
  const at = rows.findIndex((m) => m.id === chosen.milestone);
  const current = rows[at]!;
  const before = rows[at - 1];
  const after = rows[at + 1];
  const wanted = q.toLocaleLowerCase();
  const matching = rows.filter(
    (m) => !wanted || `${m.id} ${m.text}`.toLocaleLowerCase().includes(wanted),
  );
  const close = () => document.getElementById("milestone-menu")?.hidePopover();
  const arrow = (
    row: MilestoneRow | undefined,
    label: string,
    icon: "chevron-left" | "chevron-right",
    id: string,
  ) =>
    row ? (
      <Link
        to="/specs/$month/$day/plan"
        params={chosen.params}
        search={planAt({ m: row.id, item: undefined, filter: chosen.search.filter })}
        resetScroll={false}
        id={id}
        aria-label={label}
        title={label}
        className="flex size-target shrink-0 items-center justify-center rounded-control border border-line hover:bg-hover"
      >
        <Icon name={icon} />
      </Link>
    ) : (
      <span
        aria-disabled="true"
        className="flex size-target shrink-0 items-center justify-center rounded-control border border-line text-muted opacity-50"
      >
        <Icon name={icon} />
      </span>
    );
  return (
    <div
      className="milestone-anchor flex items-center gap-2 rounded-panel border border-line bg-panel p-2 @plan:hidden"
      data-selector=""
    >
      {arrow(before, l.previousMilestone, "chevron-left", "plan-m-previous")}
      <button
        type="button"
        popoverTarget="milestone-menu"
        className="min-h-target min-w-0 flex-1 rounded-control px-2 py-1 text-left hover:bg-hover"
        aria-label={l.chooseMilestone}
        aria-describedby="plan-m-current plan-m-progress"
        id="plan-m-selector"
      >
        {current.id === final ? (
          <span id="plan-m-current" className="block font-semibold">
            {l.finalChecks}
          </span>
        ) : (
          <span id="plan-m-current" className="block">
            <span className="block text-xs text-muted">
              {fill(l.milestonePlace, { n: at + 1, total: rows.length - 1 })}
            </span>
            <span className="flex items-baseline gap-1.5 font-semibold">
              <code className="text-accent">{current.id}</code>
              <span className="min-w-0 break-words" data-written="">
                <Inline text={current.text} />
              </span>
            </span>
          </span>
        )}
        <span
          id="plan-m-progress"
          className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted"
        >
          <span className="whitespace-nowrap">
            {fill(count(l, "markedOf", current.total), { marked: current.marked })}
          </span>
          {current.reopenings > 0 && (
            <span className={`flex items-center gap-1 whitespace-nowrap ${inkClass.amber}`}>
              <Icon name="rotate-ccw" />
              {reopened(l, current.reopenings)}
            </span>
          )}
        </span>
        <Meter className="mt-1 w-full" marked={current.marked} total={current.total} />
      </button>
      {arrow(after, l.nextMilestone, "chevron-right", "plan-m-next")}
      <div
        id="milestone-menu"
        popover="auto"
        className="overflow-y-auto rounded-control border border-line bg-panel p-1.5 text-ink shadow-lg"
      >
        <input
          type="search"
          value={q}
          onChange={(event) => setQ(event.target.value)}
          placeholder={l.filterSpecs}
          aria-label={l.filterSpecs}
          className="mb-1 min-h-target w-full rounded-control border border-line bg-panel px-3"
        />
        {matching.length === 0 ? (
          <p className="px-2 py-2 text-sm text-muted">{fill(l.noMilestoneMatch, { q })}</p>
        ) : (
          <ul className="space-y-0.5">
            {matching.map((m) => (
              <li key={m.id} className={m.id === final ? "mt-1 border-t border-line pt-1" : ""}>
                <Link
                  to="/specs/$month/$day/plan"
                  params={chosen.params}
                  search={planAt({ m: m.id, item: undefined, filter: chosen.search.filter })}
                  resetScroll={false}
                  onClick={close}
                  id={`plan-pick-${m.id}`}
                  className={milestoneLink}
                  data-chosen={m.id === chosen.milestone ? "" : undefined}
                >
                  <MilestoneLabel m={m} />
                </Link>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}
