import { Link } from "@tanstack/react-router";
import { useState } from "react";
import type { SpecRow } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Mark } from "../../components/mark";
import { Meter } from "../../components/meter";
import { inkClass, lookOf } from "../../components/states";
import { recordKinds } from "../../domain/facts";
import { count, fill, useLabels, type Labels } from "../../i18n/labels";
import { recordWord } from "../../spec/marks";

const reviewLabels: Record<string, keyof Labels> = {
  APPROVED: "reviewApproved",
  CHANGES_REQUESTED: "reviewChanges",
  BLOCKED: "reviewBlocked",
  PENDING: "reviewWaiting",
};

function ReviewMark({ verdict }: { verdict: string | undefined }) {
  const l = useLabels();
  const token = verdict ?? "PENDING";
  const label = reviewLabels[token];
  return (
    <span
      className="inline-flex min-w-0"
      data-verdict={verdict}
      data-review-token={token}
      title={verdict && fill(l.recordedVerdict, { verdict })}
    >
      <Mark token={label ? l[label] : token} word={Boolean(label)} look={lookOf(token)} />
    </span>
  );
}

export function SpecificationRow({
  spec,
  selected,
  dateFormat,
}: {
  spec: SpecRow;
  selected: boolean;
  dateFormat: Intl.DateTimeFormat;
}) {
  const l = useLabels();
  const [expanded, setExpanded] = useState(false);
  const [month = "", day = ""] = spec.id.split("/");
  const date = spec.id.slice(0, 10).replace("/", "-");
  const { summary } = spec;
  const { marked, total } = summary.items;
  const records = spec.records.filter((r) => r.state !== "absent");
  const unread = records.length > 0 && records.every((r) => r.state === "unrecognized");
  const details = fill(l.specDetails, { title: spec.title });
  const verdict = summary.latest >= 0 ? summary.verdict : undefined;
  const rechecking = verdict !== undefined && summary.pending;
  const toggleID = `details-toggle-${spec.id}`;
  const hintID = `recheck-${spec.id}`;
  return (
    <>
      <tr
        className="spec-row relative text-ink hover:bg-hover"
        data-spec={spec.id}
        data-chosen={selected ? "" : undefined}
      >
        <th scope="row" className="spec-name text-left font-medium">
          <Link
            to="/specs/$month/$day"
            params={{ month, day }}
            id={`spec-${spec.id}`}
            title={spec.id}
            data-written=""
            className="flex min-h-target items-center gap-3 text-ink after:absolute after:inset-0 hover:text-accent"
          >
            <span className="hidden shrink-0 text-accent trio:block">
              <Icon name="file-text" />
            </span>
            <span className="line-clamp-2 [overflow-wrap:anywhere]">{spec.title}</span>
          </Link>
          {unread && (
            <span
              data-unread=""
              className="mb-2 flex items-center gap-1 text-xs font-normal text-muted trio:ml-7"
            >
              <Icon name="lock" />
              {l.notRecognized}
            </span>
          )}
        </th>
        <td className="spec-date text-muted">
          <time dateTime={date} data-written="">
            {dateFormat.format(new Date(date))}
          </time>
        </td>
        <td className="spec-milestones tabular-nums">
          {summary.plan ? (
            <>
              <span className="desk:hidden">{l.milestones} </span>
              {summary.milestones.length}
            </>
          ) : (
            "—"
          )}
        </td>
        <td className="spec-progress">
          {summary.plan ? (
            <span
              className="flex items-center gap-2 tabular-nums trio:gap-3"
              title={fill(count(l, "itemsMarkedOf", total), { marked })}
            >
              <Meter className="w-2/5 min-w-4 shrink" marked={marked} total={total} />
              <span className="whitespace-nowrap" data-count="">
                {fill(l.itemsMarked, { marked, total })}
              </span>
            </span>
          ) : (
            <span className="text-muted">{l.planMissing}</span>
          )}
        </td>
        <td className="spec-review">
          <div className="flex items-center gap-1">
            {verdict !== undefined || summary.pending ? (
              <ReviewMark verdict={verdict} />
            ) : (
              <span className="text-muted">{l.reviewMissing}</span>
            )}
            {rechecking && (
              <label
                htmlFor={toggleID}
                className="spec-recheck relative flex size-6 shrink-0 cursor-pointer items-center justify-center text-muted hover:text-accent"
              >
                <Icon name="clock" />
                <span
                  id={hintID}
                  role="tooltip"
                  hidden={expanded}
                  className="absolute right-0 bottom-full z-10 rounded-control border border-line bg-sunk px-3 py-1.5 text-xs whitespace-nowrap text-ink shadow-md"
                >
                  {l.recheckPending}
                </span>
              </label>
            )}
          </div>
        </td>
        <td className="spec-more">
          <button
            type="button"
            id={toggleID}
            aria-label={details}
            aria-describedby={rechecking ? hintID : undefined}
            title={details}
            aria-expanded={expanded}
            aria-controls={expanded ? `details-${spec.id}` : undefined}
            className="relative flex size-target items-center justify-center rounded-control text-muted hover:bg-selected hover:text-accent aria-expanded:rotate-180"
            onClick={() => setExpanded(!expanded)}
          >
            <Icon name="chevron-down" />
          </button>
        </td>
      </tr>
      {expanded && (
        <tr id={`details-${spec.id}`} className="spec-details bg-sunk">
          <td colSpan={6}>
            <dl className="flex flex-wrap gap-x-10 gap-y-3 px-4 py-4 text-sm desk:pl-12">
              <div className="min-w-0">
                <dt className="mb-1 text-xs text-muted">{l.specID}</dt>
                <dd className="break-all">
                  <code>{spec.id}</code>
                </dd>
              </div>
              {!unread && records.length > 0 && (
                <div>
                  <dt className="mb-1 text-xs text-muted">{l.records}</dt>
                  <dd className="flex flex-wrap gap-3">
                    {recordKinds.map((kind) => {
                      const record = records.find((r) => r.kind === kind);
                      return record && <RecordChip key={kind} kind={kind} state={record.state} />;
                    })}
                  </dd>
                </div>
              )}
              {verdict !== undefined && summary.revision && (
                <div className="min-w-0">
                  <dt className="mb-1 text-xs text-muted">{l.reviewedRevision}</dt>
                  <dd className="[overflow-wrap:anywhere]">
                    <code>{summary.revision}</code>
                  </dd>
                </div>
              )}
              {rechecking && (
                <div>
                  <dt className="mb-1 text-xs text-muted">{l.review}</dt>
                  <dd className="flex items-center gap-1.5">
                    <Icon name="clock" />
                    {l.recheckPending}
                  </dd>
                </div>
              )}
            </dl>
          </td>
        </tr>
      )}
    </>
  );
}

// RecordChip names a record with the icon of its state, and the word of the
// state unless the record is recognized.
function RecordChip({ kind, state }: { kind: string; state: string }) {
  const l = useLabels();
  const look = lookOf(state);
  return (
    <span
      className={`inline-flex items-center gap-1 text-sm whitespace-nowrap ${inkClass[look.tone]}`}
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
