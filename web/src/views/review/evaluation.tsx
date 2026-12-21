import { Link } from "@tanstack/react-router";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Heading, Panel } from "../../components/panel";
import { fill, useLabels } from "../../i18n/labels";
import { LineLink } from "../../spec/line-link";
import { Phase, Verdict } from "../../spec/marks";
import { Criteria } from "./criteria";
import { useArrows } from "./evaluations";
import { Findings } from "./findings";
import { Since } from "./since";
import { RecordContent } from "../../spec/record-content";
import type { Chosen } from "./selection";

// EvaluationView shows one evaluation in the order a reader judges it: its
// verdict and revision, its summary, what changed since the one before, its
// results, its findings in two groups and the next steps it recommends.
export function EvaluationView({ chosen, opened }: { chosen: Chosen; opened: string | undefined }) {
  const l = useLabels();
  const { evaluations, params, evaluation, index } = chosen;
  const total = evaluations.length;
  const latest = evaluations[chosen.latest];
  const arrows = useArrows(chosen, "head");
  return (
    <Panel
      title={fill(l.evaluationPlace, { n: index + 1, total })}
      id="review-evaluation"
      aside={
        <span className="flex items-center gap-3">
          {arrows && (
            <span className="hidden gap-1.5 desk:flex trio:hidden" data-head-arrows="">
              {arrows.previous}
              {arrows.next}
            </span>
          )}
          <code className="hidden text-xs text-muted desk:inline" translate="no">
            {evaluation.id}
          </code>
          <LineLink params={params} record="review" line={evaluation.line} id="review-read" />
        </span>
      }
    >
      <div className="@container space-y-6 px-4 py-4" data-evaluation={evaluation.line}>
        <div className="space-y-2">
          <dl className="grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-4 gap-y-1.5 text-sm">
            <dt className="text-muted">{l.date}</dt>
            <dd>{evaluation.date === "Unrecorded" ? l.unrecorded : evaluation.date}</dd>
            <dt className="text-muted">{l.verdict}</dt>
            <dd className="flex">
              <Verdict verdict={evaluation.verdict} />
            </dd>
            {evaluation.phase && (
              <>
                <dt className="text-muted">{l.phase}</dt>
                <dd className="flex">
                  <Phase phase={evaluation.phase} />
                </dd>
              </>
            )}
            <dt className="text-muted">{l.revision}</dt>
            <dd className="break-words" data-written="">
              <WholeRevision revision={evaluation.revision} />
            </dd>
          </dl>
          {latest && latest !== evaluation && (
            <p
              className="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-control border border-line bg-sunk px-3 py-2 text-sm"
              data-not-latest=""
            >
              <Icon name="clock" />
              <span className="flex-1">{l.notTheLatest}</span>
              <Link
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: latest.id }}
                resetScroll={false}
                id="review-latest"
                className="inline-flex min-h-target items-center font-semibold text-accent hover:underline desk:min-h-0"
              >
                {fill(l.goToEvaluation, { n: chosen.latest + 1 })}
              </Link>
            </p>
          )}
        </div>
        <Written chosen={chosen} part="summary" />
        <Since key={`since-${evaluation.id}`} chosen={chosen} />
        <Criteria key={evaluation.id} chosen={chosen} />
        <Findings chosen={chosen} opened={opened} />
        <Written chosen={chosen} part="next" />
      </div>
    </Panel>
  );
}

const parts = {
  summary: { title: "executiveSummary", id: "review-summary" },
  next: { title: "nextSteps", id: "review-next-steps" },
} as const;

// Written is a section of the evaluation as the review wrote it. An evaluation
// without the section has no heading for it either.
function Written({ chosen, part }: { chosen: Chosen; part: keyof typeof parts }) {
  const l = useLabels();
  const { title, id } = parts[part];
  const content = chosen.evaluation[part];
  if (content.line === 0) return null;
  return (
    <section aria-labelledby={id} className="space-y-1.5" data-written-part={part}>
      <Heading
        id={id}
        title={l[title]}
        aside={
          <LineLink params={chosen.params} record="review" line={content.line} id={`${id}-line`} />
        }
      />
      <blockquote className="border-l-2 border-line pl-3">
        <RecordContent content={content} className="max-w-measure" data-written="" />
      </blockquote>
    </section>
  );
}

// WholeRevision writes the revision of an evaluation whole: its commit as
// code, as every other place writes it, and the words after it as the review
// writes them.
function WholeRevision({ revision }: { revision: string }) {
  const commit = /^`?([0-9a-f]{7,40})`?(?=\s|$)/i.exec(revision.trim());
  if (!commit) {
    return <Inline text={revision} />;
  }
  const rest = revision.trim().slice(commit[0].length);
  return (
    <>
      <code className="text-xs" translate="no">
        {commit[1]}
      </code>
      {rest && <Inline text={rest} />}
    </>
  );
}
