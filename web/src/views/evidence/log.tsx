import { Link, useLocation } from "@tanstack/react-router";
import type { Event } from "../../api.gen";
import { Inline } from "../../components/inline";
import { Segments, segment } from "../../components/segments";
import { count, fill, useLabels, type Labels } from "../../i18n/labels";
import { useReveal } from "../../navigation/place";
import { evidenceAt } from "../../navigation/search";
import { Status } from "../../spec/marks";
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

// aboutOf says what an entry is about in a few words: the one item it names or
// how many, the milestones of an observation, and the findings.
function aboutOf(l: Labels, event: Event): string {
  const { ids, findings, milestones } = event;
  const group = event.group === "FINAL" ? l.finalChecks : event.group;
  const parts =
    ids.length === 1
      ? [ids[0]!]
      : milestones.length > 1
        ? [count(l, "milestones", milestones.length)]
        : [group];
  if (ids.length > 1) parts.push(count(l, "items", ids.length));
  if (event.corrects) parts.push(fill(l.correctsEntry, { id: event.corrects }));
  if (findings.length === 1) parts.push(findings[0]!);
  else if (findings.length > 1) parts.push(count(l, "findings", findings.length));
  return parts.join(" · ");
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
        <span className="flex flex-wrap items-center justify-between gap-x-3">
          <Status token={event.action} ground={false} />
          <span className="text-xs text-muted" translate="no">
            {event.date}
          </span>
        </span>
        <span className="block text-xs break-words text-muted" data-about="">
          {aboutOf(l, event)}
        </span>
        <span className="mt-0.5 line-clamp-2 break-words" data-written="">
          <Inline text={event.text} />
        </span>
      </span>
    </Link>
  );
}
