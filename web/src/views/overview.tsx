import { Link } from "@tanstack/react-router";
import type { Evaluation, Spec } from "../api.gen";
import { counted, locks, recordKinds, shortRevision, standing, type Counted } from "../facts";
import { Indicators, LockNotice, formatTime, useSpec } from "../frame";
import { Icon } from "../icons";
import { count, fill, useLabels, useLanguage, type Labels } from "../labels";
import { Inline, Mark, Panel, Phrase, Severity, useTitle } from "../parts";
import { Action } from "../marks";
import { resolutions } from "../verdicts";
import { lookOf, toneClass } from "../states";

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
      <div className="grid grid-cols-1 gap-4 trio:grid-cols-[minmax(0,7fr)_minmax(0,5fr)]">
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
    </main>
  );
}

interface Part {
  spec: Spec;
  params: { month: string; day: string };
}

const row = "flex min-h-11 items-center gap-3 px-4 py-2 text-ink hover:bg-sunk";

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
  if (!latest && !pending) {
    return (
      <p
        className={`flex items-center gap-2 rounded-lg px-4 py-2.5 ${toneClass.grey}`}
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
              {latest.failing.map((result) => (
                <span
                  key={result.id}
                  className="mr-2 inline-flex items-center gap-1"
                  data-failing={result.id}
                >
                  <code>{result.id}</code>
                  <span translate="no">{result.status}</span>
                </span>
              ))}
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
      className={`flex flex-wrap items-start gap-x-3 gap-y-1 rounded-lg px-4 py-2.5 ${toneClass[tone]}`}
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
        className="flex min-h-11 w-full items-center pl-7 font-medium text-blue-ink desk:min-h-6 desk:w-auto desk:pl-0"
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
                <code className="w-20 shrink-0 text-sm text-blue-ink">{id}</code>
                {finding && <Severity token={finding.severity} />}
                <span className="min-w-0 flex-1" data-written="">
                  {finding?.title}
                </span>
                <Icon name="chevron-right" />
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
        <Link
          to="/specs/$month/$day/read/$record"
          params={params2}
          search={{ line: spec.purpose.line }}
          id="overview-purpose-line"
          className="inline-flex min-h-11 items-center gap-1 font-mono text-blue-ink desk:min-h-6"
          data-purpose-line={spec.purpose.line}
        >
          <Icon name="file-text" />
          <span translate="no">requirements.md L{spec.purpose.line}</span>
        </Link>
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
          className="inline-flex min-h-11 items-center font-medium text-blue-ink desk:min-h-6"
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
      <span className="w-24 shrink-0 text-right text-sm whitespace-nowrap">
        {fill(l.itemsMarked, { marked, total })}
        {total > marked && (
          <span className="block text-xs text-grey-ink">
            {fill(l.openCount, { n: total - marked })}
          </span>
        )}
      </span>
    </>
  );
}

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
      aside={fill(l.itemsMarkedOfTotal, {
        marked: summary.items.marked,
        total: summary.items.total,
      })}
    >
      <ul className="divide-y divide-line">
        {summary.milestones.map((m) => (
          <li key={m.id}>
            <Link
              to="/specs/$month/$day/plan"
              params={params}
              search={{ m: m.id }}
              id={`overview-milestone-${m.id}`}
              className={row}
              data-milestone={m.id}
            >
              <code className="w-10 shrink-0 text-sm text-blue-ink">{m.id}</code>
              <span className="min-w-0 flex-1 font-medium" data-written="">
                <Inline text={titles.get(m.id) ?? ""} />
              </span>
              {m.reopenings > 0 && (
                <span
                  className="flex items-center gap-1 text-sm text-amber-ink"
                  data-reopened={m.reopenings}
                >
                  <Icon name="rotate-ccw" />
                  {m.reopenings === 1 ? l.reopenedOnce : fill(l.reopenedTimes, { n: m.reopenings })}
                </span>
              )}
              <Progress marked={m.marked} total={m.total} />
            </Link>
          </li>
        ))}
        {summary.final.total > 0 && (
          <li>
            <Link
              to="/specs/$month/$day/plan"
              params={params}
              search={{ m: "final" }}
              id="overview-final"
              className={`${row} bg-sunk`}
              data-final=""
            >
              <Icon name="list-checks" />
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
                  {record.state !== "recognized" && <Mark token={record.state} />}
                  <span className="min-w-0 flex-1 text-sm text-grey-ink" data-counted="">
                    {countKeys
                      .filter((key) => what[key] !== undefined)
                      .map((key) => count(l, key, what[key]!))
                      .join(" · ")}
                  </span>
                  <span className="text-xs whitespace-nowrap text-grey-ink">
                    {count(l, "lines", record.lines)}
                  </span>
                  <Icon name="chevron-right" />
                </Link>
              </li>
            );
          })}
      </ul>
    </Panel>
  );
}

