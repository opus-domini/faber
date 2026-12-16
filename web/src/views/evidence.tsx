import { Link, useLocation, useRouter, useSearch } from "@tanstack/react-router";
import type { Event, Spec } from "../api.gen";
import { Inline } from "../components/inline";
import { DetailColumn, rowText } from "../components/layout";
import { Notice } from "../components/notice";
import { Heading, Panel } from "../components/panel";
import { Segments, filterBar, segment } from "../components/segments";
import { kindOf, stateOf } from "../domain/checklist";
import { locks, milestoneOf, shortRevision } from "../domain/facts";
import { choicesOf, earlierOn, logShown, type LogFilter, type LogKey } from "../domain/log";
import { count, fill, useLabels } from "../i18n/labels";
import { Phrase } from "../i18n/phrase";
import { useReveal } from "../navigation/place";
import { BackRow, useScreen } from "../navigation/screen";
import { evidenceAt, type EvidenceSearch } from "../navigation/search";
import { useTitle } from "../navigation/title";
import { useSpec, type SpecParams } from "../spec/context";
import { LineLink } from "../spec/line-link";
import { Locked } from "../spec/locks";
import { Action, Phase, StateIcon } from "../spec/marks";

interface Chosen {
  spec: Spec;
  params: SpecParams;
  search: EvidenceSearch;
  filter: LogFilter;
  rows: Event[];
}

// Evidence shows the entries of the plan in record order, under a filter of
// phase and one of action, and the chosen entry beside it. At 760 px and under
// the entry is a screen of its own. On a desk the view opens the latest entry
// the filters keep when the address names none.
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
  const opened = entry ?? chosen.rows.at(-1);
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
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-2 trio:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
        <div
          className={`min-w-0 ${opened ? "" : "desk:col-span-2"} ${entry ? "hidden desk:block" : ""}`}
          data-list-column=""
        >
          <Log chosen={chosen} current={opened} implicit={!entry} />
        </div>
        {opened && (
          <DetailColumn choice={String(opened.line)} implicit={!entry}>
            <EntryDetail chosen={chosen} entry={opened} />
          </DetailColumn>
        )}
      </div>
    </main>
  );
}

// Filter is one of the two filters: All, then each value the record writes
// with the entries it holds under the other filter. A choice that holds no
// entry is drawn faint. A choice keeps the chosen entry only if it keeps it in
// the list; else the view opens the latest entry the new filters keep.
function Filter({ chosen, by }: { chosen: Chosen; by: LogKey }) {
  const l = useLabels();
  const { spec, params, search, filter } = chosen;
  const { all, choices } = choicesOf(spec.records.plan.events, by, filter);
  const none = by === "phase" ? l.noPhase : l.noAction;
  const link = (value: string | undefined, label: string, n: number, id: string) => {
    const on = filter[by] === value;
    const phase = by === "phase" ? value : search.phase;
    const action = by === "action" ? value : search.action;
    const kept = logShown(spec.records.plan.events, {
      ...(phase !== undefined ? { phase } : {}),
      ...(action !== undefined ? { action } : {}),
    }).some((event) => event.line === search.entry);
    return (
      <Link
        key={id}
        to="/specs/$month/$day/evidence"
        params={params}
        search={evidenceAt({ entry: kept ? search.entry : undefined, phase, action })}
        resetScroll={false}
        id={id}
        activeOptions={{ exact: true }}
        aria-current={on ? "true" : undefined}
        className={`${segment} data-empty-choice:text-muted`}
        data-empty-choice={n === 0 && !on ? "" : undefined}
        data-chosen={on ? "" : undefined}
        {...{ [`data-${by}`]: value ?? "all" }}
      >
        {value === undefined || value === "" ? label : <span translate="no">{label}</span>}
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
          link(c.value, c.value === "" ? none : c.value, c.count, `evidence-${by}-${i}`),
        )}
      </Segments>
    </span>
  );
}

