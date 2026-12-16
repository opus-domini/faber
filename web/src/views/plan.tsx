import { Link, useLocation, useRouter, useSearch } from "@tanstack/react-router";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import type { Event, Item, Spec } from "../api.gen";
import {
  entriesOf,
  filterCounts,
  groupsOf,
  kindOf,
  latestResult,
  placeOf,
  planFilters,
  shown,
  stateOf,
  type ItemState,
  type Kind,
  type PlanFilter,
  type Reopenings,
} from "../checklist";
import { locks, milestoneOf, shortRevision } from "../facts";
import { Locked, useSpec, type SpecParams } from "../frame";
import { Icon } from "../icons";
import { fill, useLabels, type Labels } from "../labels";
import { Inline, Mark, Notice, Panel, Phrase, useTitle } from "../parts";
import { planAt, type PlanSearch } from "../search";
import { inkClass, item as itemLook, lookOf, toneClass, type Look } from "../states";

const looks: Record<ItemState, Look> = {
  marked: itemLook.marked,
  open: itemLook.open,
  waiting: itemLook.waiting,
  reopened: itemLook.reopened,
};

const stateWords: Record<ItemState, keyof Labels> = {
  marked: "stateMarked",
  open: "stateOpen",
  waiting: "stateWaiting",
  reopened: "stateReopened",
};

const groupWords: Record<Kind, keyof Labels> = {
  TASK: "tasks",
  VAL: "validations",
  CLOSE: "closure",
};

// The milestone "final" is the final checks of the plan, outside the count of
// the milestones.
const final = "final";

interface Chosen {
  spec: Spec;
  params: SpecParams;
  search: PlanSearch;
  milestone: string;
  rows: Item[];
  visible: Item[];
  reopenings: Reopenings;
}

// Plan shows the index of the milestones, the checklist of the chosen one and
// the detail of the chosen item, side by side from 1160 px. Under that the
// index is a selector above the checklist, and at 760 px and under the item is
// a screen of its own. Each choice is an entry of the history.
export function Plan() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/plan" });
  useTitle(l.plan, spec.title);
  if (locks(spec).plan) {
    return <Locked title={l.plan} />;
  }
  const plan = spec.records.plan;
  const reopenings = spec.summary.reopenings;
  const ids = plan.milestones.map((m) => m.id);
  const item = search.item ? plan.items.find((each) => each.id === search.item) : undefined;
  const named = search.m === final || (search.m !== undefined && ids.includes(search.m));
  const milestone = item ? milestoneOf(item.id) : named ? search.m! : (ids[0] ?? final);
  const rows =
    milestone === final
      ? plan.final
      : plan.items.filter((each) => milestoneOf(each.id) === milestone);
  const chosen: Chosen = {
    spec,
    params,
    search,
    milestone,
    rows,
    visible: shown(rows, search.filter, reopenings),
    reopenings,
  };
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.plan}
      </h2>
      {search.item && !item && (
        <Notice data="missing">
          <Phrase label={l.noItem} values={{ id: <code>{search.item}</code> }} />
        </Notice>
      )}
      {search.m && !named && !item && (
        <Notice data="missing">
          <Phrase label={l.noMilestone} values={{ id: <code>{search.m}</code> }} />
        </Notice>
      )}
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-2 trio:grid-cols-[15rem_minmax(420px,1fr)_minmax(400px,1fr)]">
        <div className="hidden trio:sticky trio:top-4 trio:block trio:max-h-[calc(100dvh-2rem)] trio:overflow-y-auto">
          <Index chosen={chosen} />
        </div>
        <div className={`min-w-0 space-y-3 ${item ? "hidden desk:block" : ""}`} data-list-column="">
          <Selector chosen={chosen} />
          <Checklist chosen={chosen} item={item} />
        </div>
        <div
          className={`min-w-0 desk:sticky desk:top-4 desk:max-h-[calc(100dvh-2rem)] desk:overflow-y-auto ${item ? "" : "hidden desk:block"}`}
          data-detail-column=""
        >
          {item ? (
            <Detail chosen={chosen} item={item} />
          ) : (
            <Panel title={l.item} id="plan-detail">
              <p className="px-4 py-3 text-grey-ink">{l.chooseItem}</p>
            </Panel>
          )}
        </div>
      </div>
    </main>
  );
}

function reopened(l: Labels, n: number): string {
  return n === 1 ? l.reopenedOnce : fill(l.reopenedTimes, { n });
}

