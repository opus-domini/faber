import { Link } from "@tanstack/react-router";
import { Segments, filterBar, segment } from "../../components/segments";
import { keeps } from "../../domain/log";
import { useLabels } from "../../i18n/labels";
import { phaseLabel, statusLabel } from "../../i18n/status";
import { evidenceAt } from "../../navigation/search";
import type { Chosen } from "./selection";

// Filter is one of the two filters: All, then each value the record writes
// with the entries it holds under the other filter. A choice that holds no
// entry is drawn faint. A choice keeps the chosen entry only if it keeps it in
// the list; else the view opens the latest entry the new filters keep.
function Filter({ chosen, group }: { chosen: Chosen; group: Chosen["filters"][number] }) {
  const l = useLabels();
  const { params, search, entry } = chosen;
  const { by, all, choices } = group;
  const none = by === "phase" ? l.noPhase : l.noAction;
  const labelFor = by === "phase" ? phaseLabel : statusLabel;
  const link = (value: string | undefined, label: string, n: number, id: string) => {
    const on = search[by] === value;
    const phase = by === "phase" ? value : search.phase;
    const action = by === "action" ? value : search.action;
    const next = evidenceAt({ entry: undefined, phase, action });
    return (
      <Link
        key={id}
        to="/specs/$month/$day/evidence"
        params={params}
        search={entry && keeps(entry, next) ? { ...next, entry: entry.line } : next}
        resetScroll={false}
        id={id}
        activeOptions={{ exact: true }}
        aria-current={on ? "true" : undefined}
        className={`${segment} data-empty-choice:text-muted`}
        data-empty-choice={n === 0 && !on ? "" : undefined}
        data-chosen={on ? "" : undefined}
        {...{ [`data-${by}`]: value ?? "all" }}
      >
        {value && value === label ? <span translate="no">{label}</span> : label}
        <b className={n === 0 && !on ? "font-normal" : ""} data-filter-count="">
          {n}
        </b>
      </Link>
    );
  };
  return (
    <span className="flex flex-wrap items-center gap-2">
      <span className="text-sm text-muted" id={`evidence-${by}-label`}>
        {by === "phase" ? l.phase : l.action}
      </span>
      <Segments labelledBy={`evidence-${by}-label`} data={by}>
        {link(undefined, l.filterAll, all, `evidence-${by}-all`)}
        {choices.map((c, i) =>
          link(
            c.value,
            c.value === "" ? none : labelFor(l, c.value),
            c.count,
            `evidence-${by}-${i}`,
          ),
        )}
      </Segments>
    </span>
  );
}

// Filters holds the filters that can filter, under the head of the log.
export function Filters({ chosen }: { chosen: Chosen }) {
  const { filters } = chosen;
  return filters.length === 0 ? null : (
    <div className={filterBar} data-log-filters="">
      {filters.map((group) => (
        <Filter key={group.by} chosen={chosen} group={group} />
      ))}
    </div>
  );
}
