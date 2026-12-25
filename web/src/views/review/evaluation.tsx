import { Link, useRouter } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Held } from "../../api.gen";
import { Inline } from "../../components/inline";
import { useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { BackRow, useScreen } from "../../navigation/screen";
import { Around } from "../../spec/around";
import { Excerpt } from "../../spec/excerpt";
import { HeadLine, headText } from "../../spec/head-line";
import { Limits } from "../../spec/limits";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Reviewed, Verdict } from "../../spec/marks";
import { Part } from "../../spec/part";
import { Criteria } from "./criteria";
import { EarlierFindings, NewFindings, isAboutFindings } from "./judged-findings";
import type { Chosen } from "./selection";

// EvaluationDetail shows one evaluation: its account at the head, then what it
// judged.
export function EvaluationDetail({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const router = useRouter();
  const { params, evaluations, evaluation } = chosen;
  useScreen("review-back", evaluation.id);
  const around = (screen: boolean) => (
    <Around
      origin={screen ? "review-screen" : "review"}
      ids={evaluations.map(({ id }) => id)}
      id={evaluation.id}
      screen={screen}
      linkTo={(id) => ({
        to: "/specs/$month/$day/review",
        params,
        search: { rv: id },
        ...(screen && { state: true, replace: true }),
      })}
    />
  );
  return (
    <div className="space-y-3">
      <BackRow
        id="review-back"
        label={l.backToEvaluations}
        toList={() => void router.navigate({ to: "/specs/$month/$day/review", params, search: {} })}
        around={around(true)}
      >
        {l.evaluations}
      </BackRow>
      <article
        className="@container overflow-clip rounded-panel border border-line bg-panel"
        aria-labelledby="review-evaluation"
        data-panel="review-evaluation"
        data-evaluation={evaluation.id}
      >
        <HeadLine id={evaluation.id}>
          <Origin chosen={chosen} reviewed={headText} />
          {around(false)}
        </HeadLine>
        <Account chosen={chosen} />
        <div className="border-t border-line pt-4">
          <Judged chosen={chosen} />
        </div>
      </article>
    </div>
  );
}

// OnlyEvaluation is the account of the one evaluation of a review, which stands
// where the list would.
export function OnlyEvaluation({ chosen }: { chosen: Chosen }) {
  return (
    <div data-evaluation={chosen.evaluation.id}>
      <div className="flex items-baseline gap-x-3 px-4 pt-3 pb-2 text-sm desk:min-h-12 desk:pt-3.5 [&>:is(a,[data-pill])]:shrink-0">
        <Origin chosen={chosen} />
      </div>
      <Account chosen={chosen} />
    </div>
  );
}

// Origin is which evaluation it is, when and on what it was made, and its line.
function Origin({ chosen, reviewed = "min-w-0" }: { chosen: Chosen; reviewed?: string }) {
  const { params, evaluation } = chosen;
  return (
    <>
      <DeclarationPill id={evaluation.id} />
      <span className={reviewed}>
        <Reviewed evaluation={evaluation} />
      </span>
      <LineLink params={params} record="review" line={evaluation.line} id="review-read" bare />
    </>
  );
}

// Account is what an evaluation concluded: its title and its verdict, what it
// says of them in short, and what the verdict does not cover. The label of each
// text stands beside it where the text keeps its measure, on the edge that the
// titles of the parts under it share.
function Account({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { params, evaluation, latest } = chosen;
  return (
    <header className="space-y-2 px-4 pb-3 text-sm">
      <h3
        id="review-evaluation"
        className="max-w-measure text-lg/snug font-semibold break-words"
        data-written=""
      >
        <Inline text={evaluation.title} />
      </h3>
      <p className="flex flex-wrap items-baseline gap-x-4 gap-y-1" data-standing="">
        <Verdict verdict={evaluation.verdict} ground={false} />
        {latest !== evaluation && (
          <span className="text-muted" data-not-latest="">
            <Phrase
              label={l.latestIs}
              values={{
                id: (
                  <Link
                    to="/specs/$month/$day/review"
                    params={params}
                    search={{ rv: latest.id }}
                    resetScroll={false}
                    id="review-latest"
                    className="inline-flex min-h-target items-center font-mono text-xs text-accent hover:underline desk:min-h-0"
                    translate="no"
                  >
                    {latest.id}
                  </Link>
                ),
              }}
            />
          </span>
        )}
      </p>
      <Content held={evaluation.held} />
      <dl
        key={evaluation.id}
        className="grid gap-x-3 gap-y-1 pt-1 @lg:grid-cols-[6.5rem_minmax(0,1fr)] @lg:gap-y-3"
      >
        {evaluation.text.html && (
          <Said label={l.summary} name="summary">
            <Excerpt id="review-summary" content={evaluation.text} className="text-sm/normal" />
          </Said>
        )}
        <Said label={l.limits} name="limits">
          <Limits evaluation={evaluation} origin="review" />
        </Said>
      </dl>
    </header>
  );
}

function Said({ label, name, children }: { label: string; name: string; children: ReactNode }) {
  return (
    <>
      <dt className="leading-normal text-muted @max-lg:not-first:mt-2">{label}</dt>
      <dd className="min-w-0 leading-normal" data-account={name}>
        {children}
      </dd>
    </>
  );
}

// Judged is what an evaluation judged, as a thread: what it found, what it
// decided about earlier findings, the result of each criterion, and how it
// checked all of that.
export function Judged({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { evaluation } = chosen;
  return (
    <div key={evaluation.id} className="@container px-4" data-judged={evaluation.id}>
      {isAboutFindings(evaluation) ? (
        <>
          <NewFindings chosen={chosen} />
          <EarlierFindings chosen={chosen} />
        </>
      ) : (
        <Part icon="flag" title={l.findingsTitle} step="findings">
          <p className="text-sm text-muted">{l.noFindingHere}</p>
        </Part>
      )}
      <Criteria chosen={chosen} />
      {evaluation.checks.html && (
        <Part icon="search" title={l.howChecked} step="checks">
          <Excerpt id="review-checks" content={evaluation.checks} />
        </Part>
      )}
    </div>
  );
}

// Content says whether the project still is what the evaluation read. It is a
// fact, and it judges nothing: a verdict stands on what it was given about.
function Content({ held: { known, now, commit } }: { held: Held }) {
  const l = useLabels();
  if (!known) return null;
  return (
    <p className="max-w-measure text-muted" data-held={now ? "now" : commit}>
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
