import { Fragment } from "react";
import { createPortal } from "react-dom";
import type { ScopeItem } from "../../api.gen";
import { useLabels, type Labels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { LinkGroups } from "./record-choices";
import { RelatedLink, reference } from "./related-link";
import type { DeclarationTargets } from "./use-declaration-targets";

const relations: Record<string, keyof Labels> = {
  Supports: "scopeSupports",
  "Supported by": "scopeSupportedBy",
  Checks: "scopeChecks",
  "Source of": "impactSourceOf",
  "Addressed by": "impactAddressedBy",
  Mitigates: "scopeMitigates",
};

export function ScopeLinks({ id }: { id: string }) {
  const {
    data: { records },
  } = useSpec();
  // ChoiceBacklinks also accounts for superseded decisions. Here group
  // repeated responses by destination without merging the responses themselves.
  const links = new Map<string, keyof Labels>();
  for (const link of records.requirements.scope_links[id] ?? []) {
    const label = relations[link.relation];
    if (label) links.set(link.id, label);
  }
  return <LinkGroups origin={id} links={[...links].map(([id, label]) => ({ id, label }))} />;
}

export function RiskResponses({
  item,
  targets,
  preview,
}: {
  item: ScopeItem | undefined;
  targets: DeclarationTargets;
  preview: (id: string) => void;
}) {
  const {
    data: { records },
  } = useSpec();
  const l = useLabels();
  return item?.responses.map((response) => {
    const row = targets.responses.get(response.line);
    if (!row) return null;
    const check = response.kind === "Check";
    return (
      <Fragment key={response.line}>
        {createPortal(check ? l.scopeCheck : l.scopeMitigation, row.label)}
        {createPortal(
          response.targets.map((id) => {
            const target = reference(records, id);
            return (
              target && (
                <RelatedLink
                  key={id}
                  id={`read-${item.id}-${response.line}-to-${id}`}
                  target={target}
                  relation={check ? l.scopeCheckedBy : l.scopeMitigatedBy}
                  {...(check ? { preview } : {})}
                />
              )
            );
          }),
          row.links,
        )}
      </Fragment>
    );
  });
}
