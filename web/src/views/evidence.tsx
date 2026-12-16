import { Link, useRouter, useSearch } from "@tanstack/react-router";
import type { Event, Spec } from "../api.gen";
import { kindOf, stateOf } from "../checklist";
import { locks, milestoneOf, shortRevision } from "../facts";
import { Locked, useSpec, type SpecParams } from "../frame";
import { Icon } from "../icons";
import { count, fill, useLabels } from "../labels";
import { choicesOf, earlierOn, logShown, type LogFilter, type LogKey } from "../log";
import { Action, CriterionChip, StateIcon } from "../marks";
import { Inline, Notice, Panel, Phrase, useTitle } from "../parts";
import { BackRow, useScreen } from "../screen";
import { evidenceAt, type EvidenceSearch } from "../search";

interface Chosen {
  spec: Spec;
  params: SpecParams;
  search: EvidenceSearch;
  filter: LogFilter;
  rows: Event[];
}

// The columns of a row of the log from 1160 px; under that the revision gives
// its room to the text, and at 760 px and under a row takes two lines.
const columns =
  "desk:grid desk:grid-cols-[3.5rem_8.5rem_minmax(6rem,9rem)_minmax(5rem,7rem)_minmax(0,1fr)] desk:items-center desk:gap-x-3 trio:grid-cols-[3.5rem_8.5rem_minmax(6rem,9rem)_minmax(5rem,7rem)_6.5rem_minmax(0,1fr)]";

// Evidence shows the entries of the plan as a table in record order, under a
// filter of phase and one of action, and the chosen entry beside it. At 760 px
// and under the entry is a screen of its own.
export function Evidence() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/evidence" });
  useTitle(l.evidence, spec.title);
  if (locks(spec).evidence) {
    return <Locked title={l.evidence} />;
  }
  const events = spec.records.plan.events;
  const filter: LogFilter = {
    ...(search.phase !== undefined ? { phase: search.phase } : {}),
    ...(search.action !== undefined ? { action: search.action } : {}),
  };
  const chosen: Chosen = { spec, params, search, filter, rows: logShown(events, filter) };
  const entry = search.entry ? events.find((e) => e.line === search.entry) : undefined;
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.evidence}
      </h2>
      {search.entry && !entry && (
        <Notice data="missing">
          <Phrase label={l.noEntry} values={{ line: search.entry }} />
        </Notice>
      )}
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-[minmax(0,1fr)_minmax(20rem,24rem)] trio:grid-cols-[minmax(0,1fr)_minmax(24rem,32rem)]">
        <div className={`min-w-0 ${entry ? "hidden desk:block" : ""}`} data-list-column="">
          <Log chosen={chosen} current={entry} />
        </div>
        <div
          className={`min-w-0 desk:sticky desk:top-4 desk:max-h-[calc(100dvh-2rem)] desk:overflow-y-auto ${entry ? "" : "hidden desk:block"}`}
          data-detail-column=""
        >
          {entry ? (
            <EntryDetail chosen={chosen} entry={entry} />
          ) : (
            <Panel title={l.entry} id="evidence-entry">
              <p className="px-4 py-3 text-grey-ink">{l.chooseEntry}</p>
            </Panel>
          )}
        </div>
      </div>
    </main>
  );
}

// Filter is one of the two filters: All, then each value the record writes
// with the entries it holds under the other filter.
function Filter({ chosen, by }: { chosen: Chosen; by: LogKey }) {
  const l = useLabels();
  const { spec, params, search, filter } = chosen;
  const { all, choices } = choicesOf(spec.records.plan.events, by, filter);
  const none = by === "phase" ? l.noPhase : l.noAction;
  const link = (value: string | undefined, label: string, n: number, id: string) => {
    const on = filter[by] === value;
    return (
      <Link
        key={id}
        to="/specs/$month/$day/evidence"
        params={params}
        search={evidenceAt({
          entry: search.entry,
          phase: by === "phase" ? value : search.phase,
          action: by === "action" ? value : search.action,
        })}
        resetScroll={false}
        id={id}
        aria-current={on ? "true" : undefined}
        className="flex min-h-11 items-center gap-1.5 rounded px-3 text-sm font-medium whitespace-nowrap text-ink hover:bg-panel desk:min-h-9"
        data-chosen={on ? "" : undefined}
        {...{ [`data-${by}`]: value ?? "all" }}
      >
        {value === undefined || value === "" ? label : <span translate="no">{label}</span>}
        <b data-filter-count="">{n}</b>
      </Link>
    );
  };
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="text-sm text-grey-ink" id={`evidence-${by}-label`}>
        {by === "phase" ? l.phase : l.action}
      </span>
      <span
        role="group"
        aria-labelledby={`evidence-${by}-label`}
        className="flex flex-wrap rounded-md bg-sunk p-0.5"
        data-log-filter={by}
      >
        {link(undefined, l.filterAll, all, `evidence-${by}-all`)}
        {choices.map((c, i) =>
          link(c.value, c.value === "" ? none : c.value, c.count, `evidence-${by}-${i}`),
        )}
      </span>
    </div>
  );
}

