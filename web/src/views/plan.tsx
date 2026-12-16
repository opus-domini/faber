import { Link, useLocation, useRouter, useSearch } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import type { Event, Item, Spec } from "../api.gen";
import { ClampToggle, useClamp } from "../components/clamp";
import { Icon } from "../components/icons";
import { Inline } from "../components/inline";
import { DetailColumn, pinned, rowText } from "../components/layout";
import { Mark } from "../components/mark";
import { Notice } from "../components/notice";
import { Heading, Panel } from "../components/panel";
import { Segments, filterBar, segment } from "../components/segments";
import { inkClass, lookOf } from "../components/states";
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
  type Kind,
  type PlanFilter,
  type Reopenings,
} from "../domain/checklist";
import { locks, milestoneOf, shortRevision } from "../domain/facts";
import { count, fill, useLabels, type Labels } from "../i18n/labels";
import { Phrase } from "../i18n/phrase";
import { useNavigation, useReveal } from "../navigation/place";
import { BackRow, useScreen } from "../navigation/screen";
import { planAt, type PlanSearch } from "../navigation/search";
import { useTitle } from "../navigation/title";
import { useSpec, type SpecParams } from "../spec/context";
import { LineLink } from "../spec/line-link";
import { Locked } from "../spec/locks";
import { CriterionChip, ReopenedChip, StateChip, StateIcon, reopened } from "../spec/marks";
import { nestedLists, type Nested } from "../spec/nested";
import { Lists } from "../spec/record-content";
import { Timeline } from "../spec/timeline";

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
  nested: Map<number, Nested>;
}

// Plan shows the index of the milestones, the checklist of the chosen one and
// the detail of an item, side by side when the view has 69.5rem: the index
// takes 15rem, and the checklist and the detail 420 px each. With less room
// the index is a selector above the checklist, and at 760 px and under the
// item is a screen of its own. Each choice is an entry of the history. On a
// desk, a milestone opens its first open item when the address names none,
// or its first item when all are marked; the final checks open none, for
// they have no detail, and take the whole width.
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
  const visible = shown(rows, search.filter, reopenings);
  const chosen: Chosen = {
    spec,
    params,
    search,
    milestone,
    rows,
    visible,
    reopenings,
    nested: nestedLists(plan.html),
  };
  const lone = milestone === final;
  const opened = item ?? (lone ? undefined : (visible.find((each) => !each.checked) ?? visible[0]));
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
      <div className="@container">
        <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-2 @plan:grid-cols-[15rem_minmax(0,1fr)_minmax(0,1fr)]">
          <div className={`hidden @plan:block ${pinned}`}>
            <Index chosen={chosen} />
          </div>
          <div
            className={`min-w-0 space-y-3 ${opened ? "" : "desk:col-span-2"} ${item ? "hidden desk:block" : ""}`}
            data-list-column=""
          >
            <Selector chosen={chosen} />
            <Checklist chosen={chosen} item={opened} implicit={!item} />
          </div>
          {opened && (
            <DetailColumn choice={opened.id} implicit={!item}>
              <Detail chosen={chosen} item={opened} />
            </DetailColumn>
          )}
        </div>
      </div>
    </main>
  );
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

const milestoneLink =
  "block min-h-target rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover";

// MilestoneLabel is a milestone as the index and the menu of the selector
// show it: its ID, its whole title, its progress and its reopenings.
function MilestoneLabel({ m }: { m: MilestoneRow }) {
  const l = useLabels();
  return (
    <>
      <span className="flex items-baseline gap-2">
        {m.id === final ? (
          <Icon name="list-checks" />
        ) : (
          <code className="text-xs text-accent">{m.id}</code>
        )}
        <span
          className="min-w-0 flex-1 font-medium break-words"
          data-written={m.id === final ? undefined : ""}
        >
          <Inline text={m.text} />
        </span>
      </span>
      <span className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-muted">
        <progress className="meter w-12" max={m.total || 1} value={m.marked} aria-hidden="true" />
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
    </>
  );
}

