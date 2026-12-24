import { Link } from "@tanstack/react-router";
import { HeadTabLabel, HeadTabs, headTab } from "../../components/head-tabs";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { logShown } from "../../domain/log";
import { count, fill, useLabels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { evidenceAt } from "../../navigation/search";
import { DeclarationPill } from "../../spec/marks";
import { PickMenu, pickLink } from "../../spec/pick-menu";
import { narrowedTo, type Chosen } from "./selection";

// Filters is the head of the log: a tab for each word the record writes, then
// the milestone and the finding that narrow the list, and what they leave of
// it. The bar of the two reaches the edges of the panel, where the menu opens.
// A choice that holds no entry is drawn faint and leads nowhere.
export function Filters({ chosen }: { chosen: Chosen }) {
  const { tabs, milestones, findings, search, rows } = chosen;
  return (
    <>
      {tabs.length > 0 ? <Words chosen={chosen} /> : <Total chosen={chosen} />}
      {(milestones.length > 0 || findings !== undefined) && (
        <div
          className="menu-anchor -mx-px flex items-center justify-between gap-x-3 border-b border-line px-[calc(1rem+1px)] py-1.5 desk:min-h-14"
          data-log-filters=""
        >
          {milestones.length > 0 && <Milestones chosen={chosen} />}
          {findings !== undefined && <Findings chosen={chosen} n={findings} />}
        </div>
      )}
      {(search.group || search.links || search.item || rows.length === 0) && (
        <Narrowed chosen={chosen} />
      )}
    </>
  );
}

function Words({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { spec, params, search, tabs } = chosen;
  const all = logShown(
    spec.records.execution.events,
    evidenceAt(search, { action: undefined }),
  ).length;
  const choices = [
    { value: undefined, count: all },
    ...tabs.map((each) => ({ ...each, value: each.value as string | undefined })),
  ];
  return (
    <HeadTabs label={l.result} data="action">
      {choices.map(({ value, count: n }, i) => {
        const on = search.action === value;
        const label = (
          <HeadTabLabel name={value ? statusLabel(l, value) : l.allEntries} n={n} current={on} />
        );
        const common = {
          id: value ? `evidence-action-${i - 1}` : "evidence-action-all",
          className: headTab(on, choices.length),
          "data-action": value ?? "all",
        };
        return (
          <li key={value ?? "all"}>
            {n === 0 && !on ? (
              <span {...common}>{label}</span>
            ) : (
              <Link
                to="/specs/$month/$day/evidence"
                params={params}
                search={narrowedTo(chosen, { action: value })}
                state={{ fromList: true }}
                resetScroll={false}
                activeOptions={{ exact: true, includeSearch: true }}
                aria-current={on ? "true" : undefined}
                {...common}
              >
                {label}
              </Link>
            )}
          </li>
        );
      })}
    </HeadTabs>
  );
}

// Total stands in place of the tabs of a log whose entries all write the same
// word, and says that word once for them.
function Total({ chosen: { spec, words } }: { chosen: Chosen }) {
  const l = useLabels();
  return (
    <p className="flex min-h-13 items-center justify-between gap-x-3 border-b border-line px-4 text-sm">
      <span className="font-semibold">
        {count(l, "entries", spec.records.execution.events.length)}
      </span>
      {words[0] && <span className="text-muted">{statusLabel(l, words[0].value)}</span>}
    </p>
  );
}

const control =
  "inline-flex min-h-target items-center gap-1.5 rounded-control border border-line px-2.5 text-sm font-medium whitespace-nowrap desk:min-h-8";

interface MilestoneChoice {
  id: string;
  text: string;
  value: string | undefined;
  n: number;
}

// Milestones is the milestone the log is narrowed to, and the menu that
// chooses it.
function Milestones({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { spec, params, search, milestones } = chosen;
  const rows: MilestoneChoice[] = [
    {
      id: "all",
      text: l.allMilestones,
      value: undefined,
      n: logShown(spec.records.execution.events, evidenceAt(search, { group: undefined })).length,
    },
    ...milestones.map(({ value, count: n }) => ({
      id: value,
      text: titleOf(chosen, value) ?? l.finalChecks,
      value,
      n,
    })),
  ];
  return (
    <>
      <button
        type="button"
        popoverTarget="evidence-milestones"
        id="evidence-milestone"
        className={`${control} min-w-0 cursor-pointer hover:bg-hover`}
        data-chosen={search.group ? "" : undefined}
      >
        <span className="truncate caps-middle">
          {search.group ? (
            <>
              <span className="sr-only">{l.milestone}: </span>
              {search.group === "FINAL" ? l.finalChecks : <code>{search.group}</code>}
            </>
          ) : (
            l.allMilestones
          )}
        </span>
        <Icon name="chevron-down" />
      </button>
      <PickMenu id="evidence-milestones" rows={rows} apart="FINAL">
        {(row, close) => {
          const on = row.value === search.group;
          const common = {
            id: `evidence-group-${row.id}`,
            "data-group": row.id,
            "data-chosen": on ? "" : undefined,
          };
          return row.n === 0 && !on ? (
            <span className={`${pickLink} hover:bg-transparent`} {...common}>
              <MilestoneRow row={row} />
            </span>
          ) : (
            <Link
              to="/specs/$month/$day/evidence"
              params={params}
              search={narrowedTo(chosen, { group: row.value })}
              state={{ fromList: true }}
              resetScroll={false}
              activeOptions={{ exact: true, includeSearch: true }}
              aria-current={on ? "true" : undefined}
              onClick={close}
              className={pickLink}
              {...common}
            >
              <MilestoneRow row={row} />
            </Link>
          );
        }}
      </PickMenu>
    </>
  );
}

function MilestoneRow({ row: { id, text, value, n } }: { row: MilestoneChoice }) {
  const milestone = value !== undefined && value !== "FINAL";
  return (
    <span
      className={`grid grid-cols-[1.75rem_minmax(0,1fr)_auto] items-baseline gap-x-2.5 ${n === 0 ? "text-muted" : ""}`}
    >
      {milestone && (
        <code className="text-xs font-semibold" translate="no">
          {id}
        </code>
      )}
      <span
        className={`min-w-0 break-words ${milestone ? "" : "col-span-2"}`}
        data-written={milestone ? "" : undefined}
      >
        <Inline text={text} />
      </span>
      <span className="text-muted" data-filter-count="">
        {n}
      </span>
    </span>
  );
}

function titleOf({ spec }: Chosen, milestone: string): string | undefined {
  return spec.records.plan.milestones.find(({ id }) => id === milestone)?.text;
}

function Findings({ chosen, n }: { chosen: Chosen; n: number }) {
  const l = useLabels();
  const on = chosen.search.links === "finding";
  const label = (
    <>
      <Icon name="flag" />
      <span className="caps-middle">{l.withFindings}</span>
      <b className="caps-middle font-semibold" data-filter-count="">
        {n}
      </b>
    </>
  );
  const common = { id: "evidence-links", "data-links": "finding" };
  return n === 0 && !on ? (
    <span className={`${control} shrink-0 text-muted`} {...common}>
      {label}
    </span>
  ) : (
    <Link
      to="/specs/$month/$day/evidence"
      params={chosen.params}
      search={narrowedTo(chosen, { links: on ? undefined : "finding" })}
      state={{ fromList: true }}
      resetScroll={false}
      activeOptions={{ exact: true, includeSearch: true }}
      aria-current={on ? "true" : undefined}
      className={`${control} shrink-0 text-ink hover:bg-hover`}
      data-chosen={on ? "" : undefined}
      {...common}
    >
      {label}
    </Link>
  );
}

// Narrowed says what the list is about while a milestone, a finding or an item
// narrows it, how much of the log that is, and leads back to every entry.
function Narrowed({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { spec, params, search, rows } = chosen;
  const { plan, execution } = spec.records;
  const item = [...plan.items, ...plan.final].find(({ id }) => id === search.item);
  const milestone = search.group && titleOf(chosen, search.group);
  return (
    <div className="space-y-1 border-b border-line bg-sunk px-4 py-2 text-sm" data-narrowed="">
      {milestone && (
        <p className="font-medium break-words" data-written="">
          <Inline text={milestone} />
        </p>
      )}
      {search.item && (
        <p className="flex items-center gap-x-2.5" data-item-filter={search.item}>
          <DeclarationPill id={search.item} size="sm" />
          {item && (
            <span className="min-w-0 flex-1 font-medium break-words" data-written="">
              <Inline text={item.text} />
            </span>
          )}
          <Link
            to="/specs/$month/$day/evidence"
            params={params}
            search={evidenceAt(search, { item: undefined })}
            state={{ fromList: true }}
            resetScroll={false}
            id="evidence-item-clear"
            activeOptions={{ exact: true, includeSearch: true }}
            aria-label={l.clearItem}
            title={l.clearItem}
            className="-mr-2 ml-auto flex size-target shrink-0 items-center justify-center rounded-control text-accent hover:bg-hover desk:size-7"
          >
            <Icon name="x" />
          </Link>
        </p>
      )}
      <p className="flex flex-wrap items-center justify-between gap-x-3">
        <span className="text-muted" data-log-count="">
          {fill(l.shown, {
            n: rows.length,
            total: count(l, "entries", execution.events.length),
          })}
        </span>
        <Link
          to="/specs/$month/$day/evidence"
          params={params}
          search={evidenceAt({}, { entry: search.entry, order: search.order })}
          state={{ fromList: true }}
          resetScroll={false}
          id="evidence-every"
          activeOptions={{ exact: true, includeSearch: true }}
          className="inline-flex min-h-target items-center font-medium text-accent hover:underline desk:min-h-0"
        >
          {l.showEveryEntry}
        </Link>
      </p>
    </div>
  );
}
