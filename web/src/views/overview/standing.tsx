import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { lookOf } from "../../components/states";
import { locks, standing, type Standing as Standings } from "../../domain/facts";
import { count, fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { phaseLabel } from "../../i18n/status";
import { useSpec } from "../../spec/context";
import { ExitLabel, exitLink } from "../../spec/exit";
import { Severity, Status, Verdict } from "../../spec/marks";
import { Revision, overviewRow } from "./rows";

// Standing says where the review of the spec stands: the verdict of the
// latest completed evaluation, what it left open, and the evaluation that is
// pending after it apart.
export function Standing() {
  const l = useLabels();
  const { latest, pending } = standing(useSpec().data);
  if (!latest && !pending) {
    return (
      <p className="flex items-center gap-2 py-2 text-muted" data-standing="none" data-tone="grey">
        <Icon name="circle" />
        <span className="caps-middle">{l.noEvaluationYet}</span>
      </p>
    );
  }
  return (
    <div className="space-y-3 py-2">
      {latest && <Latest latest={latest} />}
      {pending && (
        <section
          className="flex flex-wrap items-center gap-x-4 border-t border-line pt-3 text-sm text-muted"
          data-standing="pending"
          data-tone="grey"
        >
          <p className="flex min-w-0 items-center gap-2">
            <Icon name="circle" />
            <span className="min-w-0">
              <Phrase
                label={l.pendingAt}
                values={{
                  id: <code translate="no">{pending.evaluation.id}</code>,
                  revision: <Revision revision={pending.evaluation.revision} />,
                }}
              />
            </span>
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

// Latest writes the verdict as the headline of the spec, with what the
// evaluation left open under it and what it judged beside it. It stands on the
// page without a frame, so it reads before the cards of the records.
function Latest({ latest }: { latest: NonNullable<Standings["latest"]> }) {
  const l = useLabels();
  const { evaluation, failing } = latest;
  const { open, results } = evaluation;
  return (
    <section
      className="@container"
      data-standing="latest"
      data-tone={lookOf(evaluation.verdict).tone}
    >
      <div className="grid gap-x-3 gap-y-4 @2xl:grid-cols-2">
        <div>
          <p className="text-2xl leading-tight [&_svg]:size-6">
            <Verdict verdict={evaluation.verdict} ground={false} />
          </p>
          <p className="mt-1.5">
            {open.length === 0 ? l.noFindingLeft : count(l, "findingsLeft", open.length)}{" "}
            {results.length > 0 &&
              (failing.length === 0
                ? count(l, "allPass", results.length)
                : fill(count(l, "notPassing", failing.length), { total: results.length }))}
          </p>
          <ReviewLink id="overview-standing-latest" evaluation={evaluation.id} />
        </div>
        <dl className="grid grid-cols-[auto_minmax(0,1fr)] content-start items-baseline gap-x-4 gap-y-1.5 text-sm">
          <dt className="text-muted">{l.date}</dt>
          <dd>{evaluation.date === "Unrecorded" ? l.unrecorded : evaluation.date}</dd>
          {evaluation.phase && (
            <>
              <dt className="text-muted">{l.phase}</dt>
              <dd title={fill(l.recordedValue, { value: evaluation.phase })}>
                {phaseLabel(l, evaluation.phase)}
              </dd>
            </>
          )}
          <dt className="text-muted">{l.revision}</dt>
          <dd>
            <Revision revision={evaluation.revision} />
          </dd>
        </dl>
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
      <span className="w-28 shrink-0">{mark}</span>
      <span
        className={`min-w-0 flex-1 basis-60 ${rowText}`}
        translate={text === id ? "no" : undefined}
        data-written=""
      >
        <Inline text={text} />
      </span>
    </>
  );
  const shape = `${overviewRow} -mx-2 flex-wrap rounded-control px-2`;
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
