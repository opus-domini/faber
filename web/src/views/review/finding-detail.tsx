import { Link, useRouter } from "@tanstack/react-router";
import type { Decision } from "../../api.gen";
import { Inline } from "../../components/inline";
import { Heading } from "../../components/panel";
import { findingStory, type Numbered } from "../../domain/verdicts";
import { count, fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { BackRow, useScreen } from "../../navigation/screen";
import { EntryLinks } from "../../spec/entry-links";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Severity, Status } from "../../spec/marks";
import { Proof } from "../../spec/proof";
import { RecordContent } from "../../spec/record-content";
import type { Chosen } from "./selection";

// FindingDetail follows a finding through the whole review: its passage as
// the review wrote it, the entries of the execution that name it, and every
// decision an evaluation wrote of it. At 760 px and under it is a screen of
// its own, with the way back to the evaluation.
export function FindingDetail({ chosen, id }: { chosen: Chosen; id: string }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, evaluation, index, open, resolved } = chosen;
  const { finding, raised, entries, decisions } = findingStory(spec, id);
  const rows = [...open, ...resolved];
  const place = rows.findIndex((row) => row.id === id) + 1;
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
            <DeclarationPill id={id} />
            {finding && <Severity token={finding.severity} />}
            {finding && (
              <span className="ml-auto">
                <LineLink
                  id={`review-finding-source-${finding.line}`}
                  params={params}
                  record="review"
                  line={finding.line}
                />
              </span>
            )}
          </div>
          <h3
            id="review-finding"
            className="text-base leading-snug font-semibold break-words"
            data-written=""
          >
            {finding ? <Inline text={finding.title} /> : id}
          </h3>
          {raised && (
            <p className="text-sm text-muted" data-raised={raised.number}>
              <Phrase
                label={l.raisedIn}
                values={{ id: <EvaluationLink chosen={chosen} at={raised} finding={id} /> }}
              />
            </p>
          )}
        </header>
        <div className="space-y-5 px-4 py-4">
          {finding ? (
            <section aria-labelledby="review-passage" className="space-y-1.5">
              <Heading id="review-passage" title={l.finding} />
              <RecordContent
                content={finding.passage}
                className="max-w-measure text-sm/record"
                data-written=""
                data-passage=""
              />
            </section>
          ) : (
            <p className="text-sm text-muted">
              <Phrase label={l.undescribed} values={{ id: <code>{id}</code> }} />
            </p>
          )}
          <section aria-labelledby="review-answered" className="space-y-1.5" data-answered="">
            <Heading
              id="review-answered"
              title={l.answeredIn}
              aside={entries.length > 0 ? count(l, "entries", entries.length) : undefined}
            />
            {entries.length > 0 ? (
              <EntryLinks origin={id} entries={entries} />
            ) : (
              <p className="text-sm text-muted">{l.noEntryNamesFinding}</p>
            )}
          </section>
          {decisions.length === 0 ? (
            <p className="text-sm text-muted" data-no-decision="">
              {l.noLaterDecision}
            </p>
          ) : (
            decisions.map((at) => (
              <DecisionPart
                key={at.decision.line}
                at={at}
                decision={at.decision}
                chosen={chosen}
                finding={id}
              />
            ))
          )}
        </div>
      </article>
    </div>
  );
}

// EvaluationLink opens an evaluation and keeps the finding beside it.
function EvaluationLink({
  chosen,
  at,
  finding,
}: {
  chosen: Chosen;
  at: Numbered;
  finding: string;
}) {
  return (
    <Link
      to="/specs/$month/$day/review"
      params={chosen.params}
      search={{ rv: at.evaluation.id, finding }}
      resetScroll={false}
      id={`review-finding-in-${at.number}`}
      className="inline-flex min-h-target items-center font-mono text-accent underline-offset-4 hover:underline desk:min-h-0"
      translate="no"
    >
      {at.evaluation.id}
    </Link>
  );
}

// DecisionPart is a decision written of a finding: its status, its line and
// its reason.
function DecisionPart({
  at,
  decision,
  chosen,
  finding,
}: {
  at: Numbered;
  decision: Decision;
  chosen: Chosen;
  finding: string;
}) {
  const l = useLabels();
  const id = `review-decision-${decision.line}`;
  return (
    <section aria-labelledby={id} className="space-y-1.5" data-decision={at.evaluation.id}>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
        <h4 id={id} className="text-sm font-semibold">
          <Phrase
            label={l.decisionIn}
            values={{
              id:
                at.evaluation === chosen.evaluation ? (
                  <code translate="no">{at.evaluation.id}</code>
                ) : (
                  <EvaluationLink chosen={chosen} at={at} finding={finding} />
                ),
            }}
          />
        </h4>
        <span className="text-sm">
          <Status token={decision.status} ground={false} />
        </span>
        <span className="ml-auto">
          <LineLink
            id={`review-decision-source-${decision.line}`}
            params={chosen.params}
            record="review"
            line={decision.line}
          />
        </span>
      </div>
      {decision.text && (
        <p className="max-w-measure text-sm/record break-words" data-written="">
          <Proof
            origin={`decision-${decision.line}`}
            text={decision.text}
            sources={decision.sources}
            params={chosen.params}
          />
        </p>
      )}
    </section>
  );
}
