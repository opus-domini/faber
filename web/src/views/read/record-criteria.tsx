import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { createPortal } from "react-dom";
import type { Criterion, Document } from "../../api.gen";
import { Icon } from "../../components/icons";
import { locks } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { DeclarationLink } from "../../spec/requirement-links";
import { useSpec } from "../../spec/context";
import { CriterionBody, CriterionLines, CriterionTitle } from "../../spec/criterion";
import { RelatedLink, reference } from "./related-link";
import { ScopeLinks } from "./record-scope";
import { ChoiceBacklinks } from "./record-choices";
import { renderLinkedLines } from "./criterion-links";
import { DeclarationPill } from "../../spec/marks";
import { RecordRequirements } from "./record-requirements";
import type { DeclarationTargets } from "./use-declaration-targets";

// A stable ref opens the dialog once, even if a refresh or a route change
// renders the record again before the browser delivers the close event.
function openPreview(dialog: HTMLDialogElement | null) {
  dialog?.showModal();
}

export function RecordCriteria({
  document: record,
  targets,
}: {
  document: Document;
  targets: DeclarationTargets;
}) {
  const { params, data } = useSpec();
  const l = useLabels();
  const trace = !locks(data).trace;
  const [preview, setPreview] = useState<string>();
  const selected = record.criteria.find((c) => c.id === preview);
  const target = selected && targets.criteria.get(selected.id);
  return (
    <>
      <RecordRequirements criteria={record.criteria} targets={targets} preview={setPreview} />
      {record.criteria.map((criterion) => {
        const mount = targets.criteria.get(criterion.id);
        return (
          mount &&
          createPortal(
            <CriterionLines value={renderLinkedLines(mount.lines, data.records, params)}>
              <ReadCriterion criterion={criterion} trace={trace} />
            </CriterionLines>,
            mount.slot,
            criterion.id,
          )
        );
      })}
      {selected &&
        target &&
        createPortal(
          <CriterionLines value={renderLinkedLines(target.lines, data.records, params, "preview")}>
            <dialog
              ref={openPreview}
              onClose={() => setPreview(undefined)}
              aria-label={`${selected.id} · ${selected.text}`}
              closedby="any"
              className="m-auto max-h-[88dvh] w-[min(54rem,calc(100vw-1rem))] overscroll-contain rounded-panel border border-line bg-panel text-ink backdrop:bg-page/80"
            >
              <div className="sticky top-0 z-10 flex items-center justify-between gap-2 border-b border-line bg-panel py-1 pr-1 pl-4 desk:pl-6">
                <DeclarationLink line={selected.line}>
                  <Icon name="book-open" /> {l.readInContext} · L{selected.line}
                </DeclarationLink>
                <button
                  type="button"
                  onClick={(event) => event.currentTarget.closest("dialog")?.close()}
                  aria-label={l.close}
                  title={l.close}
                  className="flex size-target items-center justify-center rounded-control hover:bg-hover"
                >
                  <Icon name="x" />
                </button>
              </div>
              <div className="@container p-4 desk:p-6">
                <ReadCriterion criterion={selected} preview />
              </div>
            </dialog>
          </CriterionLines>,
          document.body,
        )}
    </>
  );
}

function ReadCriterion({
  criterion,
  trace = false,
  preview = false,
}: {
  criterion: Criterion;
  trace?: boolean;
  preview?: boolean;
}) {
  const { params, data } = useSpec();
  const l = useLabels();
  return (
    <div className="read-criterion">
      <DeclarationPill id={criterion.id} />
      <CriterionTitle criterion={criterion} />
      <div className="declaration-links">
        {criterion.requirements.map((id) => {
          const target = reference(data.records, id);
          return (
            target && (
              <RelatedLink
                key={id}
                id={`${preview ? "preview-" : ""}requirement-${criterion.id}-${id}`}
                target={target}
                relation={id.startsWith("NFR-") ? l.coversNonFunctional : l.coversFunctional}
              />
            )
          );
        })}
        {!preview && <ScopeLinks id={criterion.id} />}
        {!preview && <ChoiceBacklinks id={criterion.id} />}
        {trace && (
          <Link
            to="/specs/$month/$day/trace"
            params={params}
            search={{ ac: criterion.id }}
            id={`read-trace-${criterion.id}`}
            title={l.trace}
            className="font-medium text-accent"
          >
            <span>
              {l.trace}
              <span className="sr-only"> {criterion.id}</span>
            </span>
            <Icon name="waypoints" />
          </Link>
        )}
      </div>
      <CriterionBody criterion={criterion} />
    </div>
  );
}
