import { Fragment, type ReactNode } from "react";
import { createPortal } from "react-dom";
import type { Document, Evaluation, Event, Finding, Item } from "../../api.gen";
import { Pill } from "../../components/pill";
import { useLabels, fill } from "../../i18n/labels";
import { phaseLabel, statusLabel } from "../../i18n/status";
import { useSpec } from "../../spec/context";
import { DeclarationPill, Status } from "../../spec/marks";
import { ReadEvidenceLink, ReadPlanLink, ReadReviewLink } from "./read-exits";
import { DeclarationSource, RelatedLink, reference, type Reference } from "./related-link";
import { RelationGroup, RelationGroups } from "./relations";
import type { DeclarationTargets } from "./use-declaration-targets";

// RecordWork draws the parts of an execution and of a review on the grid of
// the other records: the ID, the text as written and the links it declares.
export function RecordWork({
  document,
  items,
  targets: { work },
}: {
  document: Document;
  items: Item[];
  targets: DeclarationTargets;
}) {
  return (
    <>
      {items.map((item) => {
        const place = work.items.get(item.id);
        return (
          place && (
            <Fragment key={item.id}>
              {createPortal(<ItemLink item={item} />, place.label)}
              {createPortal(
                <>
                  <RelationGroups
                    origin={item.id}
                    links={item.criteria.map((id) => ({ id, label: "validates" }))}
                  />
                  <ReadPlanLink id={item.id} />
                </>,
                place.links,
              )}
            </Fragment>
          )
        );
      })}
      {document.events.map((event) => {
        const place = work.entries.get(event.id);
        return (
          place && (
            <Fragment key={event.id}>
              {createPortal(<DeclarationSource item={event} />, place.label)}
              {createPortal(
                <EntryHead event={event} events={document.events} items={items} />,
                place.head,
              )}
              {place.findings && createPortal(<EntryFindings event={event} />, place.findings)}
            </Fragment>
          )
        );
      })}
      {document.evaluations.map((evaluation) => {
        const place = work.evaluations.get(evaluation.id);
        return (
          <Fragment key={evaluation.id}>
            {place && createPortal(<DeclarationSource item={evaluation} />, place.label)}
            {place && createPortal(<EvaluationFacts evaluation={evaluation} />, place.facts)}
            {[...evaluation.results, ...evaluation.decisions].map(({ id, line }) => {
              const row = work.judged.get(line);
              return row && createPortal(<Judged id={id} line={line} />, row.label, line);
            })}
          </Fragment>
        );
      })}
      {document.findings.map((finding) => {
        const place = work.findings.get(finding.id);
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
      {work.tokens.map(({ slot, token }, i) => createPortal(<Token token={token} />, slot, i))}
    </>
  );
}

// The line of an item links its ID to the plan, which declares it.
function ItemLink({ item: { id, line, text } }: { item: Item }) {
  const l = useLabels();
  return (
    <RelatedLink
      id={`read-item-${id}`}
      target={{ id, record: "plan", line, title: text }}
      relation={l.plan}
      place={false}
    />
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

function EntryHead({ event, events, items }: { event: Event; events: Event[]; items: Item[] }) {
  const l = useLabels();
  const corrected = events.find((other) => other.id === event.corrects);
  const targets: Reference[] = event.ids.flatMap((id) => {
    const item = items.find((item) => item.id === id);
    return item ? [{ id, record: "execution", line: item.mark, title: item.text }] : [];
  });
  if (corrected) {
    const { id, line, text } = corrected;
    targets.push({ id, record: "execution", line, title: text });
  }
  return (
    <>
      <Token token={event.action} />
      {targets.map((target) => (
        <RelatedLink
          key={target.id}
          id={`read-${event.id}-to-${target.id}`}
          target={target}
          relation={statusLabel(l, event.action)}
        />
      ))}
      {event.milestones.map((id) => (
        <DeclarationPill key={id} id={id} size="sm" />
      ))}
      <ReadEvidenceLink id={event.id} />
    </>
  );
}

function EntryFindings({ event }: { event: Event }) {
  const {
    data: {
      records: { review },
    },
  } = useSpec();
  const l = useLabels();
  return (
    <span className="flex flex-wrap items-center gap-1.5">
      <strong>{l.findingsTitle}</strong>
      {event.findings.map((id) => {
        const finding = review.findings.find((finding) => finding.id === id);
        return finding ? (
          <RelatedLink
            key={id}
            id={`read-${event.id}-to-${id}`}
            target={findingTarget(finding)}
            relation={l.finding}
          />
        ) : (
          <DeclarationPill key={id} id={id} size="sm" />
        );
      })}
    </span>
  );
}

function findingTarget({ id, line, title }: Finding): Reference {
  return { id, record: "review", line, title };
}

function EvaluationFacts({ evaluation }: { evaluation: Evaluation }) {
  const l = useLabels();
  const facts: [string, ReactNode][] = [
    [l.date, evaluation.date],
    [l.phase, phaseLabel(l, evaluation.phase)],
    [
      l.revision,
      <span key="revision" className="font-mono text-xs/5 wrap-anywhere" translate="no">
        {evaluation.revision}
      </span>,
    ],
    [l.verdict, <Token key="verdict" token={evaluation.verdict} />],
  ];
  return (
    <>
      <dl>
        {facts.map(([name, value]) => (
          <div key={name}>
            <dt>{name}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
      <ReadReviewLink id={evaluation.id} />
    </>
  );
}

// A result starts with its criterion and a decision with its finding.
function Judged({ id, line }: { id: string; line: number }) {
  const {
    data: { records },
  } = useSpec();
  const l = useLabels();
  const finding = records.review.findings.find((finding) => finding.id === id);
  const target = finding ? findingTarget(finding) : reference(records, id);
  if (!target) return <DeclarationPill id={id} size="sm" />;
  return (
    <RelatedLink
      id={`read-${line}-to-${id}`}
      target={target}
      relation={finding ? l.finding : l.familyAC}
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
