import { Link, useSearch } from "@tanstack/react-router";
import { pinned } from "../../components/layout";
import { Notice } from "../../components/notice";
import { locks } from "../../domain/facts";
import { fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Locked } from "../../spec/locks";
import { EvaluationView } from "./evaluation";
import { Evaluations, Selector } from "./evaluations";
import { selectReview } from "./selection";

// Review lists the evaluations in record order and shows one at a time: its
// findings in two groups, those open at it and those it decided, and its
// results with the passes behind their count. On a phone and in a narrow
// window a selector stands for the list, and on a phone a finding is a screen
// of its own.
export function Review() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/review" });
  useTitle(l.review, spec.title);
  if (locks(spec).review) {
    return <Locked title={l.review} />;
  }
  const { selected, missingEvaluation, missingFinding, elsewhere, raised } = selectReview(
    spec,
    search,
  );
  const chosen = { ...selected, params };
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.review}
      </h2>
      {missingEvaluation !== undefined && (
        <Notice data="missing">
          <Phrase label={l.noEvaluationAt} values={{ line: missingEvaluation }} />
        </Notice>
      )}
      {missingFinding && (
        <Notice data="missing">
          <Phrase label={l.noFinding} values={{ id: <code>{missingFinding}</code> }} />
        </Notice>
      )}
      {elsewhere && (
        <Notice data="elsewhere">
          <span className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
            <span>
              <Phrase
                label={l.notAtEvaluation}
                values={{ id: <code>{elsewhere}</code>, n: selected.index + 1 }}
              />
            </span>
            {raised && (
              <Link
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: raised.line, finding: elsewhere }}
                id="review-raised"
                className="inline-flex min-h-target items-center font-medium text-accent underline-offset-4 hover:underline desk:min-h-0"
              >
                {fill(l.openAtRaised, { n: raised.number })}
              </Link>
            )}
          </span>
        </Notice>
      )}
      <div className="grid grid-cols-1 items-start gap-4 trio:grid-cols-[15rem_minmax(0,1fr)]">
        <div className={`hidden min-w-0 trio:block ${pinned}`}>
          <Evaluations chosen={chosen} />
        </div>
        <div className="min-w-0 space-y-3">
          <Selector chosen={chosen} />
          <EvaluationView chosen={chosen} />
        </div>
      </div>
    </main>
  );
}
