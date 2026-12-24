import type { ReactNode } from "react";
import { useParams } from "@tanstack/react-router";
import type { Records } from "../../api.gen";
import { Icon } from "../../components/icons";
import { fill, useLabels, type Labels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { CompactLink, RelatedLink, reference, type LinkTone, type Reference } from "./related-link";

export interface Relation {
  id: string;
  label: keyof Labels;
  // What the hint says when it tells more than the name of the group.
  hint?: string;
  // Color says that the relation asks for work.
  tone?: LinkTone;
}

// The other declaration writes these links. Read derives them from it, so
// their arrow points back at the item. Every other link is written in place.
const incoming = new Set<keyof Labels>([
  "coveredByCriterion",
  "scopeSupportedBy",
  "scopeChecks",
  "scopeMitigates",
  "impactSourceOf",
  "impactAddressedBy",
  "choiceEffective",
  "choicePrior",
  "choiceReplacedBy",
  "choiceAmendedBy",
  "choiceAffectedBy",
  "choiceAuthorizes",
  "proof",
  "repairedBy",
  "correctedByEntry",
  "raised",
  "repair",
  "decisionResolved",
  "decisionPartial",
  "answeredBy",
  "usedBy",
]);

const scopeRelations: Record<string, keyof Labels> = {
  Supports: "scopeSupports",
  "Supported by": "scopeSupportedBy",
  Checks: "scopeChecks",
  "Source of": "impactSourceOf",
  "Addressed by": "impactAddressedBy",
  Mitigates: "scopeMitigates",
};

const choiceBacklinks: Record<string, keyof Labels> = {
  Answers: "choicePrior",
  Defers: "choicePrior",
  Supersedes: "choiceReplacedBy",
  Changes: "choiceAmendedBy",
  Affects: "choiceAffectedBy",
  "Authorized by": "choiceAuthorizes",
};

export function scopeRelationsOf(records: Records, id: string): Relation[] {
  // choiceRelationsOf also accounts for superseded decisions. Here group
  // repeated responses by destination without merging the responses themselves.
  const links = new Map<string, keyof Labels>();
  for (const link of records.requirements.scope_links[id] ?? []) {
    const label = scopeRelations[link.relation];
    if (label) links.set(link.id, label);
  }
  return [...links].map(([id, label]) => ({ id, label }));
}

export function choiceRelationsOf(records: Records, id: string, effective?: string): Relation[] {
  const links: Relation[] = [];
  if (effective) links.push({ label: "choiceEffective", id: effective });
  for (const choice of [...records.requirements.choices, ...records.plan.choices]) {
    if (choice.id === effective) continue;
    const link = choice.links.find((link) => link.id === id);
    if (!link) continue;
    const prior = link.relation === "Affects" && choice.state === "superseded";
    links.push({ label: prior ? "choicePrior" : choiceBacklinks[link.relation]!, id: choice.id });
  }
  return links;
}

// More than this many IDs in a group fold into their count.
const shownInPlace = 4;

// RelationGroups names each relation of an item beside its text, the links
// the item writes before those another item writes about it.
export function RelationGroups({
  origin,
  links,
  linkID = (id) => `read-${origin}-to-${id}`,
  preview,
}: {
  origin: string;
  links: Relation[];
  linkID?: (id: string) => string;
  preview?: ((id: string) => void) | undefined;
}) {
  const {
    data: { records },
  } = useSpec();
  const { record } = useParams({ strict: false });
  const l = useLabels();
  const groups = [...Map.groupBy(links, (link) => link.label)].sort(
    ([a], [b]) => Number(incoming.has(a)) - Number(incoming.has(b)),
  );
  return groups.map(([label, group]) => {
    const known = group.flatMap(({ id, hint, tone }) => {
      const target = reference(records, id, record);
      return target ? [{ target, hint: hint ?? l[label], tone }] : [];
    });
    if (!known.length) return null;
    return (
      <RelationGroup key={label} label={l[label]} back={incoming.has(label)}>
        {known.length > shownInPlace ? (
          <FoldedLinks
            id={`${linkID(label)}-list`}
            title={`${origin} · ${l[label]}`}
            targets={known.map(({ target }) => target)}
            linkID={linkID}
          />
        ) : (
          known.map(({ target, hint, tone }) => (
            <RelatedLink
              key={target.id}
              id={linkID(target.id)}
              target={target}
              relation={hint}
              {...(tone ? { tone } : {})}
              {...(preview && target.id.startsWith("AC-") ? { preview } : {})}
            />
          ))
        )}
      </RelationGroup>
    );
  });
}

export function RelationGroup({
  label,
  back,
  children,
}: {
  label: string;
  back: boolean;
  children: ReactNode;
}) {
  return (
    <div className="relation" role="group" aria-label={label}>
      <span className="relation-name" aria-hidden="true">
        <Icon name={back ? "arrow-left" : "arrow-right"} />
        <span>{label}</span>
      </span>
      <span className="relation-ids">{children}</span>
    </div>
  );
}

// Closing the list gives the focus back to its count, which Back restores.
function FoldedLinks({
  id,
  title,
  targets,
  linkID,
}: {
  id: string;
  title: string;
  targets: Reference[];
  linkID: (id: string) => string;
}) {
  const l = useLabels();
  return (
    <>
      <button type="button" id={`${id}-count`} className="relation-count" popoverTarget={id}>
        <span className="caps-middle">{fill(l.linkedItems, { n: targets.length })}</span>
        <Icon name="chevron-down" />
      </button>
      <div id={id} popover="auto" className="relation-list" role="dialog" aria-label={title}>
        <div className="flex items-center justify-between gap-2 border-b border-line pl-3 text-sm font-semibold">
          <span>
            {title} · {targets.length}
          </span>
          <button
            type="button"
            popoverTarget={id}
            popoverTargetAction="hide"
            aria-label={l.close}
            title={l.close}
            className="flex size-target items-center justify-center rounded-control text-muted hover:bg-hover"
          >
            <Icon name="x" />
          </button>
        </div>
        <ul className="overflow-y-auto overscroll-contain p-1.5">
          {targets.map((target) => (
            <li key={target.id}>
              <CompactLink id={linkID(target.id)} target={target} />
            </li>
          ))}
        </ul>
      </div>
    </>
  );
}
