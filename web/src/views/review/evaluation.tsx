import { Link } from "@tanstack/react-router";
import type { Fragment, Held } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Heading, Panel } from "../../components/panel";
import { fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { Limits } from "../../spec/limits";
import { LineLink } from "../../spec/line-link";
import { Reviewed, Verdict } from "../../spec/marks";
import { RecordContent } from "../../spec/record-content";
import { Criteria } from "./criteria";
import { useArrows } from "./evaluations";
import { Findings } from "./findings";
import type { Chosen } from "./selection";

// EvaluationView shows one evaluation in the order a reader judges it: its
// verdict, what the verdict does not cover, its findings, the result of each
// criterion and how all of it was checked.
export function EvaluationView({ chosen, opened }: { chosen: Chosen; opened: string | undefined }) {
  const l = useLabels();
  const { evaluations, params, evaluation, index } = chosen;
  const total = evaluations.length;
  const latest = evaluations[total - 1]!;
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
          <div className="verdict-line">
            <Verdict verdict={evaluation.verdict} ground={false} />
            <Reviewed evaluation={evaluation} />
          </div>
          <p
            className="max-w-measure text-lg leading-snug font-semibold break-words"
            data-evaluation-title=""
            data-written=""
          >
            <Inline text={evaluation.title} />
          </p>
          <Content held={evaluation.held} />
          {latest !== evaluation && (
            <p
              className="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-control bg-sunk px-3 py-2 text-sm"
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
                {fill(l.goToEvaluation, { n: total })}
              </Link>
            </p>
          )}
        </div>
        <section aria-labelledby="review-limits" className="space-y-1.5" data-not-covered="">
          <Heading id="review-limits" title={l.notCovered} />
          <Limits evaluation={evaluation} origin="review" />
        </section>
        <Findings chosen={chosen} opened={opened} />
        <Criteria key={evaluation.id} chosen={chosen} />
        <div className="space-y-2" key={`written-${evaluation.id}`}>
          <Written id="review-summary" title={l.evaluationSummary} text={evaluation.text} />
          <Written id="review-checks" title={l.howChecked} text={evaluation.checks} />
        </div>
      </div>
    </Panel>
  );
}

// Written is a longer part of the evaluation, as the review wrote it, on
// request.
function Written({ id, title, text }: { id: string; title: string; text: Fragment }) {
  if (!text.html) return null;
  return (
    <details className="group/written rounded-control border border-line" data-written-part={id}>
      <summary
        id={id}
        className="flex min-h-target cursor-pointer list-none items-center justify-between gap-3 rounded-control px-3 text-sm font-semibold text-accent hover:bg-hover"
      >
        {title}
        <span className="flex group-open/written:rotate-90">
          <Icon name="chevron-right" />
        </span>
      </summary>
      <div className="border-t border-line px-3 py-3">
        <RecordContent content={text} className="max-w-measure text-sm/record" data-written="" />
      </div>
    </details>
  );
}

// Content says whether the project still is what the evaluation read. It is a
// fact, and it judges nothing: a verdict stands on what it was given about.
function Content({ held: { known, now, commit } }: { held: Held }) {
  const l = useLabels();
  if (!known) return null;
  return (
    <p className="text-sm text-muted" data-held={now ? "now" : commit}>
      {now ? (
        l.heldNow
      ) : commit ? (
        <Phrase
          label={l.heldSince}
          values={{ commit: <code translate="no">{commit.slice(0, 7)}</code> }}
        />
      ) : (
        l.heldNowhere
      )}
    </p>
  );
}