// Log is the table of the entries the filters keep, in record order.
function Log({ chosen, current }: { chosen: Chosen; current: Event | undefined }) {
  const l = useLabels();
  const { spec, params, search, rows } = chosen;
  const events = spec.records.plan.events;
  return (
    <Panel
      title={l.evidence}
      id="evidence-log"
      aside={
        <span data-log-count="">
          {fill(l.shown, { n: rows.length, total: count(l, "entries", events.length) })}
        </span>
      }
    >
      <div className="space-y-2 border-b border-line px-4 py-2.5">
        <Filter chosen={chosen} by="phase" />
        <Filter chosen={chosen} by="action" />
      </div>
      {rows.length === 0 ? (
        <div className="space-y-2 px-4 py-3 text-sm" data-none="">
          <p className="text-grey-ink">{l.noEntryMatch}</p>
          <Link
            to="/specs/$month/$day/evidence"
            params={params}
            search={evidenceAt({ entry: search.entry, phase: undefined, action: undefined })}
            resetScroll={false}
            className="inline-flex min-h-11 items-center font-medium text-blue-ink hover:underline desk:min-h-0"
          >
            {l.showEveryEntry}
          </Link>
        </div>
      ) : (
        <>
          <div
            aria-hidden="true"
            className={`hidden border-b border-line bg-sunk px-4 py-2 text-xs font-semibold text-grey-ink ${columns}`}
          >
            <span>{l.line}</span>
            <span>{l.action}</span>
            <span>{l.items}</span>
            <span>{l.phase}</span>
            <span className="hidden trio:block">{l.revision}</span>
            <span>{l.whatWasVerified}</span>
          </div>
          <ol data-log="">
            {rows.map((event) => (
              <li key={event.line} className="border-b border-line last:border-b-0">
                <Row chosen={chosen} event={event} current={event === current} />
              </li>
            ))}
          </ol>
        </>
      )}
    </Panel>
  );
}

function Row({ chosen, event, current }: { chosen: Chosen; event: Event; current: boolean }) {
  const l = useLabels();
  const { params, search } = chosen;
  return (
    <Link
      to="/specs/$month/$day/evidence"
      params={params}
      search={evidenceAt({ entry: event.line, phase: search.phase, action: search.action })}
      state={{ fromList: true }}
      resetScroll={false}
      id={`evidence-entry-${event.line}`}
      className={`flex min-h-11 flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2 text-sm text-ink hover:bg-sunk ${columns}`}
      data-chosen={current ? "" : undefined}
      data-entry={event.line}
    >
      <code className="font-semibold text-blue-ink" translate="no">
        L{event.line}
      </code>
      <span>
        <Action action={event.action} />
      </span>
      <code className="truncate text-xs" translate="no">
        {event.ids.length === 1
          ? event.ids[0]
          : event.ids.length > 1 &&
            `${milestoneOf(event.ids[0]!)} · ${count(l, "items", event.ids.length)}`}
      </code>
      <span>
        {event.phase && (
          <code className="rounded bg-sunk px-1.5 py-0.5 text-xs">{event.phase}</code>
        )}
      </span>
      <code className="hidden truncate text-xs text-grey-ink trio:block" title={event.revision}>
        {shortRevision(event.revision)}
      </code>
      <span className="w-full min-w-0 truncate text-grey-ink desk:w-auto" data-written="">
        <Inline text={event.text} />
      </span>
    </Link>
  );
}

