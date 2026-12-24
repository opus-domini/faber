import { Link, useRouter } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Finding } from "../../api.gen";
import { Inline } from "../../components/inline";
import { Heading } from "../../components/panel";
import { decisionsOn, repairsOf, type Decided } from "../../domain/verdicts";
import { fill, useLabels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { BackRow, useScreen } from "../../navigation/screen";
import { LineLink } from "../../spec/line-link";
import { FindingPill, Severity } from "../../spec/marks";
import { Proof } from "../../spec/proof";
import { RecordContent } from "../../spec/record-content";
import type { Chosen } from "./selection";

// FindingDetail follows a finding through the whole review: who raised it, the
// entries that record its repair and what the later evaluations decided, the
// last decision first, then the finding as the reviewer wrote it. At 760 px and
// under it is a screen of its own, with the way back to the evaluation.
export function FindingDetail({ chosen, finding }: { chosen: Chosen; finding: Finding }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, evaluation, index, rows } = chosen;
  const { id } = finding;
  const place = rows.indexOf(finding) + 1;
  const decisions = decisionsOn(spec, id);
  const repairs = repairsOf(spec, id);
  const last = decisions[0];
  useScreen("review-back", id);
  const toList = () =>
    void router.navigate({
      to: "/specs/$month/$day/review",
      params,
      search: { rv: evaluation.id },
    });
  return (
    <div className="space-y-3" data-finding-detail={id}>
      <BackRow
        id="review-back"
        label={fill(l.backToEvaluation, { n: index + 1 })}
        toList={toList}
        place={
          place > 0
            ? { index: place, text: fill(l.findingPlace, { n: place, total: rows.length }) }
            : undefined
        }
      >
        {fill(l.evaluation, { n: index + 1 })}
      </BackRow>
      <article
        className="overflow-clip rounded-panel border border-line bg-panel"
        aria-labelledby="review-finding"
        data-panel="review-finding"
      >
        <header className="space-y-1.5 border-b border-line px-4 py-3">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
            <FindingPill finding={finding} />
            <Severity finding={finding} />
            <span className="ml-auto">
              <LineLink
                id={`review-finding-source-${finding.line}`}
                params={params}
                record="review"
                line={finding.line}
              />
            </span>
          </div>
          <h3
            id="review-finding"
            className="text-lg leading-snug font-semibold break-words"
            data-written=""
          >
            <Inline text={finding.title} />
          </h3>
          <dl className="flex flex-wrap gap-x-5 gap-y-1 text-sm" data-story="">
            <Step name={l.raised}>
              <EvaluationLink chosen={chosen} id={finding.raised} finding={id} at="raised" />
            </Step>
            {repairs.length > 0 && (
              <Step name={l.repair}>
                {repairs.map((entry) => (
                  <Link
                    key={entry.id}
                    to="/specs/$month/$day/evidence"
                    params={params}
                    search={{ entry: entry.id }}
                    id={`review-repair-${entry.id}`}
                    className={storyLink}
                    translate="no"
                  >
                    {entry.id}
                  </Link>
                ))}
              </Step>
            )}
            {last && (
              <Step name={statusLabel(l, last.decision.word)}>
                <EvaluationLink chosen={chosen} id={last.evaluation.id} finding={id} at="decided" />
              </Step>
            )}
          </dl>
        </header>
        <div className="@container space-y-5 px-4 py-4">
          {decisions.map((decided) => (
            <DecisionPart
              key={decided.decision.line}
              decided={decided}
              chosen={chosen}
              named={decisions.length > 1}
            />
          ))}
          <section aria-labelledby="review-passage" className="space-y-2" data-passage="">
            <Heading id="review-passage" title={l.finding} />
            {finding.where && <Field name={l.where}>{finding.where}</Field>}
            <RecordContent
              content={finding.text}
              className="max-w-measure text-sm/record"
              data-written=""
            />
            {finding.fix && <Field name={l.fix}>{finding.fix}</Field>}
          </section>
        </div>
      </article>
    </div>
  );
}

const storyLink =
  "inline-flex min-h-target items-center font-mono text-xs text-accent hover:underline desk:min-h-0";

function Step({ name, children }: { name: string; children: ReactNode }) {
  return (
    <div className="flex flex-wrap items-baseline gap-x-1.5">
      <dt className="text-muted">{name}</dt>
      <dd className="flex flex-wrap items-baseline gap-x-1.5">{children}</dd>
    </div>
  );
}

function Field({ name, children }: { name: string; children: string }) {
  return (
    <p className="grid gap-x-3 text-sm/record @sm:grid-cols-[4.5rem_minmax(0,1fr)]">
      <b className="font-semibold">{name}</b>
      <span className="max-w-measure min-w-0 break-words" data-written="">
        <Inline text={children} />
      </span>
    </p>
  );
}

// EvaluationLink opens an evaluation and keeps the finding beside it.
function EvaluationLink({
  chosen,
  id,
  finding,
  at,
}: {
  chosen: Chosen;
  id: string;
  finding: string;
  at: string | number;
}) {
  return (
    <Link
      to="/specs/$month/$day/review"
      params={chosen.params}
      search={{ rv: id, finding }}
      resetScroll={false}
      id={`review-finding-${at}`}
      className={storyLink}
      translate="no"
    >
      {id}
    </Link>
  );
}

// DecisionPart is what a later evaluation decided about the finding, and why.
function DecisionPart({
  decided: { evaluation, decision },
  chosen,
  named,
}: {
  decided: Decided;
  chosen: Chosen;
  named: boolean;
}) {
  const l = useLabels();
  const id = `review-decision-${decision.line}`;
  return (
    <section aria-labelledby={id} className="space-y-1.5" data-decision={evaluation.id}>
      <div className="flex items-baseline gap-2">
        <h4 id={id} className="text-sm font-semibold">
          {statusLabel(l, decision.word)}
        </h4>
        {named && (
          <code className="text-xs text-muted" translate="no">
            {evaluation.id}
          </code>
        )}
        <span className="ml-auto">
          <LineLink
            id={`review-decision-source-${decision.line}`}
            params={chosen.params}
            record="review"
            line={decision.line}
            bare
          />
        </span>
      </div>
      <p className="max-w-measure text-sm/record break-words" data-written="">
        <Proof
          origin={`decision-${decision.line}`}
          text={decision.text}
          sources={decision.sources}
          params={chosen.params}
        />
      </p>
    </section>
  );
}
