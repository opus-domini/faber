import { Link, useLocation } from "@tanstack/react-router";
import type { Item } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText, selectableRow } from "../../components/layout";
import { Heading, Panel } from "../../components/panel";
import { Segments, filterBar, segment } from "../../components/segments";
import {
  filterCounts,
  groupsOf,
  planFilters,
  stateOf,
  type Kind,
  type PlanFilter,
} from "../../domain/checklist";
import { count, fill, useLabels, type Labels } from "../../i18n/labels";
import { useReveal } from "../../navigation/place";
import { planAt } from "../../navigation/search";
import { LineLink } from "../../spec/line-link";
import { CriterionChip, ReopenedChip, StateIcon } from "../../spec/marks";
import { Lists } from "../../spec/record-content";
import { final, type Chosen } from "./selection";

const groupWords: Record<Kind, keyof Labels> = {
  TASK: "tasks",
  VAL: "validations",
  CLOSE: "closure",
};

// Checklist is the list of the chosen milestone: its filter with the count of
// each choice, then its tasks, validations and closure checks, each with its
// count. The final checks use the same rows, in one list.
export function Checklist({
  chosen,
  item,
  implicit,
}: {
  chosen: Chosen;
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
  const marked = rows.filter((row) => row.checked).length;
  const text =
    milestone === final
      ? l.finalChecks
      : spec.records.plan.milestones.find((m) => m.id === milestone)?.text;
  const filters: ("all" | PlanFilter)[] = ["all", ...planFilters];
  const words = { all: l.filterAll, open: l.filterOpen, reopened: l.filterReopened };
  const groups: { kind?: Kind; items: Item[]; marked: number; total: number }[] =
    milestone === final
      ? [{ items: visible, marked, total: rows.length }]
      : groupsOf(rows, visible).filter((group) => group.items.length > 0);
  return (
    <Panel
      title={milestone === final ? l.finalChecks : <span translate="no">{milestone}</span>}
      subject={milestone === final ? undefined : text}
      id="plan-checklist"
      head="hidden @plan:flex"
      aside={fill(count(l, "markedOf", rows.length), { marked })}
    >
      <div className={filterBar}>
        <Segments label={l.filterItems}>
          {filters.map((filter) => {
            const current = (search.filter ?? "all") === filter;
            return (
              <Link
                key={filter}
                to="/specs/$month/$day/plan"
                params={chosen.params}
                search={planAt({
                  m: search.m,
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
      </div>
      {visible.length === 0 && (
        <p className="px-4 py-3 text-muted" data-none="">
          {search.filter === "reopened" ? l.noReopenedItem : l.noOpenItem}
        </p>
      )}
      {groups.map((group) => (
        <section key={group.kind ?? final} data-group={group.kind ?? final}>
          {group.kind && (
            <div className="px-4 pt-3 pb-1">
              <Heading
                title={l[groupWords[group.kind]]}
                aside={
                  <span data-group-count="">
                    {search.filter ? (
                      <>
                        {count(l, "shownRows", group.items.length)} ·{" "}
                        {fill(count(l, "markedOf", group.total), { marked: group.marked })}
                      </>
                    ) : (
                      fill(l.itemsMarked, { marked: group.marked, total: group.total })
                    )}
                  </span>
                }
              />
            </div>
          )}
          <ul className="space-y-0.5 px-1.5 pb-1.5" data-checklist={milestone}>
            {group.items.map((row) => (
              <li key={row.line}>
                <Row
                  chosen={chosen}
                  row={row}
                  chosenAs={
                    row.id !== "" && row.id === item?.id ? (implicit ? "first" : "") : undefined
                  }
                />
              </li>
            ))}
          </ul>
        </section>
      ))}
    </Panel>
  );
}

// Row is an item of the checklist: its mark, its ID, the criteria it declares,
// how often it was reopened, and up to three lines of its text, with how many
// entries the lists under it hold. A final check has no ID and opens no
// detail, so its row shows its whole text and its lists.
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
  const inner = (
    <>
      <span className="pt-0.5">
        <StateIcon state={state} />
      </span>
      <div className="min-w-0 flex-1">
        {row.id && (
          <span className="flex flex-wrap items-center gap-1.5">
            <code className="text-xs font-semibold">{row.id}</code>
            {row.criteria.map((id) => (
              <CriterionChip key={id} id={id} />
            ))}
            {n > 0 && <ReopenedChip n={n} compact />}
            {nested && (
              <span className="text-xs text-muted" data-nested-count={nested.count}>
                {fill(l.inItsLists, { n: nested.count })}
              </span>
            )}
          </span>
        )}
        {row.id ? (
          <span className={`mt-0.5 ${rowText}`} data-written="">
            <Inline text={row.text} />
          </span>
        ) : (
          <>
            <span className="mt-0.5 flex items-baseline gap-3">
              <span className="max-w-measure min-w-0 flex-1 break-words" data-written="">
                <Inline text={row.text} />
              </span>
              <LineLink params={chosen.params} record="plan" line={row.line} bare />
            </span>
            <Lists lists={nested} className="mt-1" />
          </>
        )}
      </div>
    </>
  );
  if (!row.id) {
    return <div className="flex min-h-target items-start gap-2.5 px-2.5 py-2 text-sm">{inner}</div>;
  }
  return (
    <Link
      to="/specs/$month/$day/plan"
      params={chosen.params}
      search={planAt({ m: chosen.search.m, item: row.id, filter: chosen.search.filter })}
      state={{ fromList: true }}
      resetScroll={false}
      id={`plan-item-${row.id}`}
      className={selectableRow}
      data-chosen={chosenAs}
      data-plan-item={row.id}
    >
      {inner}
      <span className="self-center text-muted desk:hidden">
        <Icon name="chevron-right" />
      </span>
    </Link>
  );
}
