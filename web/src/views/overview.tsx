import { Link } from "@tanstack/react-router";
import type { Evaluation, Spec } from "../api.gen";
import { Icon } from "../components/icons";
import { Inline } from "../components/inline";
import { rowText, subgridRow } from "../components/layout";
import { Mark, Severity } from "../components/mark";
import { Panel } from "../components/panel";
import { lookOf, toneClass } from "../components/states";
import {
  counted,
  locks,
  recordKinds,
  shortRevision,
  standing,
  type Counted,
} from "../domain/facts";
import { resolutions, resultsOf } from "../domain/verdicts";
import { count, fill, useLabels, useLanguage, type Labels } from "../i18n/labels";
import { Phrase } from "../i18n/phrase";
import { formatTime } from "../i18n/time";
import { useTitle } from "../navigation/title";
import { useSpec } from "../spec/context";
import { Indicators } from "../spec/indicators";
import { LineLink } from "../spec/line-link";
import { LockNotice } from "../spec/locks";
import { Action, Phase, RecordState, ReopenedChip } from "../spec/marks";

// Overview is the entry of a spec: where its review stands, its purpose, its
// milestones and final checks, its records, its evaluations and its latest
// evidence, in that order. Every part leads to the view that holds its detail.
export function Overview() {
  const { data: spec, params, dataUpdatedAt } = useSpec();
  const l = useLabels();
  useTitle(l.overview, spec.title);
  const lock = locks(spec);
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.overview}
      </h2>
      <LockNotice spec={spec} />
      <div className="desk:hidden">
        <Indicators spec={spec} place="overview" />
      </div>
      <Standing spec={spec} params={params} />
      <div className="@container">
        <div className="grid grid-cols-1 items-start gap-4 @4xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
          <div className="space-y-4">
            <OpenFindings spec={spec} params={params} />
            <Purpose spec={spec} params={params} />
            {!lock.plan && <Milestones spec={spec} params={params} />}
            <Records spec={spec} params={params} readAt={dataUpdatedAt} />
          </div>
          <div className="space-y-4">
            {spec.records.review.evaluations.length > 0 && (
              <Evaluations spec={spec} params={params} />
            )}
            {!lock.plan && <LatestEvidence spec={spec} params={params} />}
          </div>
        </div>
      </div>
    </main>
  );
}

interface Part {
  spec: Spec;
  params: { month: string; day: string };
}

const row = "flex min-h-target items-center gap-3 px-4 py-2 text-sm text-ink hover:bg-hover";

function lead(l: Labels, verdict: string) {
  switch (verdict) {
    case "APPROVED":
      return l.approves;
    case "CHANGES_REQUESTED":
      return l.asksForChanges;
    case "BLOCKED":
      return l.isBlocked;
    default:
      return <Phrase label={l.gives} values={{ verdict: <span translate="no">{verdict}</span> }} />;
  }
}

// Standing is the sentence on the latest completed evaluation, in the tone of
// its verdict, and the evaluation pending after it apart, in grey.
function Standing({ spec, params }: Part) {
  const l = useLabels();
  const { latest, pending } = standing(spec);
  const traced = !locks(spec).trace;
  if (!latest && !pending) {
    return (
      <p
        className={`flex items-center gap-2 rounded-panel px-4 py-2.5 ${toneClass.grey}`}
        data-standing="none"
        data-tone="grey"
      >
        <Icon name="circle" />
        {l.noEvaluationYet}
      </p>
    );
  }
  return (
    <div className="space-y-2">
      {latest && (
        <Sentence
          tone={lookOf(latest.evaluation.verdict).tone}
          icon={lookOf(latest.evaluation.verdict).icon}
          data="latest"
          params={params}
          evaluation={latest.evaluation}
        >
          <b>{lead(l, latest.evaluation.verdict)}</b>{" "}
          <Phrase
            label={l.evaluationRead}
            values={{
              n: latest.number,
              revision: <Revision revision={latest.evaluation.revision} />,
            }}
          />{" "}
          {latest.evaluation.open.length === 0
            ? l.leftNoFinding
            : latest.evaluation.open.length === 1
              ? l.leftOneFinding
              : fill(l.leftFindings, { n: latest.evaluation.open.length })}{" "}
          {latest.failing.length === 0 ? (
            l.noCriterionFails
          ) : (
            <>
              {fill(latest.failing.length === 1 ? l.criterionFails : l.criteriaFail, {
                n: latest.failing.length,
                total: latest.evaluation.results.length,
              })}{" "}
              {latest.failing.map((result) =>
                traced ? (
                  <Link
                    key={result.id}
                    to="/specs/$month/$day/trace"
                    params={params}
                    search={{ ac: result.id }}
                    className="mr-2 inline-flex min-h-target items-center gap-1 underline-offset-4 hover:underline desk:min-h-0"
                    data-failing={result.id}
                  >
                    <code>{result.id}</code>
                    <span translate="no">{result.status}</span>
                  </Link>
                ) : (
                  <span
                    key={result.id}
                    className="mr-2 inline-flex items-center gap-1"
                    data-failing={result.id}
                  >
                    <code>{result.id}</code>
                    <span translate="no">{result.status}</span>
                  </span>
                ),
              )}
            </>
          )}
        </Sentence>
      )}
      {pending && (
        <Sentence
          tone="grey"
          icon="circle"
          data="pending"
          params={params}
          evaluation={pending.evaluation}
        >
          <Phrase
            label={l.pendingAt}
            values={{
              n: pending.number,
              revision: <Revision revision={pending.evaluation.revision} />,
            }}
          />
        </Sentence>
      )}
    </div>
  );
}

