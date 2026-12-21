import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { lookOf } from "../../components/states";
import { locks, standing, type Standing as Standings } from "../../domain/facts";
import { count, fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useSpec } from "../../spec/context";
import { ExitLabel, exitLink } from "../../spec/exit";
import { Phase, Severity, Status, Verdict } from "../../spec/marks";
import { Revision, overviewRow } from "./rows";

const band = "rounded-panel border border-line bg-panel px-4 py-3 desk:px-5 desk:py-4";

// Standing says where the review of the spec stands: the verdict of the
// latest completed evaluation, what it left open, and the evaluation that is
// pending after it apart.
export function Standing() {
  const l = useLabels();
  const { latest, pending } = standing(useSpec().data);
  if (!latest && !pending) {
    return (
      <p
        className={`flex items-center gap-2 text-muted ${band}`}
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
      {latest && <Latest latest={latest} />}
      {pending && (
        <section
          className={`flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted ${band}`}
          data-standing="pending"
          data-tone="grey"
        >
          <Icon name="circle" />
          <p className="min-w-0 flex-1">
            <Phrase
              label={l.pendingAt}
              values={{
                id: <code translate="no">{pending.evaluation.id}</code>,
                revision: <Revision revision={pending.evaluation.revision} />,
              }}
            />
          </p>
          <ReviewLink id="overview-standing-pending" evaluation={pending.evaluation.id} />
        </section>
      )}
    </div>
  );
}

function ReviewLink({ id, evaluation }: { id: string; evaluation: string }) {
  const l = useLabels();
  const { params } = useSpec();
  return (
    <Link
      to="/specs/$month/$day/review"
      params={params}
      search={{ rv: evaluation }}
      id={id}
      className={exitLink}
    >
      <ExitLabel>{fill(l.openInReview, { id: evaluation })}</ExitLabel>
    </Link>
  );
}

function Latest({ latest }: { latest: NonNullable<Standings["latest"]> }) {
  const l = useLabels();
  const { evaluation, failing } = latest;
  const { open, results } = evaluation;
  const id = <code translate="no">{evaluation.id}</code>;
  const verdict = <Verdict verdict={evaluation.verdict} ground={false} />;
  return (
    <section
      className={`border-l-4 border-l-accent ${band}`}
      data-standing="latest"
      data-tone={lookOf(evaluation.verdict).tone}
    >
      <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-2">
        <div className="min-w-0 flex-[1_1_28rem] space-y-1.5">
          <p className="text-lg leading-snug font-semibold">
            {/^\d/.test(evaluation.date) ? (
              <Phrase
                label={l.verdictOn}
                values={{ verdict, id, date: <span translate="no">{evaluation.date}</span> }}
              />
            ) : (
              <Phrase label={l.verdictIn} values={{ verdict, id }} />
            )}{" "}
            {open.length === 0 ? l.noFindingLeft : count(l, "findingsLeft", open.length)}{" "}
            {results.length > 0 &&
              (failing.length === 0
                ? count(l, "allPass", results.length)
                : fill(count(l, "notPassing", failing.length), { total: results.length }))}
          </p>
          <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-muted">
            <Phase phase={evaluation.phase} />
            <Phrase
              label={l.judgedRevision}
              values={{ revision: <Revision revision={evaluation.revision} /> }}
            />
          </p>
        </div>
        <ReviewLink id="overview-standing-latest" evaluation={evaluation.id} />
      </div>
      {open.length + failing.length > 0 && <LeftOpen latest={latest} />}
    </section>
  );
}

// LeftOpen lists what the evaluation left to do: its open findings, then the
// criteria that do not pass, each leading to the view that holds it.
function LeftOpen({ latest }: { latest: NonNullable<Standings["latest"]> }) {
  const { data: spec, params } = useSpec();
  const { evaluation, failing } = latest;
  const { findings } = spec.records.review;
  const traced = !locks(spec).trace;
  const row = (id: string, mark: ReactNode, text: string) => (
    <>
      <code className="w-20 shrink-0 font-semibold" translate="no">
        {id}
      </code>
      <span className="w-24 shrink-0">{mark}</span>
      <span
        className={`min-w-0 flex-1 basis-60 ${rowText}`}
        translate={text === id ? "no" : undefined}
        data-written=""
      >
        <Inline text={text} />
      </span>
    </>
  );
  const shape = `${overviewRow} flex-wrap px-2 -mx-2 rounded-control`;
  return (
    <ul className="mt-3 border-t border-line pt-2" data-open-findings="">
      {evaluation.open.map((id) => {
        const finding = findings.find((f) => f.id === id);
        return (
          <li key={id}>
            <Link
              to="/specs/$month/$day/review"
              params={params}
              search={{ rv: evaluation.id, finding: id }}
              id={`overview-finding-${id}`}
              className={shape}
              data-finding={id}
            >
              {row(id, finding && <Severity token={finding.severity} />, finding?.title ?? "")}
            </Link>
          </li>
        );
      })}
      {failing.map((result) => {
        const cells = row(
          result.id,
          <Status token={result.status} ground={false} />,
          spec.records.requirements.criteria.find((c) => c.id === result.id)?.text ?? result.text,
        );
        return (
          <li key={result.id}>
            {traced ? (
              <Link
                to="/specs/$month/$day/trace"
                params={params}
                search={{ ac: result.id }}
                id={`overview-failing-${result.id}`}
                className={shape}
                data-failing={result.id}
              >
                {cells}
              </Link>
            ) : (
              <span className={shape} data-failing={result.id}>
                {cells}
              </span>
            )}
          </li>
        );
      })}
    </ul>
  );
}
