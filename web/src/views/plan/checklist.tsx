import { Link, useLocation } from "@tanstack/react-router";
import type { Item } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText, selectableRow } from "../../components/layout";
import { Segments, segment } from "../../components/segments";
import {
  filterCounts,
  groupsOf,
  planFilters,
  stateOf,
  type Kind,
  type PlanFilter,
} from "../../domain/checklist";
import { fill, useLabels, type Labels } from "../../i18n/labels";
import { useReveal } from "../../navigation/place";
import { planAt } from "../../navigation/search";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Phase, ReopenedChip, StateIcon } from "../../spec/marks";
import { MilestoneCount, type MilestoneRow } from "./milestones";
import { final, type Chosen } from "./selection";

const groupWords: Record<Kind, keyof Labels> = {
  TASK: "tasks",
  VAL: "validations",
  CLOSE: "closure",
};

// Checklist is the list of the chosen milestone: its title and its count, the
// filter with the count of each choice, then its tasks, validations and
// closure checks. The final checks use the same rows, in one list.
export function Checklist({
  chosen,
  row: current,
  item,
  implicit,
}: {
  chosen: Chosen;
  row: MilestoneRow;
  item: Item | undefined;
  implicit: boolean;
}) {
  const l = useLabels();
  const { spec, milestone, rows, visible, search, reopenings } = chosen;
  const fromList = useLocation({ select: (location) => location.state.fromList });
  // A row chosen by a link of another view, or opened by the view itself, is
  // brought into sight beside its detail.
  useReveal(item && !fromList ? `plan-item-${item.id}` : undefined, "center", implicit);
  const counts = filterCounts(rows, reopenings);
  const passage = spec.records.plan.milestones.find((m) => m.id === milestone);
  const filters: ("all" | PlanFilter)[] = ["all", ...planFilters];
  const words = { all: l.filterAll, open: l.filterOpen, reopened: l.filterReopened };
  const groups: { kind?: Kind; items: Item[]; total: number }[] =
    milestone === final
      ? [{ items: visible, total: rows.length }]
      : groupsOf(rows, visible).filter((group) => group.items.length > 0);
  return (
    <section
      className="overflow-clip rounded-panel border border-line bg-panel"
      aria-labelledby="plan-checklist"
      data-panel="plan-checklist"
    >
      <header className="space-y-2 border-b border-line bg-panel px-4 py-3" data-head="">
        {/* With less room the selector above the list names the milestone. */}
        <div className="hidden space-y-1 @plan:block">
          <h3 id="plan-checklist" className="flex items-start gap-2 text-base/6">
            {milestone !== final && (
              <span className="flex shrink-0">
                <DeclarationPill id={milestone} />
              </span>
            )}
            <span
              className="caps-middle min-w-0 font-semibold break-words"
              data-written={milestone === final ? undefined : ""}
            >
              {passage ? <Inline text={passage.text} /> : l.finalChecks}
            </span>
          </h3>
          <p className="flex flex-wrap items-baseline gap-x-3 text-sm text-muted">
            {passage && (
              <LineLink
                id="plan-milestone-read"
                params={chosen.params}
                record="plan"
                line={passage.line}
              />
            )}
            <span data-marked="">
              <MilestoneCount m={current} />
            </span>
          </p>
        </div>
        <Segments label={l.filterItems}>
          {filters.map((filter) => {
            const current = (search.filter ?? "all") === filter;
            return (
              <Link
                key={filter}
                to="/specs/$month/$day/plan"
                params={chosen.params}
                search={planAt({
                  m: milestone,
                  item: search.item,
                  filter: filter === "all" ? undefined : filter,
                })}
                resetScroll={false}
                id={`plan-filter-${filter}`}
                activeOptions={{ exact: true }}
                aria-current={current ? "true" : undefined}
                className={segment}
                data-chosen={current ? "" : undefined}
                data-filter={filter}
              >
                {words[filter]} <b data-filter-count="">{counts[filter]}</b>
              </Link>
            );
          })}
        </Segments>
      </header>
      {visible.length === 0 && (
        <p className="px-4 py-3 text-muted" data-none="">
          {search.filter === "reopened" ? l.noReopenedItem : l.noOpenItem}
        </p>
      )}
      {groups.map((group) => (
        <section key={group.kind ?? final} data-group={group.kind ?? final}>
          {group.kind && (
            <h4 className="flex gap-1.5 px-4 pt-3 pb-1 text-xs font-semibold tracking-wider text-muted uppercase">
              {l[groupWords[group.kind]]}
              <span data-group-count="">
                {search.filter
                  ? fill(l.shown, { n: group.items.length, total: group.total })
                  : group.total}
              </span>
            </h4>
          )}
          <ul className="space-y-0.5 p-1.5" data-checklist={milestone}>
            {group.items.map((row) => (
              <li key={row.line}>
                <Row
                  chosen={chosen}
                  row={row}
                  chosenAs={row.id === item?.id ? (implicit ? "first" : "") : undefined}
                />
              </li>
            ))}
          </ul>
        </section>
      ))}
    </section>
  );
}

// Row is an item of the checklist: its mark, its ID, how often it was
// reopened, and up to three lines of its text, with how many entries the
// lists under it hold. What it proves stands in its detail.
function Row({
  chosen,
  row,
  chosenAs,
}: {
  chosen: Chosen;
  row: Item;
  chosenAs: "" | "first" | undefined;
}) {
  const l = useLabels();
  const state = stateOf(row, chosen.rows, chosen.reopenings);
  const n = chosen.reopenings[row.id] ?? 0;
  const nested = chosen.nested.get(row.line);
  return (
    <Link
      to="/specs/$month/$day/plan"
      params={chosen.params}
      search={planAt({ m: chosen.milestone, item: row.id, filter: chosen.search.filter })}
      state={{ fromList: true }}
      resetScroll={false}
      id={`plan-item-${row.id}`}
      className={selectableRow}
      data-chosen={chosenAs}
      data-plan-item={row.id}
    >
      <span className="pt-0.5">
        <StateIcon state={state} />
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex flex-wrap items-center gap-x-2 gap-y-1">
          <code className="text-xs font-semibold" translate="no">
            {row.id}
          </code>
          {row.phase && <Phase phase={row.phase} />}
          {n > 0 && <ReopenedChip n={n} compact />}
          {nested && nested.count > 0 && (
            <span className="text-xs text-muted" data-nested-count={nested.count}>
              {fill(l.inItsLists, { n: nested.count })}
            </span>
          )}
        </span>
        <span className={`mt-0.5 ${rowText}`} data-written="">
          <Inline text={row.text} />
        </span>
      </span>
      <span className="self-center text-muted desk:hidden">
        <Icon name="chevron-right" />
      </span>
    </Link>
  );
}