function Sentence({
  tone,
  icon,
  data,
  params,
  evaluation,
  children,
}: {
  tone: keyof typeof toneClass;
  icon: Parameters<typeof Icon>[0]["name"];
  data: string;
  params: Part["params"];
  evaluation: Evaluation;
  children: React.ReactNode;
}) {
  const l = useLabels();
  return (
    <div
      className={`flex flex-wrap items-start gap-x-3 gap-y-1 rounded-panel px-4 py-2.5 ${toneClass[tone]}`}
      data-standing={data}
      data-tone={tone}
    >
      <span className="mt-1">
        <Icon name={icon} />
      </span>
      <p className="min-w-0 flex-1">{children}</p>
      <Link
        to="/specs/$month/$day/review"
        params={params}
        search={{ rv: evaluation.line }}
        id={`overview-standing-${data}`}
        className="flex min-h-target w-full items-center pl-7 font-medium text-accent desk:min-h-6 desk:w-auto desk:pl-0"
      >
        {l.openTheReview}
      </Link>
    </div>
  );
}

// OpenFindings lists the findings the latest completed evaluation left open,
// before the purpose.
function OpenFindings({ spec, params }: Part) {
  const l = useLabels();
  const { latest } = standing(spec);
  if (!latest || latest.evaluation.open.length === 0) {
    return null;
  }
  const findings = spec.records.review.findings;
  return (
    <Panel
      title={l.openAtLatest}
      aside={count(l, "findings", latest.evaluation.open.length)}
      id="overview-open"
    >
      <ul className="divide-y divide-line" data-open-findings="">
        {latest.evaluation.open.map((id) => {
          const finding = findings.find((f) => f.id === id);
          return (
            <li key={id}>
              <Link
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: latest.evaluation.line, finding: id }}
                id={`overview-finding-${id}`}
                className={row}
                data-finding={id}
              >
                <code className="w-20 shrink-0 text-sm text-accent">{id}</code>
                {finding && <Severity token={finding.severity} />}
                <span className={`min-w-0 flex-1 ${rowText}`} data-written="">
                  {finding && <Inline text={finding.title} />}
                </span>
              </Link>
            </li>
          );
        })}
      </ul>
    </Panel>
  );
}

// Purpose is the first paragraph of the summary of the requirements, with the
// line it comes from.
function Purpose({ spec, params }: Part) {
  const l = useLabels();
  if (spec.purpose.line === 0) {
    return null;
  }
  const params2 = { ...params, record: "requirements" };
  return (
    <Panel
      title={l.purpose}
      id="overview-purpose"
      aside={
        <LineLink
          params={params}
          record="requirements"
          line={spec.purpose.line}
          id="overview-purpose-line"
          data={{ "data-purpose-line": spec.purpose.line }}
        />
      }
    >
      <div className="space-y-3 px-4 py-3">
        <div
          className="record"
          data-written=""
          dangerouslySetInnerHTML={{ __html: spec.purpose.html }}
        />
        <Link
          to="/specs/$month/$day/read/$record"
          params={params2}
          id="overview-read-requirements"
          className="inline-flex min-h-target items-center font-medium text-accent desk:min-h-6"
        >
          {l.readTheRequirements}
        </Link>
      </div>
    </Panel>
  );
}

