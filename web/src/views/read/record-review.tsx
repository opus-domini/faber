import { Fragment, type ReactNode } from "react";
import { createPortal } from "react-dom";
import type { Document, Evaluation, Finding } from "../../api.gen";
import { firstOf, repairsOf, runsOf } from "../../domain/verdicts";
import { count, fill, useLabels, type Labels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { useSpec } from "../../spec/context";
import { FindingPill, OpenCount, Reviewed, Severity, Verdict } from "../../spec/marks";
import { ReadReviewLink } from "./read-exits";
import { DeclarationSource, RelatedLink, reference, type LinkTone } from "./related-link";
import { RelationGroups, type Relation } from "./relations";
import type { ReviewTargets } from "./mount-review";
import type { DeclarationTargets } from "./use-declaration-targets";

// RecordReview draws a review on the grid of the other records: what it says
// now, then each evaluation and each finding beside its ID.
export function RecordReview({
  document: { evaluations, findings },
  targets: { review },
}: {
  document: Document;
  targets: DeclarationTargets;
}) {
  const { data: spec } = useSpec();
  const latest = evaluations.at(-1);
  if (!latest) return null;
  const words = [...review.evaluations.values(), ...review.findings.values(), ...review.criteria];
  return (
    <>
      {review.verdict &&
        createPortal(
          <VerdictLine evaluation={latest}>
            <EvaluationLink id={latest.id} origin="verdict" />
          </VerdictLine>,
          review.verdict,
        )}
      <Limits targets={review} />
      {review.tally && createPortal(<Tally findings={findings} />, review.tally)}
      {findings.map((finding) => {
        const row = review.board.get(finding.id);
        const place = review.findings.get(finding.id);
        const stands = standsOn(finding, evaluations.length > 1);
        return (
          <Fragment key={finding.id}>
            {row && (
              <>
                {createPortal(
                  <IDLink
                    id={finding.id}
                    origin="board"
                    tone={finding.word === "Resolved" ? "grey" : "amber"}
                  />,
                  row.label,
                )}
                {createPortal(<Severity finding={finding} />, row.severity)}
                {createPortal(
                  <RelationGroups origin={`board-${finding.id}`} links={stands} />,
                  row.links,
                )}
              </>
            )}
            {place && (
              <>
                {createPortal(
                  <DeclarationSource item={finding}>
                    <FindingPill finding={finding} />
                  </DeclarationSource>,
                  place.label,
                )}
                {createPortal(<Severity finding={finding} />, place.severity)}
                {createPortal(
                  <>
                    <RelationGroups
                      origin={finding.id}
                      links={[
                        ...stands,
                        ...repairsOf(spec, finding.id).map(({ id }): Relation => ({
                          id,
                          label: "repair",
                        })),
                      ]}
                    />
                    <ReadReviewLink id={finding.id} />
                  </>,
                  place.links,
                )}
              </>
            )}
          </Fragment>
        );
      })}
      {review.criteria.map(({ about, ...row }, i) =>
        createPortal(<About origin={`standing-${i}`} {...row} />, about, i),
      )}
      {evaluations.map((evaluation) => {
        const { id, results, decisions } = evaluation;
        const place = review.evaluations.get(id);
        const row = review.history.get(id);
        return (
          <Fragment key={id}>
            {row && <HistoryRow evaluation={evaluation} row={row} />}
            {place && (
              <>
                {createPortal(<DeclarationSource item={evaluation} />, place.label)}
                {createPortal(<ReadReviewLink id={id} />, place.links)}
                {createPortal(<VerdictLine evaluation={evaluation} />, place.verdict)}
              </>
            )}
            {results.map(({ line, ids, findings, from }) => {
              const target = review.judged.get(line);
              const about = { criteria: runsOf(ids), findings, evaluation: from };
              return (
                target && createPortal(<About origin={`${line}`} {...about} />, target.about, line)
              );
            })}
            {decisions.map(({ line, ids }) => {
              const target = review.judged.get(line);
              return (
                target &&
                createPortal(<About origin={`${line}`} findings={ids} />, target.about, line)
              );
            })}
          </Fragment>
        );
      })}
      {[
        ...words.flatMap((part) => ("words" in part ? part.words : part)),
        ...review.judged.values(),
      ].map(({ slot, word }, i) => createPortal(<Word word={word} />, slot, i))}
    </>
  );
}

// standsOn names the evaluation that decided where a finding stands. With a
// single evaluation there is nothing to tell apart.
function standsOn({ word, raised, evaluation }: Finding, several: boolean): Relation[] {
  if (word === "Resolved") return [{ id: evaluation, label: "decisionResolved" }];
  if (word === "Partial") return [{ id: evaluation, label: "decisionPartial" }];
  return several ? [{ id: raised, label: "raised" }] : [];
}

function VerdictLine({ evaluation, children }: { evaluation: Evaluation; children?: ReactNode }) {
  return (
    <div className="verdict-line">
      <Verdict verdict={evaluation.verdict} ground={false} />
      <Reviewed evaluation={evaluation} />
      {children}
    </div>
  );
}

function Tally({ findings }: { findings: Finding[] }) {
  const l = useLabels();
  const resolved = findings.filter(({ word }) => word === "Resolved").length;
  const open = findings.length - resolved;
  return [
    open > 0 && fill(l.openCount, { n: open }),
    resolved > 0 && count(l, "resolved", resolved),
  ]
    .filter(Boolean)
    .join(" · ");
}

// Limits say what the verdict does not cover, each with the evaluation that
// says so, and the criteria that wait for something else.
function Limits({ targets: { limits } }: { targets: ReviewTargets }) {
  const l = useLabels();
  if (!limits) return null;
  return (
    <>
      {createPortal(l.notCovered, limits.title)}
      {limits.none && createPortal(<span className="text-muted">{l.noLimits}</span>, limits.none)}
      {limits.rows.map(({ word, criteria, evaluation, links }, i) => (
        <Fragment key={i}>
          {criteria.length > 0 && createPortal(<b>{l.wordDeferred}</b>, word)}
          {createPortal(
            <About origin={`limit-${i}`} criteria={criteria} evaluation={evaluation} />,
            links,
          )}
        </Fragment>
      ))}
    </>
  );
}

function HistoryRow({
  evaluation,
  row: { label, cells },
}: {
  evaluation: Evaluation;
  row: { label: HTMLElement; cells: HTMLElement[] };
}) {
  const [reviewed, verdict, open] = cells;
  return (
    <>
      {createPortal(<IDLink id={evaluation.id} origin="history" />, label)}
      {reviewed && createPortal(<Reviewed evaluation={evaluation} brief />, reviewed)}
      {verdict && createPortal(<Verdict verdict={evaluation.verdict} ground={false} />, verdict)}
      {open && createPortal(<OpenCount evaluation={evaluation} />, open)}
    </>
  );
}

// About links what a line is about: criteria, findings and the evaluation that
// a result rests on.
function About({
  origin,
  criteria = [],
  findings = [],
  evaluation,
}: {
  origin: string;
  criteria?: string[];
  findings?: string[];
  evaluation?: string;
}) {
  const { data: spec } = useSpec();
  const open = new Set(
    spec.records.review.findings.filter(({ word }) => word !== "Resolved").map(({ id }) => id),
  );
  return (
    <span className="relation-ids">
      {criteria.map((run) => (
        <IDLink key={run} id={firstOf(run)} name={run} origin={origin} />
      ))}
      {findings.map((id) => (
        <IDLink key={id} id={id} origin={origin} tone={open.has(id) ? "amber" : "grey"} />
      ))}
      {evaluation && <EvaluationLink id={evaluation} origin={origin} />}
    </span>
  );
}

const families: Record<string, keyof Labels> = {
  AC: "familyAC",
  REV: "finding",
  EVAL: "familyEVAL",
};

// IDLink leads to the declaration an ID names. A run of criteria leads to the
// first one.
function IDLink({
  id,
  name = id,
  origin,
  tone = "grey",
}: {
  id: string;
  name?: string;
  origin: string;
  tone?: LinkTone;
}) {
  const {
    data: { records },
  } = useSpec();
  const l = useLabels();
  const target = reference(records, id);
  return (
    target && (
      <RelatedLink
        id={`read-${origin}-to-${id}`}
        target={target}
        name={name}
        relation={l[families[id.split("-")[0]!]!]}
        tone={tone}
        place={false}
      />
    )
  );
}

// EvaluationLink is the evaluation a line rests on, as a word of the line.
function EvaluationLink(props: { id: string; origin: string }) {
  return (
    <span className="plain-id">
      <IDLink {...props} tone="accent" />
    </span>
  );
}

function Word({ word }: { word: string }) {
  return statusLabel(useLabels(), word);
}
