import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { verdictLook } from "../../components/states";
import { locks, standing, type Standing as Standings } from "../../domain/facts";
import { openIn } from "../../domain/verdicts";
import { count, fill, useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { ExitLabel, exitLink } from "../../spec/exit";
import { ResultWord, Reviewed, Severity, Verdict } from "../../spec/marks";
import { More, useFold } from "../../spec/named-rows";
import { overviewRow } from "./rows";

// Standing says where the review of the spec stands: the verdict of the latest
// evaluation and what it left open. A review that the inspection could not read
// says nothing here, because the notice above it says why.
export function Standing() {
  const l = useLabels();
  const { data: spec } = useSpec();
  const latest = standing(spec);
  if (latest) return <Latest latest={latest} />;
  if (!["absent", "partial"].includes(spec.records.review.state)) return null;
  return (
    <p className="flex items-center gap-2 py-2 text-muted" data-standing="none" data-tone="grey">
      <Icon name="circle" />
      <span className="caps-middle">{l.noEvaluationYet}</span>
    </p>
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

// Latest writes the verdict as the headline of the spec, with the title of the
// evaluation and what it left open under it. It stands on the page without a
// frame, so it reads before the cards of the records.
function Latest({ latest }: { latest: Standings }) {
  const l = useLabels();
  const { evaluation, failing } = latest;
  const { open } = evaluation;
  const { judgements } = useSpec().data.records.review;
  return (
    <section
      className="py-2"
      data-standing="latest"
      data-tone={verdictLook(evaluation.verdict).tone}
    >
      <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
        <p className="text-2xl leading-tight [&_svg]:size-6">
          <Verdict verdict={evaluation.verdict} ground={false} />
        </p>
        <p className="text-sm">
          <Reviewed evaluation={evaluation} />
        </p>
        <span className="ml-auto">
          <ReviewLink id="overview-standing-latest" evaluation={evaluation.id} />
        </span>
      </div>
      <p className="mt-1.5 text-lg leading-snug font-semibold" data-written="">
        <Inline text={evaluation.title} />
      </p>
      <p className="mt-1">
        {open.length === 0 ? l.noFindingLeft : count(l, "findingsLeft", open.length)}{" "}
        {failing.length > 0 &&
          fill(count(l, "notPassing", failing.length), { total: judgements.length })}
      </p>
      {open.length + failing.length > 0 && <LeftOpen latest={latest} />}
    </section>
  );
}

// Up to this many findings and criteria show, and the others on request.
const first = 8;

// LeftOpen lists what the evaluation left to do: its open findings, the worst
// first, then the criteria that do not pass, each leading to the view that holds
// it.
function LeftOpen({ latest }: { latest: Standings }) {
  const { data: spec, params } = useSpec();
  const { evaluation, failing } = latest;
  const findings = useFold(openIn(spec, evaluation), first, "overview-findings");
  const criteria = useFold(failing, first, "overview-criteria");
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
    <div className="mt-3 border-t border-line pt-2" data-open-findings="">
      <ul>
        {findings.shown.map((finding) => (
          <li key={finding.id}>
            <Link
              to="/specs/$month/$day/review"
              params={params}
              search={{ finding: finding.id }}
              id={`overview-finding-${finding.id}`}
              className={shape}
              data-finding={finding.id}
            >
              {row(finding.id, <Severity finding={finding} />, finding.title)}
            </Link>
          </li>
        ))}
      </ul>
      <More fold={findings} />
      <ul>
        {criteria.shown.map((result) => {
          const cells = row(
            result.id,
            <ResultWord word={result.word} />,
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
      <More fold={criteria} />
    </div>
  );
}