// Log lists the entries the filters keep, in record order. A row is a line of
// facts, its line, action, items, phase and revision, and under it up to three
// lines of what the entry says. On a desk the facts stand in columns all rows
// share; on a phone they wrap, and a fact the entry does not give takes no
// room.
function Log({
  chosen,
  current,
  implicit,
}: {
  chosen: Chosen;
  current: Event | undefined;
  implicit: boolean;
}) {
  const l = useLabels();
  const { spec, params, search, rows } = chosen;
  const events = spec.records.plan.events;
  const fromList = useLocation({ select: (location) => location.state.fromList });
  // An entry chosen by a link of another view, or opened by the view itself,
  // is brought into sight beside its detail.
  useReveal(
    current && !fromList ? `evidence-entry-${current.line}` : undefined,
    "center",
    implicit,
  );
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
      <Filters chosen={chosen} />
      {rows.length === 0 ? (
        <div className="space-y-2 px-4 py-3 text-sm" data-none="">
          <p className="text-muted">{l.noEntryMatch}</p>
          <Link
            to="/specs/$month/$day/evidence"
            params={params}
            search={evidenceAt({ entry: search.entry, phase: undefined, action: undefined })}
            resetScroll={false}
            className="inline-flex min-h-target items-center font-medium text-accent hover:underline desk:min-h-0"
          >
            {l.showEveryEntry}
          </Link>
        </div>
      ) : (
        <ol
          className="flex flex-col gap-y-0.5 p-1.5 desk:grid desk:grid-cols-[auto_auto_auto_auto_minmax(0,1fr)]"
          data-log=""
        >
          {rows.map((event) => (
            <li key={event.line} className="desk:col-span-full desk:grid desk:grid-cols-subgrid">
              <Row
                chosen={chosen}
                event={event}
                chosenAs={event === current ? (implicit ? "first" : "") : undefined}
              />
            </li>
          ))}
        </ol>
      )}
    </Panel>
  );
}

// filters are the keys that can filter: those with two values or more, and
// the one the address chose.
function filters(chosen: Chosen): LogKey[] {
  return (["phase", "action"] as const).filter(
    (by) =>
      chosen.filter[by] !== undefined ||
      choicesOf(chosen.spec.records.plan.events, by, chosen.filter).choices.length > 1,
  );
}

// Filters holds the filters that can filter, under the head of the log.
function Filters({ chosen }: { chosen: Chosen }) {
  const keys = filters(chosen);
  return keys.length === 0 ? null : (
    <div className={filterBar} data-log-filters="">
      {keys.map((by) => (
        <Filter key={by} chosen={chosen} by={by} />
      ))}
    </div>
  );
}

