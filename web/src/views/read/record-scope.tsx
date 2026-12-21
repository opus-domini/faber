import { Fragment } from "react";
import { createPortal } from "react-dom";
import type { ScopeItem } from "../../api.gen";
import { useLabels } from "../../i18n/labels";
import { RelationGroups } from "./relations";
import type { DeclarationTargets } from "./use-declaration-targets";

export function RiskResponses({
  item,
  targets,
  preview,
}: {
  item: ScopeItem | undefined;
  targets: DeclarationTargets;
  preview: ((id: string) => void) | undefined;
}) {
  const l = useLabels();
  return item?.responses.map((response) => {
    const row = targets.responses.get(response.line);
    if (!row) return null;
    const check = response.kind === "Check";
    return (
      <Fragment key={response.line}>
        {createPortal(check ? l.scopeCheck : l.scopeMitigation, row.label)}
        {createPortal(
          <RelationGroups
            origin={item.id}
            links={response.targets.map((id) => ({
              id,
              label: check ? "scopeCheckedBy" : "scopeMitigatedBy",
            }))}
            linkID={(id) => `read-${item.id}-${response.line}-to-${id}`}
            preview={preview}
          />,
          row.links,
        )}
      </Fragment>
    );
  });
}
