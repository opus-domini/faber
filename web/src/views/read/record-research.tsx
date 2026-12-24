import { Fragment } from "react";
import { createPortal } from "react-dom";
import type { Document } from "../../api.gen";
import { useLabels } from "../../i18n/labels";
import { pointLabel } from "../../i18n/status";
import { DeclarationPill } from "../../spec/marks";
import { DeclarationSource } from "./related-link";
import { RelationGroups, type Relation } from "./relations";
import type { DeclarationTargets } from "./use-declaration-targets";

// RecordResearch gives each recommendation its word, what it rests on and what
// takes it up, and each source the recommendations that use it.
export function RecordResearch({
  document: { recommendations, references },
  targets: {
    research: { limits, rows },
  },
}: {
  document: Document;
  targets: DeclarationTargets;
}) {
  const l = useLabels();
  return (
    <>
      {limits && createPortal(l.notCovered, limits.title)}
      {limits?.none &&
        createPortal(<span className="text-muted">{l.noResearchLimits}</span>, limits.none)}
      {recommendations.map((point) => {
        const { id, word, sources, answered_by, waits } = point;
        const row = rows.get(id);
        return (
          row && (
            <Fragment key={id}>
              {createPortal(
                <>
                  <DeclarationSource item={point}>
                    <DeclarationPill id={id} tone={waits ? "amber" : "grey"} />
                  </DeclarationSource>
                  <b data-point={word}>{pointLabel(l, word)}</b>
                </>,
                row.label,
              )}
              {createPortal(
                <>
                  <RelationGroups
                    origin={id}
                    links={[
                      ...sources.map((id): Relation => ({ id, label: "restsOn" })),
                      ...answered_by.map((id): Relation => ({ id, label: "answeredBy" })),
                    ]}
                  />
                  {waits && (
                    <span className="text-sm text-muted" data-waits="">
                      {l.noAnswerYet}
                    </span>
                  )}
                </>,
                row.links,
              )}
            </Fragment>
          )
        );
      })}
      {references.map((source) => {
        const row = rows.get(source.id);
        const users = recommendations.filter(({ sources }) => sources.includes(source.id));
        return (
          row && (
            <Fragment key={source.id}>
              {createPortal(<DeclarationSource item={source} />, row.label)}
              {createPortal(
                <RelationGroups
                  origin={source.id}
                  links={users.map(({ id }): Relation => ({ id, label: "usedBy" }))}
                />,
                row.links,
              )}
            </Fragment>
          )
        );
      })}
    </>
  );
}
