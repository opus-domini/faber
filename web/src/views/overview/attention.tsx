import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { Heading, Panel } from "../../components/panel";
import { linkedBy, waitingIn } from "../../domain/attention";
import { locks, standing } from "../../domain/facts";
import { count, fill, useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { ExitLabel, exitLink } from "../../spec/exit";
import { responseState } from "../../spec/impact";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill } from "../../spec/marks";
import { RecordContent } from "../../spec/record-content";
import { overviewRow } from "./rows";

// A row here stands inside a panel, on the gutter of its head.
const panelRow = `${overviewRow} px-4`;

// Attention lists what the records still leave open, each row leading to the
// view that holds it, and says what was looked at and has nothing open.
export function Attention() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { latest } = standing(spec);
  const waiting = waitingIn(spec);
  const titles = new Map(spec.records.plan.milestones.map((m) => [m.id, m.text]));
  const total = spec.summary.items.total + spec.summary.final.total;
  const rows: ReactNode[] = [];
  const settled: string[] = [];

  if (latest) {
    const { evaluation, failing } = latest;
    const review = (key: string, label: string) => (
      <Link
        key={key}
        to="/specs/$month/$day/review"
        params={params}
        search={{ rv: evaluation.id }}
        id={`overview-attention-${key}`}
        className={panelRow}
        data-attention={key}
      >
        <span>{label}</span>
      </Link>
    );
    const { open, results } = evaluation;
    if (open.length > 0) {
      rows.push(
        review("findings", fill(count(l, "findingsAfter", open.length), { id: evaluation.id })),
      );
    } else {
      settled.push(fill(l.noFindingAfter, { id: evaluation.id }));
    }
    if (failing.length > 0) {
      rows.push(
        review(
          "criteria",
          fill(count(l, "failingAt", failing.length), {
            id: evaluation.id,
            total: results.length,
          }),
        ),
      );
    } else if (results.length > 0) {
      settled.push(fill(count(l, "passingAt", results.length), { id: evaluation.id }));
    }
  }
  for (const { record, choice } of waiting.choices) {
    rows.push(
      <Link
        key={choice.id}
        to="/specs/$month/$day/read/$record"
        params={{ ...params, record }}
        search={{ line: choice.line }}
        id={`overview-choice-${choice.id}`}
        className={panelRow}
        data-attention={choice.id}
      >
        <DeclarationPill id={choice.id} size="sm" />
        <span className={`min-w-0 flex-1 ${rowText}`} data-written="">
          <Inline text={choice.title} />
        </span>
      </Link>,
    );
  }
  if (waiting.choices.length === 0 && waiting.questions > 0) {
    settled.push(count(l, "questionsAnswered", waiting.questions));
  }
  for (const { id, open } of waiting.milestones) {
    rows.push(
      <Link
        key={id}
        to="/specs/$month/$day/plan"
        params={params}
        search={{ m: id }}
        id={`overview-milestone-${id}`}
        className={panelRow}
        data-milestone={id}
      >
        <code className="shrink-0 font-semibold" translate="no">
          {id}
        </code>
        <span className={`min-w-0 flex-1 ${rowText}`} data-written="">
          <Inline text={titles.get(id) ?? ""} />
        </span>
        <span className="shrink-0 text-muted">{fill(l.openCount, { n: open })}</span>
      </Link>,
    );
  }
  if (waiting.final > 0) {
    rows.push(
      <Link
        key="final"
        to="/specs/$month/$day/plan"
        params={params}
        search={{ m: "final" }}
        id="overview-final"
        className={panelRow}
        data-final=""
      >
        <span className="min-w-0 flex-1">{l.finalChecks}</span>
        <span className="shrink-0 text-muted">{fill(l.openCount, { n: waiting.final })}</span>
      </Link>,
    );
  }
  if (spec.summary.plan && total > 0 && waiting.milestones.length === 0 && waiting.final === 0) {
    settled.push(count(l, "allMarked", total));
  }
  const next = latest && latest.evaluation.next.line > 0 ? latest.evaluation : undefined;
  return (
    <Panel title={l.choiceAttention} id="overview-attention">
      {rows.length > 0 ? (
        <ul className="divide-y divide-line">
          {rows.map((row, i) => (
            <li key={i}>{row}</li>
          ))}
        </ul>
      ) : (
        <p className="px-4 pt-3 font-semibold" data-nothing-open="">
          {l.nothingOpen}
        </p>
      )}
      <div className={`space-y-4 px-4 py-3 ${rows.length > 0 ? "border-t border-line" : "pt-1"}`}>
        {settled.length > 0 && (
          <p className="text-sm text-muted" data-settled="">
            {settled.join(" · ")}
          </p>
        )}
        {next && (
          <section className="space-y-1.5" data-next-step="">
            <Heading title={l.nextStep} />
            <blockquote className="border-l-2 border-line pl-3">
              <RecordContent content={next.next} data-written="" />
            </blockquote>
            <p className="flex flex-wrap items-center gap-x-2 text-xs text-muted">
              <code translate="no">{next.id}</code>
              <LineLink
                params={params}
                record="review"
                line={next.next.line}
                id="overview-next-step"
              />
            </p>
          </section>
        )}
        <Impacts />
      </div>
    </Panel>
  );
}

// Impacts says how many impacts an item of the plan names. An impact that no
// item names is no gap: the plan can answer it in prose.
function Impacts() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { requirements } = spec.records;
  const { impacts } = requirements;
  if (impacts.length === 0) return null;
  const named = impacts.filter((impact) => linkedBy(spec, impact.id, "Addressed by").length > 0);
  const complete = requirements.impact_plan === "complete";
  return (
    <section className="space-y-0.5" data-impacts="">
      <Heading title={l.forContext} />
      <p className="text-sm">
        {complete
          ? fill(count(l, "impactsNamed", impacts.length), { named: named.length })
          : `${count(l, "impacts", impacts.length)} · ${responseState(l, requirements, impacts[0]!.id)}`}
      </p>
      {complete && named.length < impacts.length && (
        <p className="text-sm text-muted">{l.impactsInProse}</p>
      )}
      {!locks(spec).trace && (
        <Link
          to="/specs/$month/$day/trace"
          params={params}
          search={{ group: "impacts" }}
          id="overview-impacts"
          className={exitLink}
        >
          <ExitLabel about={l.impacts}>{l.trace}</ExitLabel>
        </Link>
      )}
    </section>
  );
}
