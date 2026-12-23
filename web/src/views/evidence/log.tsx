import { Link, useLocation } from "@tanstack/react-router";
import { Fragment } from "react";
import type { Event } from "../../api.gen";
import { Inline } from "../../components/inline";
import { Segments, segment } from "../../components/segments";
import { inkClass, lookOf } from "../../components/states";
import { tallyOf, wordsOf } from "../../domain/entries";
import { count, fill, useLabels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { useReveal } from "../../navigation/place";
import { evidenceAt } from "../../navigation/search";
import type { Chosen } from "./selection";

// Log lists the entries the filters keep, the newest first unless the address
// asks for the order of the record.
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
  const { spec, params, search, rows } = chosen;
  const events = spec.records.execution.events;
  const fromList = useLocation({ select: (location) => location.state.fromList });
  // An entry chosen by a link of another view, or opened by the view itself,
  // is brought into sight beside its detail.
  useReveal(current && !fromList ? `evidence-entry-${current.id}` : undefined, "center", implicit);
  return (
    <section
      className="overflow-clip rounded-panel border border-line bg-panel"
      aria-labelledby="evidence-log"
      data-panel="evidence-log"
    >
      <header
        className="flex flex-wrap items-center justify-between gap-x-3 gap-y-2 border-b border-line bg-panel px-4 py-2.5"
        data-head=""
      >
        <h3 id="evidence-log" className="text-sm font-semibold" data-log-count="">
          {fill(l.shown, { n: rows.length, total: count(l, "entries", events.length) })}
        </h3>
        <Segments label={l.order} data="order">
          {([undefined, "oldest"] as const).map((order) => (
            <Link
              key={order ?? "newest"}
              to="/specs/$month/$day/evidence"
              params={params}
              search={evidenceAt(search, { order })}
              resetScroll={false}
              id={`evidence-order-${order ?? "newest"}`}
              activeOptions={{ exact: true }}
              aria-current={search.order === order ? "true" : undefined}
              className={segment}
              data-chosen={search.order === order ? "" : undefined}
            >
              {order ? l.oldestFirst : l.newestFirst}
            </Link>
          ))}
        </Segments>
      </header>
      {rows.length === 0 ? (
        <div className="space-y-2 px-4 py-3 text-sm" data-none="">
          <p className="text-muted">{l.noEntryMatch}</p>
          <Link
            to="/specs/$month/$day/evidence"
            params={params}
            search={evidenceAt({}, { entry: search.entry, order: search.order })}
            resetScroll={false}
            className="inline-flex min-h-target items-center font-medium text-accent hover:underline desk:min-h-0"
          >
            {l.showEveryEntry}
          </Link>
        </div>
      ) : (
        <ol className="space-y-0.5 p-1.5" data-log="">
          {rows.map((event) => (
            <li key={event.id}>
              <Row
                chosen={chosen}
                event={event}
                chosenAs={event === current ? (implicit ? "first" : "") : undefined}
              />
            </li>
          ))}
        </ol>
      )}
    </section>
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
  return (
    <Link
      to="/specs/$month/$day/evidence"
      params={chosen.params}
      search={evidenceAt(chosen.search, { entry: event.id })}
      state={{ fromList: true }}
      resetScroll={false}
      id={`evidence-entry-${event.id}`}
      className="grid min-h-target grid-cols-[3.25rem_minmax(0,1fr)] items-baseline gap-x-3 rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover"
      data-chosen={chosenAs}
      data-entry={event.line}
    >
      <code className="text-xs font-semibold" translate="no">
        {event.id}
      </code>
      <span className="min-w-0">
        <span className="line-clamp-2 font-medium break-words" data-written="">
          <Inline text={event.title} />
        </span>
        <span className="mt-0.5 flex flex-wrap items-baseline gap-x-3 text-xs text-muted">
          <span className="min-w-0 flex-1" data-about="">
            <Tally event={event} />
          </span>
          <span translate="no">{event.date}</span>
        </span>
      </span>
    </Link>
  );
}

// Tally says what an entry did in a few words: the items each word settles, or
// the words of an entry that settles none. Color says that a mark went away.
function Tally({ event }: { event: Event }) {
  const l = useLabels();
  const settled = tallyOf(event);
  const parts = settled.length
    ? settled.filter(({ word }) => word !== "Also reopened")
    : wordsOf(event).map((word) => ({ word, count: 0 }));
  return parts.map(({ word, count: n }, i) => (
    <Fragment key={word}>
      {i > 0 && " · "}
      <span data-outcome={word} className={inkClass[lookOf(word).tone]}>
        {statusLabel(l, word)}
        {n > 0 && ` ${n}`}
      </span>
    </Fragment>
  ));
}
