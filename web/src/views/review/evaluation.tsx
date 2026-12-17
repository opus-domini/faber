import { Link } from "@tanstack/react-router";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Panel } from "../../components/panel";
import { fill, useLabels } from "../../i18n/labels";
import { LineLink } from "../../spec/line-link";
import { Phase, Verdict } from "../../spec/marks";
import { Criteria } from "./criteria";
import { useArrows } from "./evaluations";
import { Findings } from "./findings";
import type { Chosen } from "./selection";

// EvaluationView shows one evaluation: its verdict and revision, its findings
// in two groups and its results.
export function EvaluationView({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { evaluations, params, finding, evaluation, index } = chosen;
  const total = evaluations.length;
  const latest = evaluations[chosen.latest];
  const arrows = useArrows(chosen, "head");
  // On a phone the chosen finding takes the place of the rest, and the frame
  // of the evaluation gives way to the screen of the finding.
  const screen = Boolean(finding);
  const away = screen ? "hidden desk:block" : "";
  return (
    <Panel
      title={fill(l.evaluationPlace, { n: index + 1, total })}
      id="review-evaluation"
      head={screen ? "hidden desk:flex" : "flex"}
      {...(screen
        ? {
            frame:
              "desk:overflow-clip desk:rounded-panel desk:border desk:border-line desk:bg-panel",
          }
        : {})}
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
      <div
        className={screen ? "desk:space-y-5 desk:px-4 desk:py-3" : "space-y-5 px-4 py-3"}
        data-evaluation={evaluation.line}
      >
        <div className={`space-y-2 ${away}`}>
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
        <Findings chosen={chosen} />
        <Criteria key={evaluation.id} chosen={chosen} />
      </div>
    </Panel>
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
