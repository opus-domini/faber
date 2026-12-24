import { useState } from "react";
import { createPortal } from "react-dom";
import type { Criterion, Document } from "../../api.gen";
import { Icon } from "../../components/icons";
import { count, fill, useLabels, type Labels } from "../../i18n/labels";
import { DeclarationLink } from "../../spec/requirement-links";
import { useSpec } from "../../spec/context";
import { CriterionBody, CriterionLines, CriterionTitle } from "../../spec/criterion";
import { RelationGroups, choiceRelationsOf, scopeRelationsOf } from "./relations";
import { renderLinkedLines } from "./criterion-links";
import { DeclarationPill } from "../../spec/marks";
import { ReadTraceLink } from "./read-exits";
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
  titles,
  line,
}: {
  document: Document;
  targets: DeclarationTargets;
  titles: boolean;
  line: number | undefined;
}) {
  const { params, data } = useSpec();
  const l = useLabels();
  const trace = data.summary.plan;
  const [preview, setPreview] = useState<string>();
  const selected = record.criteria.find((c) => c.id === preview);
  const target = selected && targets.criteria.get(selected.id);
  // A new mode, or a link to a line of a criterion, forgets what was folded.
  const arrived = line === undefined ? undefined : record.criteria.findLast((c) => c.line <= line);
  return (
    <>
      <RecordRequirements
        criteria={record.criteria}
        targets={targets}
        // Only the record that holds the criteria can preview one. From any
        // other the link opens it there.
        preview={record.criteria.length ? setPreview : undefined}
      />
      {record.criteria.map((criterion) => {
        const mount = targets.criteria.get(criterion.id);
        return (
          mount &&
          createPortal(
            <CriterionLines value={renderLinkedLines(mount.lines, data.records, params)}>
              <ReadCriterion
                criterion={criterion}
                trace={trace}
                titles={titles}
                arrived={arrived === criterion ? line : undefined}
              />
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

// criterionSize says how much a folded criterion holds.
function criterionSize(l: Labels, { scenarios, constraints }: Criterion): string {
  if (scenarios.length === 0) return constraints.length > 1 ? l.constraints : l.constraint;
  const steps = count(
    l,
    "steps",
    scenarios.reduce((n, scenario) => n + scenario.steps.length, 0),
  );
  const [only] = scenarios;
  if (scenarios.length > 1) return `${count(l, "scenarios", scenarios.length)} · ${steps}`;
  return only?.examples
    ? `${l.scenarioOutline} · ${count(l, "examples", only.examples.rows.length)}`
    : steps;
}

function ReadCriterion({
  criterion,
  trace = false,
  preview = false,
  titles = false,
  arrived,
}: {
  criterion: Criterion;
  trace?: boolean;
  preview?: boolean;
  titles?: boolean;
  arrived?: number | undefined;
}) {
  const { records } = useSpec().data;
  const l = useLabels();
  const [open, setOpen] = useState(!titles || arrived !== undefined);
  const [shown, setShown] = useState({ titles, arrived });
  if (shown.titles !== titles || shown.arrived !== arrived) {
    setShown({ titles, arrived });
    // Leaving a criterion does not fold it: only a new mode or an arrival counts.
    if (arrived !== undefined) setOpen(true);
    else if (shown.titles !== titles) setOpen(!titles);
  }
  const steps = `read-steps-${criterion.id}`;
  return (
    <div className="read-criterion">
      <DeclarationPill id={criterion.id} />
      <div className="criterion-head">
        {!preview && (
          <button
            type="button"
            id={`read-fold-${criterion.id}`}
            aria-expanded={open}
            aria-controls={steps}
            aria-label={fill(l.criterionSteps, { id: criterion.id })}
            onClick={() => setOpen(!open)}
            className="criterion-fold"
          >
            <Icon name="chevron-right" />
          </button>
        )}
        <CriterionTitle criterion={criterion} />
        {!open && (
          <span className="basis-full pl-7 text-sm text-muted" data-criterion-size="">
            {criterionSize(l, criterion)}
          </span>
        )}
      </div>
      <div className="declaration-links">
        <RelationGroups
          origin={criterion.id}
          linkID={(id) =>
            criterion.requirements.includes(id)
              ? `${preview ? "preview-" : ""}requirement-${criterion.id}-${id}`
              : `${preview ? "preview" : "read"}-${criterion.id}-to-${id}`
          }
          links={[
            ...criterion.requirements.map((id) => ({
              id,
              label: "covers" as const,
              hint: id.startsWith("NFR-") ? l.coversNonFunctional : l.coversFunctional,
            })),
            ...(preview
              ? []
              : [
                  ...scopeRelationsOf(records, criterion.id),
                  ...choiceRelationsOf(records, criterion.id),
                ]),
          ]}
        />
        {trace && <ReadTraceLink id={criterion.id} />}
      </div>
      <div id={preview ? undefined : steps} hidden={!open} className="criterion-steps-slot">
        <CriterionBody criterion={criterion} />
      </div>
    </div>
  );
}