// Evaluations lists every evaluation with its own verdict and revision, its
// findings and its results. Each colors its own row alone.
function Evaluations({ spec, params }: Part) {
  const l = useLabels();
  const { evaluations } = spec.records.review;
  return (
    <Panel
      title={l.review}
      id="overview-evaluations"
      aside={count(l, "evaluations", evaluations.length)}
    >
      <ul className="divide-y divide-line">
        {evaluations.map((evaluation, i) => {
          const statuses = new Map<string, number>();
          for (const result of evaluation.results) {
            statuses.set(result.status, (statuses.get(result.status) ?? 0) + 1);
          }
          return (
            <li key={evaluation.line}>
              <Link
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: evaluation.line }}
                id={`overview-evaluation-${evaluation.line}`}
                className="block space-y-1 px-4 py-2.5 text-ink hover:bg-sunk"
                data-evaluation={i + 1}
              >
                <span className="flex flex-wrap items-center gap-2 text-sm">
                  <span className="text-grey-ink">{fill(l.evaluation, { n: i + 1 })}</span>
                  <Mark token={evaluation.verdict} />
                  <Revision revision={evaluation.revision} />
                  {i === spec.summary.latest && (
                    <span className="ml-auto font-medium text-blue-ink">{l.latest}</span>
                  )}
                </span>
                <span className="flex flex-wrap gap-x-3 text-sm">
                  <b>
                    {fill(l.openCount, { n: evaluation.open.length })} ·{" "}
                    {fill(l.resolved, { n: resolutions(evaluation) })}
                  </b>
                  <span className="text-grey-ink">
                    {[...statuses].map(([status, n], j) => (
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
        <p className="px-4 py-3 text-sm text-grey-ink">{l.noEntryYet}</p>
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
                  className="block space-y-1 px-4 py-2.5 text-ink hover:bg-sunk"
                  data-entry={event.line}
                >
                  <span className="flex flex-wrap items-center gap-2 text-sm">
                    <Action action={event.action} />
                    {event.ids.length > 0 && (
                      <code className="font-semibold">
                        {event.ids[0]}
                        {event.ids.length > 1 && ` · ${count(l, "items", event.ids.length)}`}
                      </code>
                    )}
                    {event.phase && (
                      <span className="rounded bg-grey-ground px-1.5 text-grey-ink" translate="no">
                        {event.phase}
                      </span>
                    )}
                    {event.revision && (
                      <code title={event.revision}>{shortRevision(event.revision)}</code>
                    )}
                    <code className="ml-auto text-blue-ink">L{event.line}</code>
                  </span>
                  <span className="block truncate text-sm text-grey-ink" data-written="">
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
            className="flex min-h-11 items-center border-t border-line px-4 font-medium text-blue-ink"
          >
            {fill(l.allEntries, { n: events.length })}
          </Link>
        </>
      )}
    </Panel>
  );
}

// Revision shows the first word of the revision an evaluation names, with the
// whole of it on hover.
function Revision({ revision }: { revision: string }) {
  return (
    <code title={revision} data-revision={revision}>
      {shortRevision(revision)}
    </code>
  );
}
