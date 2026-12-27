import { Link } from "@tanstack/react-router";
import { useState } from "react";
import type { Item } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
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
import { Phase, Reopenings, StateIcon, timesReopened } from "../../spec/marks";
import { More, useFold } from "../../spec/named-rows";
import { final, type Chosen } from "./selection";

const groupWords: Record<Kind, keyof Labels> = {
  TASK: "tasks",
  VAL: "validations",
  CLOSE: "closure",
};

// Checklist is the list of the chosen milestone: its tasks, validations and
// closure checks, under a filter when some of them can stand apart. The final
// checks use the same rows, in one list.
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
  const { milestone, rows, visible, search, reopenings } = chosen;
  // A row chosen by a link of another view, or opened by the view itself, is
  // brought into sight beside its detail.
  useReveal(item && `plan-item-${item.id}`, implicit);
  const counts = filterCounts(rows, reopenings);
  // A filter that would keep nothing or everything is no choice, unless the
  // address made it.
  const filters: ("all" | PlanFilter)[] = [
    "all",
    ...planFilters.filter(
      (filter) => search.filter === filter || (counts[filter] > 0 && counts[filter] < rows.length),
    ),
  ];
  const words = { all: l.filterAll, open: l.filterOpen, reopened: l.filterReopened };
  const groups: Items[] =
    milestone === final
      ? [{ items: visible, total: rows.length }]
      : groupsOf(rows, visible).filter((group) => group.items.length > 0);
  return (
    <section
      className="@container overflow-clip rounded-panel border border-line bg-panel"
      aria-label={l.planItems}
      data-panel="plan-checklist"
    >
      {filters.length > 1 && (
        <header className="border-b border-line px-4 py-2" data-head="">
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
                  {filter === "reopened" && (
                    <span className="text-muted [&>svg]:size-3.5">
                      <Icon name="rotate-ccw" />
                    </span>
                  )}
                  {words[filter]} <b data-filter-count="">{counts[filter]}</b>
                </Link>
              );
            })}
          </Segments>
        </header>
      )}
      {visible.length === 0 && (
        <p className="px-4 py-3 text-muted" data-none="">
          {search.filter === "reopened" ? l.noReopenedItem : l.noOpenItem}
        </p>
      )}
      {groups.map((group) => (
        <Group
          key={`${milestone}-${group.kind ?? final}-${search.filter ?? "all"}`}
          chosen={chosen}
          group={group}
          item={item}
          implicit={implicit}
        />
      ))}
    </section>
  );
}

interface Items {
  // The final checks have no kind.
  kind?: Kind;
  items: Item[];
  total: number;
}

// Up to this many items of a kind show, and the others on request, so the
// validations and the closure checks stand near the top of a long milestone.
const first = 12;

// Group is the items of one kind. While some of them are done and others are not
// it shows all of them, for the ones to do can stand anywhere, and it stays whole
// when the last one is done, so no row goes from under the reader.
function Group({
  chosen,
  group: { kind, items, total },
  item,
  implicit,
}: {
  chosen: Chosen;
  group: Items;
  item: Item | undefined;
  implicit: boolean;
}) {
  const l = useLabels();
  const { milestone, rows, search } = chosen;
  const mixed = new Set(items.map((row) => stateOf(row, rows))).size > 1;
  const [whole, setWhole] = useState(mixed);
  if (mixed && !whole) setWhole(true);
  const at = items.findIndex((row) => row.id === item?.id);
  const fold = useFold(
    items,
    whole ? items.length : first,
    `plan-${milestone}-${kind ?? "items"}`,
    at >= first ? item?.id : undefined,
  );
  return (
    <section data-group={kind ?? final}>
      {kind && (
        <h4 className="flex gap-1.5 px-4 pt-3 pb-0.5 text-xs font-semibold tracking-wider text-muted uppercase">
          {l[groupWords[kind]]}
          <span data-group-count="">
            {search.filter ? fill(l.shown, { n: items.length, total }) : total}
          </span>
        </h4>
      )}
      <ul className="space-y-0.5 p-1.5" data-checklist={milestone}>
        {fold.shown.map((row) => (
          <li key={row.line}>
            <Row
              chosen={chosen}
              row={row}
              chosenAs={row.id === item?.id ? (implicit ? "first" : "") : undefined}
            />
          </li>
        ))}
      </ul>
      <More fold={fold} className="mx-4 mb-3" />
    </section>
  );
}

// Row is an item of the checklist: its mark, its ID, up to three lines of its
// text and how often it was reopened, with how many entries the lists under it
// hold: one alone goes on with the text, and the detail shows it. The head over
// the list names the milestone, so the row shows the ID without it, beside the
// text or over it where the list is narrow. While the milestone has open items,
// the marked ones step back. What an item proves stands in its detail.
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
  const state = stateOf(row, chosen.rows);
  const n = chosen.reopenings[row.id] ?? 0;
  const nested = chosen.nested.get(row.line)?.count ?? 0;
  const [milestone, short] = row.id.split(".");
  const settled = row.checked && chosen.rows.some((other) => !other.checked);
  return (
    <Link
      to="/specs/$month/$day/plan"
      params={chosen.params}
      search={planAt({ m: chosen.milestone, item: row.id, filter: chosen.search.filter })}
      state={{ fromList: true }}
      resetScroll={false}
      id={`plan-item-${row.id}`}
      className={`flex min-h-target items-baseline gap-2.5 rounded-control px-2.5 py-2 text-sm hover:bg-hover desk:min-h-9 ${settled ? "text-muted" : "text-ink"}`}
      data-chosen={chosenAs}
      data-plan-item={row.id}
    >
      <span className="self-start pt-0.5">
        <StateIcon state={state} />
      </span>
      <span className="grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)_auto] items-baseline gap-x-2.5 @min-[25rem]:grid-cols-[3.25rem_minmax(0,1fr)_auto]">
        <code className="text-xs font-semibold" translate="no">
          {short ? (
            <>
              <span className="sr-only">{milestone}.</span>
              {short}
            </>
          ) : (
            row.id
          )}
        </code>
        {n > 0 && (
          <span className="@min-[25rem]:col-start-3">
            <Reopenings n={n} words={timesReopened(l, n)} />
          </span>
        )}
        <span className="col-span-2 row-start-2 min-w-0 @min-[25rem]:col-span-1 @min-[25rem]:col-start-2 @min-[25rem]:row-start-1">
          <span className={rowText} data-written="">
            <Inline text={row.text} />
          </span>
          {(row.phase || nested > 1) && (
            <span className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1">
              {row.phase && <Phase phase={row.phase} />}
              {nested > 1 && (
                <span className="text-xs text-muted" data-nested-count={nested}>
                  {fill(l.inItsLists, { n: nested })}
                </span>
              )}
            </span>
          )}
        </span>
      </span>
      <span className="self-center text-muted desk:hidden">
        <Icon name="chevron-right" />
      </span>
    </Link>
  );
}