// Index lists the milestones with their progress, and the final checks apart.
// The chosen one is brought into sight in its column.
function Index({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { revealInColumn } = useNavigation();
  const rows = milestoneRows(chosen.spec, l);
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

// Selector stands in place of the index under 69.5rem: the chosen milestone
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
        <progress
          className="meter mt-1 w-full"
          max={current.total || 1}
          value={current.marked}
          aria-hidden="true"
        />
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

// Checklist is the list of the chosen milestone: its filter with the count of
// each choice, then its tasks, validations and closure checks, each with its
// count. The final checks use the same rows, in one list.
function Checklist({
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
      <span className="min-w-0 flex-1">
        {row.id && (
          <span className="flex flex-wrap items-center gap-1.5">
            <code className="text-xs font-semibold">{row.id}</code>
            {row.criteria.map((id) => (
              <CriterionChip key={id} id={id} />
            ))}
            {n > 0 && <ReopenedChip n={n} />}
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
            {nested && (
              <span
                className="record mt-1 block"
                data-nested=""
                dangerouslySetInnerHTML={{ __html: nested.html }}
              />
            )}
          </>
        )}
      </span>
    </>
  );
  if (!row.id) {
    return (
      <span className="flex min-h-target items-start gap-2.5 px-2.5 py-2 text-sm">{inner}</span>
    );
  }
  return (
    <Link
      to="/specs/$month/$day/plan"
      params={chosen.params}
      search={planAt({ m: chosen.search.m, item: row.id, filter: chosen.search.filter })}
      state={{ fromList: true }}
      resetScroll={false}
      id={`plan-item-${row.id}`}
      className="flex min-h-target items-start gap-2.5 rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover"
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
  const nested = chosen.nested.get(item.line);
  useScreen("plan-back", item.id);
  const toList = () =>
    void router.navigate({
      to: "/specs/$month/$day/plan",
      params,
      search: planAt({ m: search.m, item: undefined, filter: search.filter }),
    });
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
        className="flex min-h-target flex-1 items-center justify-center gap-1 rounded-control border border-line bg-panel font-mono text-sm hover:bg-hover"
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
      <BackRow
        id="plan-back"
        label={l.backToList}
        toList={toList}
        place={
          place && {
            index: place.index,
            text: fill(l.itemPlace, { n: place.index, total: place.total }),
          }
        }
      >
        <code>{milestone}</code>
        <span className="truncate" data-written="">
          · {text}
        </span>
      </BackRow>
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
        aside={
          <span className="flex items-center gap-2 whitespace-nowrap">
            <StateChip state={state} />
            <LineLink params={params} record="plan" line={item.line} id="plan-detail-read" />
          </span>
        }
      >
        <div className="space-y-4 px-4 py-3" data-detail={item.id}>
          <div className="space-y-2">
            <p className="max-w-measure leading-relaxed break-words" data-written="">
              <Inline text={item.text} />
            </p>
            <Lists lists={nested} />
          </div>
          {item.criteria.length === 0 ? (
            <p className="text-sm text-muted" data-no-criterion="">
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
  const clamp = useClamp<HTMLParagraphElement>();
  return (
    <div
      className="space-y-1.5 rounded-control border border-line bg-sunk px-3 py-2.5"
      data-proves={id}
    >
      <div className="flex flex-wrap items-center gap-2 text-sm">
        <span className="text-muted">{l.proves}</span>
        <CriterionChip id={id} />
        {result ? (
          <span className="ml-auto flex items-center gap-1.5" data-result={result.status}>
            <Mark token={result.status} look={lookOf(result.status)} />
            <span className="text-muted">
              <Phrase
                label={l.atRevision}
                values={{
                  revision: (
                    <code className="text-xs" translate="no" title={result.revision}>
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
        <p className="text-sm text-muted" data-result="">
          {l.noResult}
        </p>
      )}
      {passage ? (
        <>
          <p className={`text-sm break-words ${clamp.className}`} data-written="" ref={clamp.ref}>
            <Inline text={passage.text} />
          </p>
        </>
      ) : (
        <p className="text-sm text-muted">{l.notDeclared}</p>
      )}
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
        {passage && clamp.offered && (
          <ClampToggle clamp={clamp} less={l.showLess} more={l.showWholeCriterion} />
        )}
        <Link
          to="/specs/$month/$day/trace"
          params={params}
          search={{ ac: id }}
          id={`plan-trace-${id}`}
          className="inline-flex min-h-target items-center gap-1 text-sm font-semibold text-accent hover:underline desk:min-h-6"
        >
          <Phrase label={l.followInTrace} values={{ id: <span translate="no">{id}</span> }} />
          <Icon name="chevron-right" />
        </Link>
      </div>
    </div>
  );
}

// History lists the entries that name an item on a line of time, oldest first.
// The reason of a reopening is shown in full; a longer entry opens on request.
function History({ item, entries, params }: { item: Item; entries: Event[]; params: SpecParams }) {
  const l = useLabels();
  return (
    <section aria-labelledby="plan-history">
      <Heading
        id="plan-history"
        title={l.history}
        aside={
          entries.length === 0
            ? undefined
            : entries.length === 1
              ? l.oneEntry
              : fill(l.entriesOldestFirst, { n: entries.length })
        }
      />
      {entries.length === 0 ? (
        <p className="pt-1 text-sm text-muted" data-no-entry="">
          {l.noEntryForItem}
        </p>
      ) : (
        <div className="pt-2">
          <Timeline entries={entries} item={item.id} params={params} />
        </div>
      )}
    </section>
  );
}
