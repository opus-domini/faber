import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Icon } from "../../components/icons";
import { logShown, type LogKey } from "../../domain/log";
import { useLabels, type Labels } from "../../i18n/labels";
import { phaseLabel, statusLabel } from "../../i18n/status";
import { evidenceAt, type EvidenceSearch } from "../../navigation/search";
import { DeclarationPill } from "../../spec/marks";
import type { Chosen } from "./selection";

const words = {
  action: "action",
  group: "group",
  links: "links",
  phase: "phase",
} as const satisfies Record<LogKey, keyof Labels>;

function labelOf(l: Labels, by: LogKey, value: string): string {
  switch (by) {
    case "action":
      return statusLabel(l, value);
    case "phase":
      return phaseLabel(l, value);
    case "links":
      return value === "finding" ? l.namesFinding : l.namesNoItem;
    default:
      return value === "FINAL" ? l.finalChecks : value;
  }
}

const chip =
  "flex min-h-target min-w-target shrink-0 items-center justify-center gap-1.5 rounded-full border border-line px-3 text-sm font-medium whitespace-nowrap text-ink hover:bg-hover data-empty-choice:text-muted desk:min-h-8 desk:min-w-0";

// Row is one filter: its name and its choices. On a phone the choices stay on
// one line that scrolls sideways, so the filters leave room for the entries.
function Row({ id, label, children }: { id: string; label: string; children: ReactNode }) {
  return (
    <div className="flex items-center gap-x-3 desk:items-baseline">
      <span
        id={id}
        className="w-16 shrink-0 text-xs font-semibold tracking-wider text-muted uppercase desk:w-20"
      >
        {label}
      </span>
      <div
        role="group"
        aria-labelledby={id}
        className="-my-1 flex min-w-0 flex-1 gap-1.5 overflow-x-auto py-1 desk:flex-wrap"
      >
        {children}
      </div>
    </div>
  );
}

// Filter is a filter of the log: All, then each value with the entries it
// holds under the other filters. A choice that holds no entry is drawn faint.
// A choice keeps the chosen entry only if it keeps it in the list.
function Filter({ chosen, group }: { chosen: Chosen; group: Chosen["filters"][number] }) {
  const l = useLabels();
  const { params, spec, search, entry } = chosen;
  const { by, choices } = group;
  const link = (value: string | undefined, n: number | undefined, id: string) => {
    const on = search[by] === value;
    const next: EvidenceSearch = evidenceAt(search, { [by]: value });
    const stays =
      entry && logShown(spec.records.execution.events, next).some((each) => each.id === entry.id);
    const label = value === undefined ? l.filterAll : labelOf(l, by, value);
    return (
      <Link
        key={id}
        to="/specs/$month/$day/evidence"
        params={params}
        search={stays ? next : evidenceAt(next, { entry: undefined })}
        resetScroll={false}
        id={id}
        activeOptions={{ exact: true }}
        aria-current={on ? "true" : undefined}
        className={chip}
        data-empty-choice={n === 0 && !on ? "" : undefined}
        data-chosen={on ? "" : undefined}
        {...{ [`data-${by}`]: value ?? "all" }}
      >
        {value && value === label ? <span translate="no">{label}</span> : label}
        {n !== undefined && (
          <b className={n === 0 && !on ? "font-normal" : ""} data-filter-count="">
            {n}
          </b>
        )}
      </Link>
    );
  };
  return (
    <Row id={`evidence-${by}-label`} label={l[words[by]]}>
      {link(undefined, undefined, `evidence-${by}-all`)}
      {choices.map((c, i) => link(c.value, c.count, `evidence-${by}-${i}`))}
    </Row>
  );
}

// ItemFilter is the item the address asks about, with the way to ask about
// every one again.
function ItemFilter({ chosen, item }: { chosen: Chosen; item: string }) {
  const l = useLabels();
  return (
    <Row id="evidence-item-label" label={l.item}>
      <Link
        to="/specs/$month/$day/evidence"
        params={chosen.params}
        search={evidenceAt(chosen.search, { item: undefined })}
        resetScroll={false}
        id="evidence-item-clear"
        title={l.clearItem}
        className="flex min-h-target items-center gap-1.5 rounded-full border border-line px-2 text-sm hover:bg-hover desk:min-h-8"
        data-item-filter={item}
      >
        <DeclarationPill id={item} size="sm" />
        <span className="sr-only">{l.clearItem}</span>
        <Icon name="x" />
      </Link>
    </Row>
  );
}

// Filters holds the filters that can filter, over the log and its entry.
export function Filters({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { filters, search } = chosen;
  return filters.length === 0 && !search.item ? null : (
    <section
      aria-label={l.filters}
      className="space-y-2 rounded-panel border border-line bg-panel px-4 py-3"
      data-log-filters=""
    >
      {search.item && <ItemFilter chosen={chosen} item={search.item} />}
      {filters.map((group) => (
        <Filter key={group.by} chosen={chosen} group={group} />
      ))}
    </section>
  );
}
