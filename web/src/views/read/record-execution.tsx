import { Fragment } from "react";
import { createPortal } from "react-dom";
import type { Document, Event, Item } from "../../api.gen";
import { correctionsOf, findingsOf, standingOn, superseded } from "../../domain/entries";
import { milestoneOf } from "../../domain/facts";
import { fill, useLabels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { useSpec } from "../../spec/context";
import { DeclarationPill } from "../../spec/marks";
import type { ExecutionTargets } from "./mount-execution";
import { ReadEvidenceLink, ReadPlanLink } from "./read-exits";
import { DeclarationSource, RelatedLink, itemReference, reference } from "./related-link";
import { RelationGroups, type Relation } from "./relations";
import type { DeclarationTargets } from "./use-declaration-targets";

// RecordExecution draws an execution on the grid of the other records: how far
// each milestone is, the entry behind every mark, and the entries themselves.
export function RecordExecution({
  document: { events, limits },
  items,
  targets: { execution },
}: {
  document: Document;
  items: Item[];
  targets: DeclarationTargets;
}) {
  return (
    <>
      <Board items={items} targets={execution} />
      <Limits limits={limits} items={items} targets={execution} />
      {[...execution.milestones].map(([id, place]) => (
        <Fragment key={id}>
          {createPortal(<DeclarationPill id={id} />, place.label)}
          {createPortal(<MilestoneProgress id={id} items={items} />, place.links)}
        </Fragment>
      ))}
      {items.map((item) => {
        const place = execution.items.get(item.id);
        return (
          place && (
            <Fragment key={item.id}>
              {createPortal(<ItemSource item={item} />, place.label)}
              {createPortal(
                <RelationGroups origin={item.id} links={linksOf(item, events)} />,
                place.links,
              )}
            </Fragment>
          )
        );
      })}
      {events.map((event) => {
        const place = execution.entries.get(event.id);
        return (
          place && (
            <Fragment key={event.id}>
              {createPortal(
                <EntryLabel event={event} past={superseded(event, items, limits)} />,
                place.label,
              )}
              {place.words.map(({ slot, word }, i) => createPortal(<Word word={word} />, slot, i))}
              {createPortal(
                <>
                  <RelationGroups origin={event.id} links={aboutEntry(event, events, items)} />
                  <ReadEvidenceLink id={event.id} />
                </>,
                place.links,
              )}
            </Fragment>
          )
        );
      })}
    </>
  );
}

const proofs: Record<string, Pick<Relation, "label" | "tone">> = {
  Archived: { label: "phaseArchive" },
  Failed: { label: "wordFailed", tone: "amber" },
  Reopened: { label: "wordReopened", tone: "amber" },
  "Also reopened": { label: "wordReopened", tone: "amber" },
};

function linksOf(item: Item, events: Event[]): Relation[] {
  return [
    ...item.criteria.map((id) => ({ id, label: "validates" }) as const),
    ...item.impacts.map((id) => ({ id, label: "impactAddresses" }) as const),
    ...(item.entry ? [{ id: item.entry, label: "proof", ...proofs[item.outcome] } as const] : []),
    ...correctionsOf(item.entry, events).map((id) => ({ id, label: "correctedByEntry" }) as const),
  ];
}

// aboutEntry names what the entry answers, what later entries did about it,
// and the items that rest on it now.
function aboutEntry(event: Event, events: Event[], items: Item[]): Relation[] {
  const relation = (label: Relation["label"]) => (id: string) => ({ id, label });
  const proved = standingOn(event, items).filter((item) => item.checked);
  return [
    ...findingsOf(event).map(relation("findingsTitle")),
    ...event.repairs.map(relation("repairs")),
    ...(proved.length && proved[0]!.outcome !== "Archived"
      ? proved.map(({ id }) => id).map(relation("provesNow"))
      : []),
    ...events
      .filter(({ repairs }) => repairs.includes(event.id))
      .map(({ id }) => id)
      .map(relation("repairedBy")),
    ...correctionsOf(event.id, events).map(relation("correctedByEntry")),
  ];
}

// The board links each ID that stays open to its row. A run of IDs leads to
// the first one.
function Board({ items, targets: { board } }: { items: Item[]; targets: ExecutionTargets }) {
  const l = useLabels();
  return [...board].map(([group, { label, open, ids }]) => (
    <Fragment key={group}>
      {createPortal(<DeclarationPill id={group} size="sm" />, label)}
      {createPortal(
        ids.length ? (
          <span className="relation-ids">
            {ids.map((run) => (
              <ItemRun key={run} run={run} items={items} origin="board" tone="amber" />
            ))}
          </span>
        ) : (
          <span className="text-sm text-muted">{l.nothingOpen}</span>
        ),
        open,
      )}
    </Fragment>
  ));
}

function ItemRun({
  run,
  items,
  origin,
  tone,
}: {
  run: string;
  items: Item[];
  origin: string;
  tone?: "amber";
}) {
  const l = useLabels();
  const item = items.find(({ id }) => id === run.split("–")[0]);
  return (
    item && (
      <RelatedLink
        id={`read-${origin}-to-${run}`}
        target={itemReference(item)}
        name={run}
        relation={l.item}
        {...(tone ? { tone } : {})}
      />
    )
  );
}

function Limits({
  limits,
  items,
  targets,
}: {
  limits: Document["limits"];
  items: Item[];
  targets: ExecutionTargets;
}) {
  const {
    data: { records },
  } = useSpec();
  const l = useLabels();
  if (!targets.limits) return null;
  return (
    <>
      {createPortal(l.limits, targets.limits.title)}
      {targets.limits.rows.map(({ links, ids }, i) => {
        const entry = reference(records, limits[i]?.entry ?? "");
        return createPortal(
          <span className="relation-ids">
            {ids.map((run) => (
              <ItemRun key={run} run={run} items={items} origin={`limit-${i}`} />
            ))}
            {entry && (
              <RelatedLink
                id={`read-limit-${i}`}
                target={entry}
                relation={l.evidence}
                tone="accent"
              />
            )}
          </span>,
          links,
          i,
        );
      })}
    </>
  );
}

function MilestoneProgress({ id, items }: { id: string; items: Item[] }) {
  const l = useLabels();
  const group = milestoneOf(id);
  const own = items.filter((item) => milestoneOf(item.id) === group);
  return (
    <>
      <span className="text-sm whitespace-nowrap text-ink tabular-nums">
        {fill(l.itemsMarked, {
          marked: own.filter((item) => item.checked).length,
          total: own.length,
        })}
      </span>
      <ReadPlanLink id={group} />
    </>
  );
}

// The line of an item links its ID to the plan, which declares it.
function ItemSource({ item: { id, line, text } }: { item: Item }) {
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

// An entry that later ones replaced keeps its text and steps back.
function EntryLabel({ event, past }: { event: Event; past: boolean }) {
  return (
    <span data-past={past ? "" : undefined}>
      <DeclarationSource item={event} />
    </span>
  );
}

function Word({ word }: { word: string }) {
  return statusLabel(useLabels(), word);
}
