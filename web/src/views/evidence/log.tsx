import { Link, useLocation } from "@tanstack/react-router";
import type { Event, Spec } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { groupsOf, openOn, sinceThen, superseded, wordsOf } from "../../domain/entries";
import { fill, useLabels } from "../../i18n/labels";
import { useReveal } from "../../navigation/place";
import { evidenceAt } from "../../navigation/search";
import { EntryWords } from "./entry-words";
import { Filters } from "./filters";
import { openLeft } from "./left";
import type { Chosen } from "./selection";

// Log lists the entries the filters keep by the day that recorded them, the
// newest first unless the address asks for the order of the record.
export function Log({
  chosen,
  current,
  implicit,
}: {
  chosen: Chosen;
  current: Event | undefined;
  implicit: boolean;
}) {
  const l = useLabels();
  const { rows, tabs, search, spec } = chosen;
  const { plan, execution } = spec.records;
  const items = [...plan.items, ...plan.final];
  // The head says the word of a list whose entries write that one alone. An
  // entry with an item still open keeps its color.
  const told =
    (tabs.length === 0 || search.action !== undefined) &&
    rows.every(
      (event) => wordsOf(event).length === 1 && openOn(event, execution.events, items).length === 0,
    );
  const fromList = useLocation({ select: (location) => location.state.fromList });
  // An entry chosen by a link of another view, or opened by the view itself,
  // is brought into sight beside its detail.
  useReveal(current && !fromList ? `evidence-entry-${current.id}` : undefined, "center", implicit);
  return (
    <section
      className="@container overflow-clip rounded-panel border border-line bg-panel"
      aria-labelledby="evidence-log"
      data-panel="evidence-log"
    >
      <h3 id="evidence-log" className="sr-only">
        {l.evidence}
      </h3>
      {execution.events.length > 0 && <Filters chosen={chosen} />}
      {rows.length === 0 ? (
        <p className="px-4 py-4 text-sm text-muted" data-none="">
          {execution.events.length > 0 ? l.noEntryMatch : l.noEntryYet}
        </p>
      ) : (
        <ol className="space-y-2 p-1.5" data-log="">
          {daysOf(rows).map(({ date, entries }, i) => (
            // A key of its own would draw the order anew, and lose its focus.
            <li key={i}>
              <div className="flex min-h-target items-center justify-between gap-x-3 px-2.5 text-xs text-muted desk:min-h-8">
                <h4 className="font-semibold" data-day={date}>
                  {date === "unrecorded" ? l.unrecorded : date}
                </h4>
                {i === 0 && rows.length > 1 && <Order chosen={chosen} />}
              </div>
              <ol className="space-y-0.5">
                {entries.map((event) => (
                  <li key={event.id}>
                    <Row
                      chosen={chosen}
                      event={event}
                      told={told}
                      chosenAs={event === current ? (implicit ? "first" : "") : undefined}
                    />
                  </li>
                ))}
              </ol>
            </li>
          ))}
        </ol>
      )}
    </section>
  );
}

// daysOf splits the rows where the date changes.
function daysOf(rows: Event[]): { date: string; entries: Event[] }[] {
  const days: { date: string; entries: Event[] }[] = [];
  for (const event of rows) {
    const last = days.at(-1);
    if (last?.date === event.date) last.entries.push(event);
    else days.push({ date: event.date, entries: [event] });
  }
  return days;
}

// Order names the order of the list and changes it to the other one.
function Order({ chosen: { params, search } }: { chosen: Chosen }) {
  const l = useLabels();
  const oldest = search.order === "oldest";
  return (
    <Link
      to="/specs/$month/$day/evidence"
      params={params}
      search={evidenceAt(search, { order: oldest ? undefined : "oldest" })}
      state={{ fromList: true }}
      resetScroll={false}
      id="evidence-order"
      activeOptions={{ exact: true, includeSearch: true }}
      className="inline-flex min-h-target items-center gap-1.5 rounded-control font-medium text-muted hover:text-ink desk:min-h-8 [&>svg]:size-3.5"
    >
      <span className="caps-middle">
        <span className="sr-only">{l.order}: </span>
        {oldest ? l.oldestFirst : l.newestFirst}
      </span>
      <Icon name="arrow-up-down" />
    </Link>
  );
}