interface MilestoneRow {
  id: string;
  text: string;
  marked: number;
  total: number;
  reopenings: number;
}

// milestoneRows gives the milestones in order and the final checks last.
function milestoneRows(spec: Spec, l: Labels): MilestoneRow[] {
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
      reopenings: 0,
    },
  ];
}

// Index lists the milestones with their progress, and the final checks apart.
function Index({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const rows = milestoneRows(chosen.spec, l);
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
              className="block min-h-11 rounded-md px-2.5 py-2 text-sm text-ink hover:bg-sunk"
              data-chosen={m.id === chosen.milestone ? "" : undefined}
              data-plan-milestone={m.id}
            >
              <span className="flex items-baseline gap-2">
                {m.id === final ? (
                  <Icon name="list-checks" />
                ) : (
                  <code className="text-xs text-blue-ink">{m.id}</code>
                )}
                <span
                  className="min-w-0 flex-1 font-medium"
                  data-written={m.id === final ? undefined : ""}
                >
                  <Inline text={m.text} />
                </span>
              </span>
              <span className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-grey-ink">
                <progress className="meter w-12" max={m.total || 1} value={m.marked} />
                <span className="whitespace-nowrap">
                  {fill(l.itemsMarked, { marked: m.marked, total: m.total })}
                </span>
                {m.reopenings > 0 && (
                  <span className={`flex items-center gap-1 whitespace-nowrap ${inkClass.amber}`}>
                    <Icon name="rotate-ccw" />
                    {reopened(l, m.reopenings)}
                  </span>
                )}
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </Panel>
  );
}

