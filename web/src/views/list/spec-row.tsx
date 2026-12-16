import { Link } from "@tanstack/react-router";
import type { SpecRow } from "../../api.gen";
import { Icon } from "../../components/icons";
import { rowText, subgridRow } from "../../components/layout";
import { Mark } from "../../components/mark";
import { inkClass, lookOf } from "../../components/states";
import { recordKinds, shortRevision } from "../../domain/facts";
import { count, fill, useLabels } from "../../i18n/labels";
import { recordWord } from "../../spec/marks";

export function SpecRowLink({ spec, selected }: { spec: SpecRow; selected: boolean }) {
  const l = useLabels();
  const [month = "", day = ""] = spec.id.split("/");
  const { summary } = spec;
  const states = new Map(spec.records.map((record) => [record.kind, record.state]));
  const present = spec.records.filter((record) => record.state !== "absent");
  const unread = present.length > 0 && present.every((record) => record.state === "unrecognized");
  return (
    <Link
      to="/specs/$month/$day"
      params={{ month, day }}
      id={`spec-${spec.id}`}
      className={`flex flex-col gap-1.5 rounded-control px-2.5 py-2.5 text-ink hover:bg-hover desk:items-center desk:gap-y-0 desk:[column-gap:normal] ${subgridRow}`}
      data-spec={spec.id}
      data-chosen={selected ? "" : undefined}
    >
      <span className="min-w-0">
        <span className={`font-medium ${rowText}`} data-written="">
          {spec.title}
        </span>
        <code className="block truncate text-sm text-muted" title={spec.id}>
          {spec.id}
        </code>
      </span>
      <span className="flex flex-wrap items-center gap-x-3 gap-y-1 desk:col-span-4 desk:grid desk:grid-cols-subgrid desk:gap-x-0">
        <span className="sr-only">{l.records}:</span>
        {unread ? (
          <span
            className="inline-flex items-center gap-1 text-sm whitespace-nowrap text-muted desk:col-span-4"
            data-unread=""
          >
            <Icon name="lock" />
            {l.notRecognized}
          </span>
        ) : (
          recordKinds.map((kind) => {
            const state = states.get(kind) ?? "absent";
            return state === "absent" ? (
              <span key={kind} className="hidden desk:block" />
            ) : (
              <RecordChip key={kind} kind={kind} state={state} />
            );
          })
        )}
      </span>
      {summary.plan ? (
        <span
          className="flex items-center gap-2 text-sm whitespace-nowrap tabular-nums desk:justify-between"
          title={fill(count(l, "itemsMarkedOf", summary.items.total), {
            marked: summary.items.marked,
          })}
        >
          <progress
            className="meter w-10"
            max={summary.items.total || 1}
            value={summary.items.marked}
            aria-hidden="true"
          />
          <span data-count="">
            {fill(l.itemsMarked, { marked: summary.items.marked, total: summary.items.total })}
          </span>
        </span>
      ) : (
        <span className="hidden desk:block" />
      )}
      {summary.latest >= 0 ? (
        <span
          className="flex min-w-0 items-center gap-2 trio:contents"
          title={fill(l.latestVerdict, { revision: summary.revision })}
          data-verdict=""
        >
          <Mark token={summary.verdict} />
          <code
            className="min-w-0 truncate text-sm text-muted desk:hidden trio:block"
            title={summary.revision}
          >
            {shortRevision(summary.revision)}
          </code>
        </span>
      ) : (
        <span className="hidden desk:block" />
      )}
    </Link>
  );
}

// RecordChip names a record with the icon of its state, and the word of the
// state unless the record is recognized.
function RecordChip({ kind, state }: { kind: string; state: string }) {
  const l = useLabels();
  const look = lookOf(state);
  return (
    <span
      className={`inline-flex items-center gap-1 text-sm whitespace-nowrap desk:pr-3 ${inkClass[look.tone]}`}
      data-record={kind}
      data-record-state={state}
      data-tone={look.tone}
    >
      <Icon name={look.icon} />
      <span translate="no">{kind}</span>
      {/* A recognized record, the usual case, says so to a reader that does not see its icon. */}
      <span className={state === "recognized" ? "sr-only" : ""}>{recordWord(l, state)}</span>
    </span>
  );
}
