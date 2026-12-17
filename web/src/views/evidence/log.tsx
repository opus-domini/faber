import { Link, useLocation } from "@tanstack/react-router";
import type { Event } from "../../api.gen";
import { Inline } from "../../components/inline";
import { rowText, subgridRow } from "../../components/layout";
import { Panel } from "../../components/panel";
import { shortRevision } from "../../domain/facts";
import { count, fill, useLabels } from "../../i18n/labels";
import { useReveal } from "../../navigation/place";
import { evidenceAt } from "../../navigation/search";
import { Status, Phase } from "../../spec/marks";
import { Filters } from "./filters";
import type { Chosen } from "./selection";

// The event ID identifies a result even when a different milestone gains lines.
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
            <li key={event.id} className={subgridRow}>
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
      search={evidenceAt({ entry: event.id, phase: search.phase, action: search.action })}
      state={{ fromList: true }}
      resetScroll={false}
      id={`evidence-entry-${event.id}`}
      className={`flex min-h-target flex-wrap items-center gap-x-3 gap-y-1 rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover ${subgridRow} desk:gap-x-0`}
      data-chosen={chosenAs}
      data-entry={event.line}
    >
      <code className="text-xs font-semibold text-accent desk:pr-3" translate="no">
        {event.id}
      </code>
      <span className="flex desk:pr-3">
        <Status token={event.action} />
      </span>
      <span className="min-w-0 text-xs break-words desk:pr-3">
        <code translate="no">
          {event.corrects ||
            (ids.length === 1
              ? ids[0]
              : event.milestones.length
                ? count(l, "milestones", event.milestones.length)
                : event.group)}
        </code>
        {ids.length > 1 && <span className="text-muted"> · {count(l, "items", ids.length)}</span>}
      </span>
      <span className="flex desk:pr-3">
        <Phase phase={event.phase} />
      </span>
      <code className="min-w-0 truncate text-xs text-muted" title={event.revision}>
        {shortRevision(event.revision)}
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