function Row({
  chosen,
  event,
  chosenAs,
}: {
  chosen: Chosen;
  event: Event;
  chosenAs: "" | "first" | undefined;
}) {
  const l = useLabels();
  const { params, search } = chosen;
  const { ids } = event;
  return (
    <Link
      to="/specs/$month/$day/evidence"
      params={params}
      search={evidenceAt({ entry: event.line, phase: search.phase, action: search.action })}
      state={{ fromList: true }}
      resetScroll={false}
      id={`evidence-entry-${event.line}`}
      className="flex min-h-target flex-wrap items-center gap-x-3 gap-y-1 rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover desk:col-span-full desk:grid desk:grid-cols-subgrid desk:gap-x-0"
      data-chosen={chosenAs}
      data-entry={event.line}
    >
      <code className="text-xs font-semibold text-accent desk:pr-3" translate="no">
        L{event.line}
      </code>
      <span className="flex desk:pr-3">
        <Action action={event.action} />
      </span>
      <span
        className={`text-xs whitespace-nowrap ${ids.length > 0 ? "desk:pr-3" : "hidden desk:block"}`}
      >
        {ids.length > 0 && (
          <code translate="no">{ids.length === 1 ? ids[0] : milestoneOf(ids[0]!)}</code>
        )}
        {ids.length > 1 && <span className="text-muted"> · {count(l, "items", ids.length)}</span>}
      </span>
      <span className={event.phase ? "flex desk:pr-3" : "hidden desk:flex"}>
        {event.phase && <Phase phase={event.phase} />}
      </span>
      <code
        className={`min-w-0 truncate text-xs text-muted ${event.revision ? "" : "hidden desk:block"}`}
        title={event.revision}
      >
        {event.revision && shortRevision(event.revision)}
      </code>
      <span
        className={`basis-full text-muted desk:col-span-4 desk:col-start-2 ${rowText}`}
        data-written=""
      >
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
  const earlier = earlierOn(entry, plan.events);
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
          <LineLink params={params} record="plan" line={entry.line} id="evidence-entry-read" />
        }
      >
        <div className="space-y-4 px-4 py-3" data-entry-detail={entry.line}>
          <div className="space-y-2">
            <Action action={entry.action} />
            {(entry.date || entry.phase || entry.revision) && (
              <dl className="grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-4 gap-y-1 text-sm">
                {entry.date && (
                  <>
                    <dt className="text-muted">{l.date}</dt>
                    <dd translate="no">{entry.date}</dd>
                  </>
                )}
                {entry.phase && (
                  <>
                    <dt className="text-muted">{l.phase}</dt>
                    <dd className="flex">
                      <Phase phase={entry.phase} />
                    </dd>
                  </>
                )}
                {entry.revision && (
                  <>
                    <dt className="text-muted">{l.revision}</dt>
                    <dd>
                      <code className="text-xs break-words" data-revision={entry.revision}>
                        {entry.revision}
                      </code>
                    </dd>
                  </>
                )}
              </dl>
            )}
          </div>
          <section aria-labelledby="evidence-text" className="space-y-2">
            <Heading
              id="evidence-text"
              title={entry.action === "" ? l.asWritten : l.whatWasVerified}
            />
            <p
              className="max-w-measure leading-relaxed break-words whitespace-pre-line"
              data-written=""
              data-entry-whole=""
            >
              <Inline text={entry.text} />
            </p>
          </section>
          <section aria-labelledby="evidence-items" className="space-y-2">
            <Heading
              id="evidence-items"
              title={l.itemsItNames}
              aside={entry.ids.length > 0 ? entry.ids.length : undefined}
            />
            {entry.ids.length === 0 ? (
              <p className="text-sm text-muted" data-no-items="">
                {l.namesNoItem}
              </p>
            ) : (
              <ul className="flex flex-wrap gap-1.5" data-entry-items="">
                {entry.ids.map((id) => {
                  const item = plan.items.find((each) => each.id === id);
                  return (
                    <li key={id}>
                      <Link
                        to="/specs/$month/$day/plan"
                        params={params}
                        search={{ m: milestoneOf(id), item: id }}
                        id={`evidence-item-${id}`}
                        className="inline-flex min-h-target items-center gap-1.5 rounded-control border border-line px-2 text-sm text-ink hover:bg-hover desk:min-h-8"
                        data-entry-item={id}
                      >
                        {item && (
                          <StateIcon state={stateOf(item, plan.items, spec.summary.reopenings)} />
                        )}
                        <code className="font-semibold text-accent" title={item?.text}>
                          {id}
                        </code>
                        <span className="sr-only">
                          <Phrase
                            label={l[`kind${kindOf(id)}`]}
                            values={{ milestone: <span translate="no">{milestoneOf(id)}</span> }}
                          />
                        </span>
                      </Link>
                    </li>
                  );
                })}
              </ul>
            )}
          </section>
          {earlier.length > 0 && (
            <section
              aria-labelledby="evidence-earlier"
              className="space-y-1 border-t border-line pt-3"
            >
              <Heading id="evidence-earlier" title={l.earlierOnItems} aside={earlier.length} />
              <ul data-earlier="">
                {earlier.map((event) => (
                  <li key={event.line}>
                    <Link
                      to="/specs/$month/$day/evidence"
                      params={params}
                      search={evidenceAt(
                        // An entry the filters leave out leads to the whole log.
                        rows.includes(event)
                          ? { entry: event.line, phase: search.phase, action: search.action }
                          : { entry: event.line, phase: undefined, action: undefined },
                      )}
                      resetScroll={false}
                      className="-mx-2 flex min-h-target items-start gap-2 rounded-control px-2 py-1.5 text-sm text-ink hover:bg-hover desk:min-h-9"
                      data-earlier-entry={event.line}
                    >
                      <span className="flex shrink-0">
                        <Action action={event.action} />
                      </span>
                      <span className={`min-w-0 flex-1 text-muted ${rowText}`} data-written="">
                        <Inline text={event.text} />
                      </span>
                      <code className="shrink-0 pt-0.5 text-xs text-accent" translate="no">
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