function Progress({ marked, total }: { marked: number; total: number }) {
  const l = useLabels();
  return (
    <>
      <progress
        className="meter hidden w-20 desk:block"
        value={marked}
        max={total || 1}
        aria-hidden="true"
      />
      <span className="shrink-0 text-right text-sm whitespace-nowrap tabular-nums">
        {fill(l.itemsMarked, { marked, total })}
        {total > marked && (
          <span className="block text-xs text-muted">
            {fill(l.openCount, { n: total - marked })}
          </span>
        )}
      </span>
    </>
  );
}

// The columns of the milestones on a desk: the ID, the title, the meter and
// the count. Each row lays its cells on them, so every title starts at one x
// and has the same room.
const milestoneColumns = "desk:grid desk:grid-cols-[auto_minmax(0,1fr)_auto_auto] desk:gap-x-3";

// Milestones gives each milestone its marked and open items and how many times
// it was reopened, and the final checks apart.
function Milestones({ spec, params }: Part) {
  const l = useLabels();
  const { summary } = spec;
  const titles = new Map(spec.records.plan.milestones.map((m) => [m.id, m.text]));
  return (
    <Panel
      title={l.milestones}
      id="overview-milestones"
      aside={fill(count(l, "itemsMarkedOf", summary.items.total), {
        marked: summary.items.marked,
      })}
    >
      <ul className={`divide-y divide-line ${milestoneColumns}`}>
        {summary.milestones.map((m) => (
          <li key={m.id} className={subgridRow}>
            <Link
              to="/specs/$month/$day/plan"
              params={params}
              search={{ m: m.id }}
              id={`overview-milestone-${m.id}`}
              className={`${row} ${subgridRow}`}
              data-milestone={m.id}
            >
              <code className="shrink-0 text-sm text-accent">{m.id}</code>
              <span className="min-w-0 flex-1">
                <span className="block font-medium break-words" data-written="">
                  <Inline text={titles.get(m.id) ?? ""} />
                </span>
                {m.reopenings > 0 && (
                  <span className="mt-1 block">
                    <ReopenedChip n={m.reopenings} />
                  </span>
                )}
              </span>
              <Progress marked={m.marked} total={m.total} />
            </Link>
          </li>
        ))}
        {summary.final.total > 0 && (
          <li className={subgridRow}>
            <Link
              to="/specs/$month/$day/plan"
              params={params}
              search={{ m: "final" }}
              id="overview-final"
              className={`${row} ${subgridRow} bg-muted-ground/60`}
              data-final=""
            >
              <span className="flex shrink-0 text-muted">
                <Icon name="list-checks" />
              </span>
              <span className="min-w-0 flex-1 font-medium">{l.finalChecks}</span>
              <Progress marked={summary.final.marked} total={summary.final.total} />
            </Link>
          </li>
        )}
      </ul>
    </Panel>
  );
}

const countKeys: (keyof Counted)[] = [
  "criteria",
  "milestones",
  "items",
  "entries",
  "evaluations",
  "findings",
];

// Records lists each record with its path and what the inspection counted.
function Records({ spec, params, readAt }: Part & { readAt: number }) {
  const l = useLabels();
  const language = useLanguage();
  return (
    <Panel
      title={l.records}
      id="overview-records"
      aside={fill(l.asReadAt, { time: formatTime(readAt, language) })}
    >
      <ul className="divide-y divide-line">
        {recordKinds
          .filter((kind) => spec.records[kind].state !== "absent")
          .map((kind) => {
            const record = spec.records[kind];
            const what = counted(record);
            return (
              <li key={kind}>
                <Link
                  to="/specs/$month/$day/read/$record"
                  params={{ ...params, record: kind }}
                  id={`overview-record-${kind}`}
                  className={row}
                  data-overview-record={kind}
                >
                  <Icon name="file-text" />
                  <code className="font-semibold">{kind}.md</code>
                  {record.state !== "recognized" && <RecordState state={record.state} />}
                  <span className="min-w-0 flex-1 text-sm text-muted" data-counted="">
                    {countKeys
                      .filter((key) => what[key] !== undefined)
                      .map((key) => count(l, key, what[key]!))
                      .join(" · ")}
                  </span>
                  <span className="text-xs whitespace-nowrap text-muted">
                    {count(l, "lines", record.lines)}
                  </span>
                </Link>
              </li>
            );
          })}
      </ul>
    </Panel>
  );
}