// Row is an entry in the log: its ID and its milestone, its whole title, and
// under it what it did and what the later entries left of it. An entry with
// nothing left on it steps back.
function Row({
  chosen,
  event,
  told,
  chosenAs,
}: {
  chosen: Chosen;
  event: Event;
  // Whether the head of the list says the word of its entries.
  told: boolean;
  chosenAs: "" | "first" | undefined;
}) {
  const { spec, params, search, milestones } = chosen;
  const { plan, execution } = spec.records;
  const items = [...plan.items, ...plan.final];
  const past = superseded(event, execution, items);
  const [group, ...others] = groupsOf(event);
  return (
    <Link
      to="/specs/$month/$day/evidence"
      params={params}
      search={evidenceAt(search, { entry: event.id })}
      state={{ fromList: true }}
      resetScroll={false}
      id={`evidence-entry-${event.id}`}
      className={`grid min-h-target grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-2.5 gap-y-0.5 rounded-control px-2.5 py-2 text-sm hover:bg-hover @min-[22rem]:grid-cols-[3.25rem_minmax(0,1fr)] ${past ? "text-muted" : "text-ink"}`}
      data-chosen={chosenAs}
      data-entry={event.line}
      data-past={past ? "" : undefined}
    >
      <span className="flex gap-x-2.5 text-xs/5 @min-[22rem]:row-span-2 @min-[22rem]:flex-col">
        <code className="font-semibold" translate="no">
          {event.id}
        </code>
        {milestones.length > 0 && !search.group && group && (
          <code className="text-muted" translate="no">
            {group}
            {others.length > 0 && ` +${others.length}`}
          </code>
        )}
      </span>
      <span
        className={`col-span-full min-w-0 font-medium @min-[22rem]:col-span-1 @min-[22rem]:col-start-2 @min-[22rem]:row-start-1 ${rowText}`}
        data-written=""
      >
        <Inline text={event.title} />
      </span>
      <span
        className="col-start-2 row-start-1 flex min-w-0 flex-wrap items-baseline justify-between gap-x-3 text-xs text-muted @min-[22rem]:row-start-2"
        data-about=""
      >
        {!told && (
          <EntryWords
            words={wordsOf(event)}
            open={openOn(event, execution.events, items).length > 0}
          />
        )}
        <Left spec={spec} event={event} />
      </span>
    </Link>
  );
}

// Left is what the later entries left of one: who corrected it, repaired it or
// took its place, how much of what it reopened still waits, or how many of its
// marks still rest on it. An entry that stands whole says nothing.
function Left({ spec, event }: { spec: Spec; event: Event }) {
  const l = useLabels();
  const { plan, execution } = spec.records;
  const since = sinceThen(event, execution.events, [...plan.items, ...plan.final]);
  const { proves, correctedBy, repairedBy, replacedBy } = since;
  const open = openLeft(l, since);
  const [label, ids] = correctedBy.length
    ? [l.correctedByEntry, correctedBy]
    : repairedBy.length
      ? [l.repairedBy, repairedBy]
      : [l.supersededBy, replacedBy];
  const said =
    open && correctedBy.length === 0 ? (
      open
    ) : ids.length > 0 ? (
      <>
        {label} <code translate="no">{ids[0]}</code>
        {ids.length > 1 && ` +${ids.length - 1}`}
      </>
    ) : (
      proves.n > 0 && proves.n < proves.total && fill(l.provesSome, { ...proves })
    );
  return said ? (
    <span className="ml-auto whitespace-nowrap" data-left="">
      {said}
    </span>
  ) : null;
}