// Selector stands in place of the index under 1160 px: the chosen milestone
// with its place and progress, the ones before and after it, and the list of
// all of them with a filter.
function Selector({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const [q, setQ] = useState("");
  const rows = milestoneRows(chosen.spec, l);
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
        className="flex size-11 shrink-0 items-center justify-center rounded-md border border-line hover:bg-sunk"
      >
        <Icon name={icon} />
      </Link>
    ) : (
      <span
        aria-disabled="true"
        className="flex size-11 shrink-0 items-center justify-center rounded-md border border-line text-grey-ink opacity-50"
      >
        <Icon name={icon} />
      </span>
    );
  return (
    <div
      className="flex items-center gap-2 rounded-lg border border-line bg-panel p-2 trio:hidden"
      data-selector=""
    >
      {arrow(before, l.previousMilestone, "chevron-left", "plan-m-previous")}
      <button
        type="button"
        popoverTarget="milestone-menu"
        className="milestone-anchor min-h-11 min-w-0 flex-1 rounded-md px-2 py-1 text-left hover:bg-sunk"
        aria-label={l.chooseMilestone}
        id="plan-m-selector"
      >
        {current.id === final ? (
          <span className="block font-semibold">{l.finalChecks}</span>
        ) : (
          <>
            <span className="block text-xs text-grey-ink">
              {fill(l.milestonePlace, { n: at + 1, total: rows.length - 1 })}
            </span>
            <span className="flex items-baseline gap-1.5 font-semibold">
              <code className="text-blue-ink">{current.id}</code>
              <span className="line-clamp-2" data-written="">
                <Inline text={current.text} />
              </span>
            </span>
          </>
        )}
        <span className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-grey-ink">
          <span className="whitespace-nowrap">
            {fill(l.markedOf, { marked: current.marked, total: current.total })}
          </span>
          {current.reopenings > 0 && (
            <span className={`flex items-center gap-1 whitespace-nowrap ${inkClass.amber}`}>
              <Icon name="rotate-ccw" />
              {reopened(l, current.reopenings)}
            </span>
          )}
        </span>
        <progress className="meter mt-1 w-full" max={current.total || 1} value={current.marked} />
      </button>
      {arrow(after, l.nextMilestone, "chevron-right", "plan-m-next")}
      <div
        id="milestone-menu"
        popover="auto"
        className="max-h-[70dvh] w-[min(28rem,calc(100vw-1rem))] overflow-y-auto rounded-md border border-line bg-panel p-1.5 text-ink shadow-lg"
      >
        <input
          type="search"
          value={q}
          onChange={(event) => setQ(event.target.value)}
          placeholder={l.filterSpecs}
          aria-label={l.filterSpecs}
          className="mb-1 min-h-11 w-full rounded-md border border-line bg-panel px-3"
        />
        {matching.length === 0 ? (
          <p className="px-2 py-2 text-sm text-grey-ink">{fill(l.noMilestoneMatch, { q })}</p>
        ) : (
          <ul>
            {matching.map((m) => (
              <li key={m.id}>
                <Link
                  to="/specs/$month/$day/plan"
                  params={chosen.params}
                  search={planAt({ m: m.id, item: undefined, filter: chosen.search.filter })}
                  resetScroll={false}
                  onClick={close}
                  id={`plan-pick-${m.id}`}
                  className="flex min-h-11 items-center gap-2 rounded-md px-2.5 text-sm hover:bg-sunk"
                  data-chosen={m.id === chosen.milestone ? "" : undefined}
                >
                  {m.id !== final && <code className="text-xs text-blue-ink">{m.id}</code>}
                  <span
                    className="min-w-0 flex-1 truncate"
                    data-written={m.id === final ? undefined : ""}
                  >
                    <Inline text={m.text} />
                  </span>
                  <span className="text-xs text-grey-ink">
                    {fill(l.itemsMarked, { marked: m.marked, total: m.total })}
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}

// Checklist is the list of the chosen milestone: its filter with the count of
// each choice, then its tasks, validations and closure checks, each with its
// count. The final checks use the same rows, in one list.
function Checklist({ chosen, item }: { chosen: Chosen; item: Item | undefined }) {
  const l = useLabels();
  const { spec, milestone, rows, visible, search, reopenings } = chosen;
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
      title={
        milestone === final ? (
          l.finalChecks
        ) : (
          <>
            <code translate="no">{milestone}</code> · <span data-written="">{text}</span>
          </>
        )
      }
      id="plan-checklist"
      head="hidden trio:flex"
      aside={fill(l.markedOf, { marked, total: rows.length })}
    >
      <div className="border-b border-line px-3 py-2">
        <div
          role="group"
          aria-label={l.filterItems}
          className="inline-flex flex-wrap gap-1 rounded-md border border-line bg-sunk p-1"
        >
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
                aria-current={current ? "true" : undefined}
                className="flex min-h-11 min-w-11 items-center gap-1.5 rounded px-3 text-sm font-medium text-ink hover:bg-panel desk:min-h-9"
                data-chosen={current ? "" : undefined}
                data-filter={filter}
              >
                {words[filter]} <b data-filter-count="">{counts[filter]}</b>
              </Link>
            );
          })}
        </div>
      </div>
      {visible.length === 0 && (
        <p className="px-4 py-3 text-grey-ink" data-none="">
          {search.filter === "reopened" ? l.noReopenedItem : l.noOpenItem}
        </p>
      )}
      {groups.map((group) => (
        <section key={group.kind ?? final} data-group={group.kind ?? final}>
          {group.kind && (
            <h4 className="flex gap-2 px-4 pt-3 pb-1 text-sm font-semibold">
              {l[groupWords[group.kind]]}
              <span className="font-normal text-grey-ink" data-group-count="">
                {fill(l.itemsMarked, { marked: group.marked, total: group.total })}
              </span>
            </h4>
          )}
          <ul className="space-y-0.5 px-1.5 pb-1.5" data-checklist={milestone}>
            {group.items.map((row) => (
              <li key={row.line}>
                <Row chosen={chosen} row={row} current={row.id !== "" && row.id === item?.id} />
              </li>
            ))}
          </ul>
        </section>
      ))}
    </Panel>
  );
}

function StateIcon({ state }: { state: ItemState }) {
  const l = useLabels();
  const look = looks[state];
  return (
    <span
      className={`flex shrink-0 ${inkClass[look.tone]}`}
      data-state={state}
      data-tone={look.tone}
    >
      <Icon name={look.icon} />
      <span className="sr-only">{l[stateWords[state]]}</span>
    </span>
  );
}

function CriterionChip({ id }: { id: string }) {
  return (
    <code className="rounded bg-blue-ground px-1.5 py-0.5 text-xs text-blue-ink" translate="no">
      {id}
    </code>
  );
}

function ReopenedChip({ n }: { n: number }) {
  const l = useLabels();
  return (
    <span
      className={`inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-xs font-medium ${toneClass.amber}`}
      data-reopened={n}
    >
      <Icon name="rotate-ccw" />
      {reopened(l, n)}
    </span>
  );
}

// Row is an item of the checklist: its mark, its ID, the criteria it declares,
// how often it was reopened, and its text on one line. A final check has no
// ID, so it opens no detail.
function Row({ chosen, row, current }: { chosen: Chosen; row: Item; current: boolean }) {
  const state = stateOf(row, chosen.rows, chosen.reopenings);
  const n = chosen.reopenings[row.id] ?? 0;
  const inner = (
    <>
      <span className="pt-0.5">
        <StateIcon state={state} />
      </span>
      <span className="min-w-0 flex-1">
        {row.id && (
          <span className="flex flex-wrap items-center gap-1.5">
            <code className="text-xs font-semibold">{row.id}</code>
            {row.criteria.map((id) => (
              <CriterionChip key={id} id={id} />
            ))}
            {n > 0 && <ReopenedChip n={n} />}
          </span>
        )}
        <span className="mt-0.5 block truncate" data-written="">
          <Inline text={row.text} />
        </span>
      </span>
    </>
  );
  if (!row.id) {
    return <span className="flex min-h-11 items-start gap-2.5 px-2.5 py-2 text-sm">{inner}</span>;
  }
  return (
    <Link
      to="/specs/$month/$day/plan"
      params={chosen.params}
      search={planAt({ m: chosen.search.m, item: row.id, filter: chosen.search.filter })}
      state={{ fromList: true }}
      resetScroll={false}
      id={`plan-item-${row.id}`}
      className="flex min-h-11 items-start gap-2.5 rounded-md px-2.5 py-2 text-sm text-ink hover:bg-sunk"
      data-chosen={current ? "" : undefined}
      data-plan-item={row.id}
    >
      {inner}
      <span className="self-center text-grey-ink desk:hidden">
        <Icon name="chevron-right" />
      </span>
    </Link>
  );
}

// Detail shows the chosen item: its mark, its text and its line, each
// criterion it declares with its latest result and a way to its trace, and its
// evidence entries in record order. At 760 px and under it is a screen of its
// own, with the way back to the list, its place and the items around it.
function Detail({ chosen, item }: { chosen: Chosen; item: Item }) {
  const l = useLabels();
  const router = useRouter();
  const fromList = useLocation({ select: (location) => location.state.fromList });
  const { spec, params, search } = chosen;
  const state = stateOf(item, chosen.rows, chosen.reopenings);
  const place = placeOf(chosen.visible, item.id);
  const milestone = milestoneOf(item.id);
  const text = spec.records.plan.milestones.find((m) => m.id === milestone)?.text ?? "";
  const entries = entriesOf(item.id, spec.records.plan.events);
  // On a phone the screen of an item takes the place of the list, so a reader
  // who chose the item, or the one before or after it, sees it from its top,
  // with the focus on the way back. The first drawing of a page moves nothing.
  useEffect(() => {
    const control = document.getElementById("plan-back");
    if (
      control &&
      control.getClientRects().length > 0 &&
      document.activeElement !== document.body
    ) {
      window.scrollTo(0, 0);
      control.focus({ preventScroll: true });
    }
  }, [item.id]);
  const back = () => {
    if (fromList) {
      router.history.back();
      return;
    }
    void router.navigate({
      to: "/specs/$month/$day/plan",
      params,
      search: planAt({ m: search.m, item: undefined, filter: search.filter }),
    });
  };
  const step = (id: string | undefined, label: string, which: "previous" | "next") =>
    id ? (
      <Link
        to="/specs/$month/$day/plan"
        params={params}
        search={planAt({ m: search.m, item: id, filter: search.filter })}
        state={{ fromList: fromList === true }}
        replace
        id={`plan-${which}`}
        aria-label={fill(label, { id })}
        className="flex min-h-11 flex-1 items-center justify-center gap-1 rounded-md border border-line bg-panel font-mono text-sm hover:bg-sunk"
      >
        {which === "previous" && <Icon name="chevron-left" />}
        <span translate="no">{id}</span>
        {which === "next" && <Icon name="chevron-right" />}
      </Link>
    ) : (
      <span className="flex-1" />
    );
  return (
    <div className="space-y-3">
      <div className="flex items-center gap-2 desk:hidden">
        <button
          type="button"
          onClick={back}
          id="plan-back"
          aria-label={l.backToList}
          className="flex min-h-11 min-w-0 flex-1 items-center gap-1 rounded-md px-1 text-left font-semibold text-blue-ink hover:bg-sunk"
        >
          <Icon name="chevron-left" />
          <code>{milestone}</code>
          <span className="truncate" data-written="">
            · {text}
          </span>
        </button>
        {place && (
          <span className="shrink-0 text-sm text-grey-ink" data-place={place.index}>
            {fill(l.itemPlace, { n: place.index, total: place.total })}
          </span>
        )}
      </div>
      <Panel
        title={
          <>
            <span translate="no">{item.id}</span> ·{" "}
            <Phrase
              label={l[`kind${kindOf(item.id)}`]}
              values={{ milestone: <span translate="no">{milestone}</span> }}
            />
          </>
        }
        id="plan-detail"
        head="flex flex-wrap"
        aside={
          <span className="flex items-center gap-2 whitespace-nowrap">
            <span
              className={`inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-sm font-medium ${toneClass[looks[state].tone]}`}
              data-item-state={state}
            >
              <Icon name={looks[state].icon} />
              {l[stateWords[state]]}
            </span>
            <Link
              to="/specs/$month/$day/read/$record"
              params={{ ...params, record: "plan" }}
              search={{ line: item.line }}
              className="inline-flex min-h-11 items-center font-mono text-sm text-blue-ink desk:min-h-0"
              id="plan-detail-read"
              translate="no"
            >
              plan.md L{item.line}
            </Link>
          </span>
        }
      >
        <div className="space-y-3 px-4 py-3" data-detail={item.id}>
          <p className="leading-snug font-semibold" data-written="">
            <Inline text={item.text} />
          </p>
          {item.criteria.length === 0 ? (
            <p className="text-sm text-grey-ink" data-no-criterion="">
              {l.noCriterionDeclared}
            </p>
          ) : (
            item.criteria.map((id) => <Proves key={id} spec={spec} params={params} id={id} />)
          )}
          <History item={item} entries={entries} params={params} />
        </div>
      </Panel>
      <div className="flex gap-2 desk:hidden" data-steps="">
        {step(place?.previous, l.previousItem, "previous")}
        {step(place?.next, l.nextItem, "next")}
      </div>
    </div>
  );
}

// Proves shows a criterion an item declares: its text, the result the latest
// completed evaluation gave it with the revision of that evaluation, and the
// way to its trace.
function Proves({ spec, params, id }: { spec: Spec; params: SpecParams; id: string }) {
  const l = useLabels();
  const passage = spec.records.requirements.criteria.find((criterion) => criterion.id === id);
  const result = latestResult(spec, id);
  return (
    <div className="space-y-1.5 rounded-md border border-line bg-sunk px-3 py-2.5" data-proves={id}>
      <div className="flex flex-wrap items-center gap-2 text-sm">
        <span className="text-grey-ink">{l.proves}</span>
        <CriterionChip id={id} />
        {result ? (
          <span className="ml-auto flex items-center gap-1.5" data-result={result.status}>
            <Mark token={result.status} look={lookOf(result.status)} />
            <span className="text-grey-ink">
              <Phrase
                label={l.atRevision}
                values={{
                  revision: (
                    <code translate="no" title={result.revision}>
                      {shortRevision(result.revision)}
                    </code>
                  ),
                }}
              />
            </span>
          </span>
        ) : null}
      </div>
      {!result && (
        <p className="text-sm text-grey-ink" data-result="">
          {l.noResult}
        </p>
      )}
      {passage ? (
        <p className="text-sm desk:line-clamp-2" data-written="">
          <Inline text={passage.text} />
        </p>
      ) : (
        <p className="text-sm text-grey-ink">{l.notDeclared}</p>
      )}
      <Link
        to="/specs/$month/$day/trace"
        params={params}
        search={{ ac: id }}
        id={`plan-trace-${id}`}
        className="inline-flex min-h-11 items-center gap-1 text-sm font-semibold text-blue-ink hover:underline desk:min-h-6"
      >
        <Phrase label={l.followInTrace} values={{ id: <span translate="no">{id}</span> }} />
        <Icon name="chevron-right" />
      </Link>
    </div>
  );
}

// History lists the entries that name an item on a line of time, oldest first.
// The reason of a reopening is shown in full; a longer entry opens on request.
function History({ item, entries, params }: { item: Item; entries: Event[]; params: SpecParams }) {
  const l = useLabels();
  return (
    <section aria-labelledby="plan-history" className="pt-1">
      <div className="flex items-baseline gap-2">
        <h4
          id="plan-history"
          className="text-xs font-semibold tracking-wider text-grey-ink uppercase"
        >
          {l.history}
        </h4>
        {entries.length > 0 && (
          <span className="text-xs text-grey-ink">
            {entries.length === 1 ? l.oneEntry : fill(l.entriesOldestFirst, { n: entries.length })}
          </span>
        )}
      </div>
      {entries.length === 0 ? (
        <p className="pt-1 text-sm text-grey-ink" data-no-entry="">
          {l.noEntryForItem}
        </p>
      ) : (
        <ol className="pt-2" data-history={item.id}>
          {entries.map((entry, i) => (
            <Entry
              key={entry.line}
              entry={entry}
              item={item}
              params={params}
              last={i === entries.length - 1}
            />
          ))}
        </ol>
      )}
    </section>
  );
}

function Entry({
  entry,
  item,
  params,
  last,
}: {
  entry: Event;
  item: Item;
  params: SpecParams;
  last: boolean;
}) {
  const l = useLabels();
  const [whole, setWhole] = useState(false);
  const [overflows, setOverflows] = useState(false);
  const shown = useRef<HTMLParagraphElement>(null);
  const look = lookOf(entry.action);
  const others = entry.ids.filter((id) => id !== item.id);
  // The reason of a reopening is always whole. Another entry shows two lines,
  // and offers the rest only when its text, at the width it has, needs more.
  const reopening = entry.action === "Reopened";
  const clamped = !reopening && !whole;
  useLayoutEffect(() => {
    const text = shown.current;
    if (!text || !clamped) return;
    const measure = () => setOverflows(text.scrollHeight > text.clientHeight + 1);
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(text);
    return () => observer.disconnect();
  }, [clamped]);
  const long = whole || (clamped && overflows);
  return (
    <li className="flex gap-2.5" data-item-entry={entry.line}>
      <span className={`flex flex-col items-center ${inkClass[look.tone]}`}>
        {/* Level with the first line, which a phone makes 44 px tall for the touch. */}
        <span className="flex h-11 items-center desk:h-6">
          <Icon name={look.icon} />
        </span>
        {!last && <span className="mt-1 w-px flex-1 bg-line" />}
      </span>
      <div className={`min-w-0 flex-1 space-y-1 ${last ? "" : "pb-2.5"}`}>
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
          <b className={inkClass[look.tone]} translate="no">
            {entry.action}
          </b>
          <span className="text-grey-ink" translate="no">
            {entry.date}
          </span>
          {/* On a phone the phase and the revision take a line of their own. */}
          <span className="order-last flex basis-full items-center gap-2 desk:order-none desk:basis-auto">
            <code className="rounded bg-sunk px-1.5 py-0.5 text-xs">{entry.phase}</code>
            <code className="text-xs text-grey-ink" title={entry.revision}>
              {shortRevision(entry.revision)}
            </code>
          </span>
          <Link
            to="/specs/$month/$day/read/$record"
            params={{ ...params, record: "plan" }}
            search={{ line: entry.line }}
            className="ml-auto inline-flex min-h-11 min-w-11 items-center justify-end font-mono text-xs text-blue-ink desk:min-h-0 desk:min-w-0"
            translate="no"
          >
            L{entry.line}
          </Link>
        </div>
        <p
          className={`text-sm whitespace-pre-line ${clamped ? "line-clamp-2" : ""}`}
          data-written=""
          data-entry-text=""
          ref={shown}
        >
          <Inline text={entry.text} />
        </p>
        <div className="flex flex-wrap items-center gap-x-3 text-xs text-grey-ink">
          {long && (
            <button
              type="button"
              onClick={() => setWhole(!whole)}
              aria-expanded={whole}
              className="min-h-11 rounded-md border border-line px-2 font-medium text-blue-ink hover:bg-sunk desk:min-h-7"
            >
              {whole ? l.showLess : l.showWholeEntry}
            </button>
          )}
          {others.length > 0 && (
            <span>
              {others.length > 3 ? (
                fill(l.recordedWithMany, { n: others.length })
              ) : (
                <Phrase
                  label={l.recordedWith}
                  values={{ ids: <code translate="no">{others.join(", ")}</code> }}
                />
              )}
            </span>
          )}
        </div>
      </div>
    </li>
  );
}