// Evaluations lists every evaluation with its own verdict, its revision, its
// findings and its results. Each colors its own row alone. The verdicts stand
// in one column; the revision opens the line under them, where the counts leave
// it room, so a narrow panel never cuts it to a letter.
function Evaluations({ spec, params }: Part) {
  const l = useLabels();
  const { evaluations } = spec.records.review;
  return (
    <Panel
      title={l.review}
      id="overview-evaluations"
      aside={count(l, "evaluations", evaluations.length)}
    >
      <ul className="grid grid-cols-[auto_minmax(0,1fr)_auto] gap-x-2 divide-y divide-line">
        {evaluations.map((evaluation, i) => {
          const { tallies } = resultsOf(evaluation.results);
          return (
            <li key={evaluation.line} className="col-span-full grid grid-cols-subgrid">
              <Link
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: evaluation.line }}
                id={`overview-evaluation-${evaluation.line}`}
                className="col-span-full grid grid-cols-subgrid items-center gap-y-1 px-4 py-2.5 text-sm text-ink hover:bg-hover"
                data-evaluation={i + 1}
              >
                <span className="whitespace-nowrap text-muted">
                  {fill(l.evaluation, { n: i + 1 })}
                </span>
                <span className="flex">
                  <Mark token={evaluation.verdict} />
                </span>
                <span className="font-medium whitespace-nowrap text-accent">
                  {i === spec.summary.latest ? l.latest : ""}
                </span>
                <span className="col-span-full flex min-w-0 flex-wrap gap-x-3">
                  <Revision revision={evaluation.revision} row />
                  <b>
                    {fill(l.openCount, { n: evaluation.open.length })} ·{" "}
                    {count(l, "resolved", resolutions(evaluation))}
                  </b>
                  <span className="text-muted">
                    {tallies.map(({ status, count: n }, j) => (
                      <span key={status}>
                        {j > 0 && " · "}
                        {n} <span translate="no">{status}</span>
                      </span>
                    ))}
                  </span>
                </span>
              </Link>
            </li>
          );
        })}
      </ul>
    </Panel>
  );
}

// LatestEvidence shows the latest four evidence entries, newest first, with a
// way to all of them.
function LatestEvidence({ spec, params }: Part) {
  const l = useLabels();
  const events = spec.records.plan.events;
  const latest = events.slice(-4).reverse();
  return (
    <Panel title={l.latestEvidence} id="overview-evidence" aside={l.newestFirst}>
      {latest.length === 0 ? (
        <p className="px-4 py-3 text-sm text-muted">{l.noEntryYet}</p>
      ) : (
        <>
          <ul className="divide-y divide-line">
            {latest.map((event) => (
              <li key={event.line}>
                <Link
                  to="/specs/$month/$day/evidence"
                  params={params}
                  search={{ entry: event.line }}
                  id={`overview-entry-${event.line}`}
                  className="block space-y-1 px-4 py-2.5 text-ink hover:bg-hover"
                  data-entry={event.line}
                >
                  <span className="flex items-start gap-2 text-sm">
                    <span className="flex min-w-0 flex-1 flex-wrap items-center gap-x-2 gap-y-1">
                      <Action action={event.action} />
                      {event.ids.length > 0 && (
                        <code className="font-semibold whitespace-nowrap">
                          {event.ids[0]}
                          {event.ids.length > 1 && ` · ${count(l, "items", event.ids.length)}`}
                        </code>
                      )}
                      {event.phase && <Phase phase={event.phase} />}
                      {event.revision && (
                        <code className="max-w-full truncate" title={event.revision}>
                          {shortRevision(event.revision)}
                        </code>
                      )}
                    </span>
                    <code className="shrink-0 pt-0.5 text-xs text-muted">L{event.line}</code>
                  </span>
                  <span className={`text-sm text-muted ${rowText}`} data-written="">
                    <Inline text={event.text} />
                  </span>
                </Link>
              </li>
            ))}
          </ul>
          <Link
            to="/specs/$month/$day/evidence"
            params={params}
            id="overview-all-entries"
            className="flex min-h-target items-center border-t border-line px-4 font-medium text-accent"
          >
            {fill(l.allEntries, { n: events.length })}
          </Link>
        </>
      )}
    </Panel>
  );
}

// Revision shows the revision an evaluation names, its commit alone when it
// starts with one, with the whole of it on hover. In a row, where the room
// ends, it is cut at its end.
function Revision({ revision, row = false }: { revision: string; row?: boolean }) {
  return (
    <code
      className={row ? "min-w-0 truncate" : undefined}
      title={revision}
      data-revision={revision}
    >
      {shortRevision(revision)}
    </code>
  );
}