// EntryDetail shows one entry whole, with the items it names, each leading to
// the Plan, and the entries before it on those items.
function EntryDetail({ chosen, entry }: { chosen: Chosen; entry: Event }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, search, rows } = chosen;
  const plan = spec.records.plan;
  const at = rows.indexOf(entry);
  const earlier = earlierOn(entry, plan.events).slice(0, 4);
  useScreen("evidence-back", String(entry.line));
  const toList = () =>
    void router.navigate({
      to: "/specs/$month/$day/evidence",
      params,
      search: evidenceAt({ entry: undefined, phase: search.phase, action: search.action }),
    });
  return (
    <div className="space-y-3">
      <BackRow
        id="evidence-back"
        label={l.backToEvidence}
        toList={toList}
        place={
          at >= 0
            ? { index: at + 1, text: fill(l.entryPlace, { n: at + 1, total: rows.length }) }
            : undefined
        }
      >
        {l.evidence}
      </BackRow>
      <Panel
        title={l.entry}
        id="evidence-entry"
        aside={
          <Link
            to="/specs/$month/$day/read/$record"
            params={{ ...params, record: "plan" }}
            search={{ line: entry.line }}
            id="evidence-entry-read"
            className="inline-flex min-h-11 items-center font-mono text-sm text-blue-ink desk:min-h-0"
            translate="no"
          >
            plan.md L{entry.line}
          </Link>
        }
      >
        <div className="space-y-4 px-4 py-3" data-entry-detail={entry.line}>
          <div className="flex flex-wrap items-center gap-2 text-sm">
            <Action action={entry.action} />
            {entry.date && (
              <span className="text-grey-ink" translate="no">
                {entry.date}
              </span>
            )}
            {entry.phase && (
              <code className="rounded bg-sunk px-1.5 py-0.5 text-xs">{entry.phase}</code>
            )}
            {entry.revision && (
              <code className="text-xs text-grey-ink" title={entry.revision}>
                {shortRevision(entry.revision)}
              </code>
            )}
          </div>
          <section aria-labelledby="evidence-items" className="space-y-2">
            <h4
              id="evidence-items"
              className="text-xs font-semibold tracking-wider text-grey-ink uppercase"
            >
              {l.itemsItNames}
            </h4>
            {entry.ids.length === 0 ? (
              <p className="text-sm text-grey-ink" data-no-items="">
                {l.namesNoItem}
              </p>
            ) : (
              <ul className="space-y-1.5" data-entry-items="">
                {entry.ids.map((id) => {
                  const item = plan.items.find((each) => each.id === id);
                  return (
                    <li key={id}>
                      <Link
                        to="/specs/$month/$day/plan"
                        params={params}
                        search={{ m: milestoneOf(id), item: id }}
                        id={`evidence-item-${id}`}
                        className="flex min-h-11 items-center gap-2.5 rounded-md border border-line px-3 py-1.5 text-sm text-ink hover:bg-sunk"
                        data-entry-item={id}
                      >
                        {item && (
                          <StateIcon state={stateOf(item, plan.items, spec.summary.reopenings)} />
                        )}
                        <code className="font-semibold text-blue-ink">{id}</code>
                        <span className="min-w-0 flex-1 truncate text-grey-ink">
                          <Phrase
                            label={l[`kind${kindOf(id)}`]}
                            values={{ milestone: <span translate="no">{milestoneOf(id)}</span> }}
                          />
                        </span>
                        {item?.criteria.map((criterion) => (
                          <CriterionChip key={criterion} id={criterion} />
                        ))}
                        <span className="text-grey-ink">
                          <Icon name="chevron-right" />
                        </span>
                      </Link>
                    </li>
                  );
                })}
              </ul>
            )}
          </section>
          <section aria-labelledby="evidence-text" className="space-y-2">
            <h4
              id="evidence-text"
              className="text-xs font-semibold tracking-wider text-grey-ink uppercase"
            >
              {entry.action === "" ? l.asWritten : l.whatWasVerified}
            </h4>
            <p className="text-sm whitespace-pre-line" data-written="" data-entry-whole="">
              <Inline text={entry.text} />
            </p>
          </section>
          {earlier.length > 0 && (
            <section
              aria-labelledby="evidence-earlier"
              className="space-y-1 border-t border-line pt-3"
            >
              <h4
                id="evidence-earlier"
                className="text-xs font-semibold tracking-wider text-grey-ink uppercase"
              >
                {l.earlierOnItems}
              </h4>
              <ul data-earlier="">
                {earlier.map((event) => (
                  <li key={event.line}>
                    <Link
                      to="/specs/$month/$day/evidence"
                      params={params}
                      search={evidenceAt({
                        entry: event.line,
                        phase: search.phase,
                        action: search.action,
                      })}
                      resetScroll={false}
                      className="flex min-h-11 items-center gap-2 text-sm text-ink hover:bg-sunk desk:min-h-9"
                      data-earlier-entry={event.line}
                    >
                      <Action action={event.action} />
                      <span className="min-w-0 flex-1 truncate text-grey-ink" data-written="">
                        <Inline text={event.text} />
                      </span>
                      <code className="text-xs text-blue-ink" translate="no">
                        L{event.line}
                      </code>
                    </Link>
                  </li>
                ))}
              </ul>
            </section>
          )}
        </div>
      </Panel>
    </div>
  );
}
