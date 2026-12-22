import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Event, Evaluation } from "../../api.gen";
import { Panel } from "../../components/panel";
import { locks, type RecordKind } from "../../domain/facts";
import { actionsOf, storyOf } from "../../domain/story";
import { resultsOf } from "../../domain/verdicts";
import { count, fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { statusLabel } from "../../i18n/status";
import { useSpec } from "../../spec/context";
import { ExitLabel, exitLink } from "../../spec/exit";
import { DeclarationPill, Verdict } from "../../spec/marks";
import { IDs } from "./rows";

// History tells how the work got here: what each day holds, record by record.
export function History() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const days = storyOf(spec);
  if (days.length === 0) return null;
  const reopened = spec.records.execution.events.filter((e) => e.action === "Reopened").length;
  return (
    <Panel title={l.howItGotHere} id="overview-history">
      <div className="space-y-4 px-4 py-3">
        <p className="text-sm text-muted">{l.datesNotTimes}</p>
        <ol className="space-y-4">
          {days.map((day) => (
            <li key={day.date} data-day={day.date}>
              <h4 className="border-b border-line pb-1 text-sm font-semibold">
                {day.date === "" ? l.undated : <span translate="no">{day.date}</span>}
              </h4>
              <dl className="mt-1.5 grid grid-cols-1 gap-x-3 gap-y-1.5 text-sm desk:grid-cols-[8rem_minmax(0,1fr)]">
                {day.choices.map(({ record, ids }) => (
                  <Line key={record} record={record}>
                    <p>
                      <Phrase label={l.choicesOn} values={{ ids: <IDs ids={ids} /> }} />
                    </p>
                  </Line>
                ))}
                {day.entries.length > 0 && (
                  <Line record="execution">
                    <Entries entries={day.entries} />
                  </Line>
                )}
                {day.evaluations.length > 0 && (
                  <Line record="review">
                    {day.evaluations.map(({ number, evaluation }) => (
                      <Judged key={evaluation.line} number={number} evaluation={evaluation} />
                    ))}
                  </Line>
                )}
              </dl>
            </li>
          ))}
        </ol>
        {!locks(spec).evidence && spec.records.execution.events.length > 0 && (
          <p className="flex flex-wrap items-center gap-x-3 border-t border-line pt-2 text-sm text-muted">
            {reopened > 0 && <span>{count(l, "reopenedIn", reopened)}</span>}
            <Link
              to="/specs/$month/$day/evidence"
              params={params}
              id="overview-all-entries"
              className={exitLink}
            >
              <ExitLabel>{count(l, "allEntries", spec.records.execution.events.length)}</ExitLabel>
            </Link>
          </p>
        )}
      </div>
    </Panel>
  );
}

function Line({ record, children }: { record: RecordKind; children: ReactNode }) {
  return (
    <>
      <dt className="font-mono text-xs/5 text-muted" translate="no">
        {record}.md
      </dt>
      <dd className="min-w-0 space-y-1" data-day-record={record}>
        {children}
      </dd>
    </>
  );
}

function Entries({ entries }: { entries: Event[] }) {
  const l = useLabels();
  const named = [...new Set(entries.flatMap((entry) => entry.findings))].sort();
  return (
    <p>
      <IDs ids={entries.map((entry) => entry.id)} />
      {" · "}
      {actionsOf(entries)
        .map(({ action, count: n }) => `${n} ${statusLabel(l, action)}`)
        .join(", ")}
      {named.length > 0 && (
        <>
          {" · "}
          <Phrase label={l.entriesName} values={{ ids: <IDs ids={named} /> }} />
        </>
      )}
    </p>
  );
}

function Judged({ number, evaluation }: { number: number; evaluation: Evaluation }) {
  const { params } = useSpec();
  const l = useLabels();
  const { tallies } = resultsOf(evaluation.results);
  const facts = tallies.map(({ status, count: n }) => `${n} ${statusLabel(l, status, n)}`);
  if (evaluation.complete) facts.push(fill(l.findingsOpen, { n: evaluation.open.length }));
  return (
    <p className="flex flex-wrap items-center gap-x-2 gap-y-0.5" data-evaluation={number}>
      <Link
        to="/specs/$month/$day/review"
        params={params}
        search={{ rv: evaluation.id }}
        id={`overview-evaluation-${evaluation.line}`}
        className="inline-flex min-h-target items-center rounded-control desk:min-h-0 hover:[&_code]:underline"
      >
        <DeclarationPill id={evaluation.id} size="sm" />
      </Link>
      <Verdict verdict={evaluation.verdict} ground={false} />
      <span className="text-muted">{facts.join(" · ")}</span>
    </p>
  );
}
