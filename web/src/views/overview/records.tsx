import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { counted, locks, recordKinds, type Counted, type RecordKind } from "../../domain/facts";
import { resolutions } from "../../domain/verdicts";
import { count, fill, useLabels, type Labels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { RecordState, Verdict } from "../../spec/marks";

const countKeys: (keyof Counted)[] = ["criteria", "milestones", "items", "entries"];

const names: Record<RecordKind, keyof Labels> = {
  requirements: "requirementsRecord",
  research: "researchRecord",
  plan: "plan",
  execution: "executionRecord",
  review: "review",
};

// The view that holds the work of a record. Read shows the others, and any
// record whose view is locked.
const viewOf = { plan: "plan", execution: "evidence", review: "review" } as const;

const card =
  "flex h-full min-w-0 flex-col gap-1 rounded-panel border border-line bg-panel px-4 py-3 text-sm text-ink hover:bg-hover";

// Records gives one card to each record of the spec, in the order the work
// goes through them, with what the inspection counted in it.
export function Records() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const lock = locks(spec);
  const present = recordKinds.filter((kind) => spec.records[kind].state !== "absent");
  return (
    <nav aria-label={l.records} data-panel="overview-records">
      <ul className="grid grid-cols-1 gap-3 sm:grid-cols-2 trio:auto-cols-fr trio:grid-flow-col trio:grid-cols-none">
        {present.map((kind) => {
          const view = kind in viewOf ? viewOf[kind as keyof typeof viewOf] : undefined;
          const props = {
            id: `overview-record-${kind}`,
            className: card,
            "data-overview-record": kind,
          };
          return (
            <li key={kind} className="min-w-0">
              {view && !lock[view] ? (
                <Link {...props} to={`/specs/$month/$day/${view}`} params={params}>
                  <Facts kind={kind} />
                </Link>
              ) : (
                <Link
                  {...props}
                  to="/specs/$month/$day/read/$record"
                  params={{ ...params, record: kind }}
                >
                  <Facts kind={kind} />
                </Link>
              )}
            </li>
          );
        })}
      </ul>
    </nav>
  );
}

function Facts({ kind }: { kind: RecordKind }) {
  const { data: spec } = useSpec();
  const l = useLabels();
  const record = spec.records[kind];
  const what = counted(record);
  const facts = countKeys
    .filter((key) => what[key] !== undefined)
    .map((key) => count(l, key, what[key]!));
  if (kind === "requirements" && record.state === "recognized") {
    const goals = record.scope.filter((item) => item.id.startsWith("G-")).length;
    facts.unshift(
      ...(goals > 0 ? [count(l, "goals", goals)] : []),
      count(l, "rules", Object.keys(record.rules).length),
    );
  }
  if (kind === "plan" && spec.records.plan.final.length > 0) {
    facts.push(count(l, "finalChecks", spec.records.plan.final.length));
  }
  if (kind === "research") facts.push(count(l, "lines", record.lines));
  return (
    <>
      <span className="flex flex-wrap items-baseline justify-between gap-x-2">
        <b>{l[names[kind]]}</b>
        <code className="text-xs text-muted" translate="no">
          {kind}.md
        </code>
      </span>
      {record.state !== "recognized" && (
        <span>
          <RecordState state={record.state} ground={false} />
        </span>
      )}
      {facts.length > 0 && (
        <span className="text-muted" data-counted="">
          {facts.join(" · ")}
        </span>
      )}
      {kind === "execution" && <Marked />}
      {kind === "review" && <Verdicts />}
    </>
  );
}

// Marked gives the days the entries span and what the work marked.
function Marked() {
  const { data: spec } = useSpec();
  const l = useLabels();
  const { events } = spec.records.execution;
  const { items, final, plan } = spec.summary;
  const dates = events
    .map((event) => event.date)
    .filter((date) => /^\d/.test(date))
    .sort();
  const [first, last] = [dates[0], dates.at(-1)];
  const lines: ReactNode[] = [];
  if (first && last) {
    lines.push(first === last ? first : fill(l.dateRange, { first, last }));
  }
  if (plan) {
    lines.push(
      fill(final.total > 0 ? l.markedWithFinal : l.markedItems, {
        marked: items.marked + final.marked,
        total: items.total + final.total,
      }),
    );
  }
  return lines.map((line, i) => (
    <span key={i} className="text-muted">
      {line}
    </span>
  ));
}

// More evaluations than this fold the earlier ones into their count: the
// history of the days under the cards names every one.
const verdictsShown = 3;

// Verdicts gives each evaluation its own verdict, and colors its line alone.
function Verdicts() {
  const l = useLabels();
  const { evaluations } = useSpec().data.records.review;
  const earlier = evaluations.length > verdictsShown ? evaluations.length - verdictsShown : 0;
  const lines = evaluations.slice(earlier).map((evaluation, i) => {
    const resolved = resolutions(evaluation);
    return (
      <span
        key={evaluation.line}
        className="flex flex-wrap items-center gap-x-2 text-muted"
        data-evaluation={earlier + i + 1}
      >
        <code translate="no">{evaluation.id}</code>
        <Verdict verdict={evaluation.verdict} ground={false} />
        {evaluation.complete && (
          <span>
            {fill(l.openCount, { n: evaluation.open.length })}
            {resolved > 0 && ` · ${count(l, "resolved", resolved)}`}
          </span>
        )}
      </span>
    );
  });
  return (
    <>
      {earlier > 0 && <span className="text-muted">{count(l, "earlierEvaluations", earlier)}</span>}
      {lines}
    </>
  );
}
