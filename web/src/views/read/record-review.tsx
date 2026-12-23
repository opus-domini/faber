import { Fragment } from "react";
import { createPortal } from "react-dom";
import type { Document, Evaluation, Finding } from "../../api.gen";
import { Pill } from "../../components/pill";
import { useLabels, fill } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { useSpec } from "../../spec/context";
import { DeclarationPill, Status } from "../../spec/marks";
import { ReadReviewLink } from "./read-exits";
import { RecordFacts } from "./record-facts";
import { DeclarationSource, RelatedLink, reference } from "./related-link";
import { RelationGroup } from "./relations";
import type { DeclarationTargets } from "./use-declaration-targets";

// RecordReview draws the parts of a review on the grid of the other records:
// the ID, the text as written and the links it declares.
export function RecordReview({
  document,
  targets: { review },
}: {
  document: Document;
  targets: DeclarationTargets;
}) {
  return (
    <>
      {document.evaluations.map((evaluation) => {
        const place = review.evaluations.get(evaluation.id);
        return (
          <Fragment key={evaluation.id}>
            {place && createPortal(<DeclarationSource item={evaluation} />, place.label)}
            {place && (
              <RecordFacts targets={place.facts}>
                <ReadReviewLink id={evaluation.id} />
              </RecordFacts>
            )}
            {[...evaluation.results, ...evaluation.decisions].map(({ id, line }) => {
              const row = review.judged.get(line);
              return row && createPortal(<Judged id={id} line={line} />, row.label, line);
            })}
          </Fragment>
        );
      })}
      {document.findings.map((finding) => {
        const place = review.findings.get(finding.id);
        return (
          place && (
            <Fragment key={finding.id}>
              {createPortal(<DeclarationSource item={finding} />, place.label)}
              {createPortal(
                <>
                  <FindingDecisions finding={finding} evaluations={document.evaluations} />
                  <ReadReviewLink id={finding.id} />
                </>,
                place.links,
              )}
            </Fragment>
          )
        );
      })}
      {review.tokens.map(({ slot, token }, i) => createPortal(<Token token={token} />, slot, i))}
    </>
  );
}

// Only a result of a criterion has a color. Any other word is as neutral as
// the text around it: its state belongs to another tab.
function Token({ token }: { token: string }) {
  const l = useLabels();
  if (token === "PASS" || token === "FAIL") return <Status token={token} />;
  const word = token.replace(/^\[(.*)\]$/, "$1");
  return (
    <Pill size="sm" title={fill(l.recordedValue, { value: word })} data-token={word}>
      {statusLabel(l, word)}
    </Pill>
  );
}

// A result starts with its criterion and a decision with its finding.
function Judged({ id, line }: { id: string; line: number }) {
  const {
    data: { records },
  } = useSpec();
  const l = useLabels();
  const target = reference(records, id);
  if (!target) return <DeclarationPill id={id} size="sm" />;
  return (
    <RelatedLink
      id={`read-${line}-to-${id}`}
      target={target}
      relation={target.record === "review" ? l.finding : l.familyAC}
      place={false}
    />
  );
}

// FindingDecisions leads to what each later evaluation wrote of the finding.
function FindingDecisions({
  finding,
  evaluations,
}: {
  finding: Finding;
  evaluations: Evaluation[];
}) {
  const l = useLabels();
  return evaluations.flatMap(({ id, decisions }) =>
    decisions
      .filter((decision) => decision.id === finding.id)
      .map(({ status, line, text }) => (
        <RelationGroup key={line} label={statusLabel(l, status)} back>
          <RelatedLink
            id={`read-${finding.id}-to-${id}`}
            target={{ id, record: "review", line, title: text }}
            relation={statusLabel(l, status)}
          />
        </RelationGroup>
      )),
  );
}
