import { Link } from "@tanstack/react-router";
import type { MouseEventHandler, ReactNode } from "react";
import { Inline } from "../../components/inline";
import { rowText, subgridRow } from "../../components/layout";
import { Heading } from "../../components/panel";
import type { FindingAt } from "../../domain/verdicts";
import { count, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { Severity, Status } from "../../spec/marks";
import { FindingDetail } from "./finding-detail";
import type { Chosen } from "./selection";
import { useFindingPosition } from "./use-finding-position";

// The columns of the findings from 761 px: ID, severity, title, and what
// became of it. The rows of both groups share them, each as wide as its
// widest cell in either group, and the title takes the rest, so every title
// starts at one edge.
const columns =
  "desk:grid desk:grid-cols-[auto_auto_minmax(0,1fr)_auto] desk:items-center desk:gap-x-3";

export function Findings({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { evaluations, index, open, resolved, finding } = chosen;
  const later = index < evaluations.length - 1;
  const before = new Set(evaluations[index - 1]?.open ?? []);
  const remember = useFindingPosition(finding);
  return (
    <div className={`flex flex-col gap-y-5 ${columns}`} data-groups="">
      <Group
        chosen={chosen}
        onSelect={remember}
        id="review-open"
        title={l.openAtThis}
        rows={open}
        none={l.noOpenFinding}
        column={later ? l.afterThis : l.decision}
        fate={(row) => <Later row={row} later={later} raised={!before.has(row.id)} />}
      />
      <Group
        chosen={chosen}
        onSelect={remember}
        id="review-resolved"
        title={l.resolvedAtThis}
        rows={resolved}
        none={l.noResolution}
        column={l.decision}
        fate={(row) => row.decision && <Status token={row.decision.status} />}
      />
    </div>
  );
}

// Later says what became of a finding open at the evaluation: its resolution
// or else the last decision a later evaluation wrote. At the last evaluation
// it gives the decision this one wrote, which kept the finding open, or says
// that the evaluation raised it.
function Later({ row, later, raised }: { row: FindingAt; later: boolean; raised: boolean }) {
  const l = useLabels();
  if (!later) {
    if (row.decision) {
      return <Status token={row.decision.status} />;
    }
    return raised ? <span className="text-sm text-muted">{l.newHere}</span> : null;
  }
  if (!row.after) {
    return <span className="text-sm text-muted">{l.noLaterDecision}</span>;
  }
  return (
    <span className="flex flex-wrap items-center gap-x-1.5 text-sm text-muted">
      <Phrase
        label={l.decidedIn}
        values={{
          status: <Status token={row.after.decision.status} />,
          n: row.after.number,
        }}
      />
    </span>
  );
}

// Group is one of the two groups of findings, one line each, the last column
// saying what became of each.
function Group({
  chosen,
  onSelect,
  id,
  title,
  rows,
  none,
  column,
  fate,
}: {
  chosen: Chosen;
  onSelect: MouseEventHandler<HTMLAnchorElement>;
  id: string;
  title: string;
  rows: FindingAt[];
  none: string;
  column: string;
  fate: (row: FindingAt) => ReactNode;
}) {
  const l = useLabels();
  const { finding } = chosen;
  const holds = rows.some((row) => row.id === finding);
  const away = finding && !holds ? "hidden desk:grid" : "";
  return (
    <section aria-labelledby={id} className={`space-y-2 ${subgridRow} ${away}`} data-group={id}>
      <div className={`desk:col-span-full ${finding ? "hidden desk:block" : ""}`}>
        <Heading
          id={id}
          title={title}
          aside={<span data-group-count="">{count(l, "findings", rows.length)}</span>}
        />
      </div>
      {rows.length === 0 ? (
        <p className="text-sm text-muted desk:col-span-full">{none}</p>
      ) : (
        <div
          className={`${subgridRow} ${
            finding
              ? "desk:overflow-clip desk:rounded-control desk:border desk:border-line"
              : "overflow-clip rounded-control border border-line"
          }`}
        >
          <div
            aria-hidden="true"
            className={`hidden border-b border-line bg-sunk px-3 py-1.5 text-xs font-semibold text-muted ${subgridRow}`}
          >
            <span>{l.finding}</span>
            <span>{l.severity}</span>
            <span>{l.title}</span>
            <span>{column}</span>
          </div>
          <ul className={subgridRow}>
            {rows.map((row, i) => (
              <FindingRow
                key={row.id}
                chosen={chosen}
                onSelect={onSelect}
                row={row}
                fate={fate(row)}
                place={{ index: i + 1, total: rows.length }}
              />
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}

function FindingRow({
  chosen,
  onSelect,
  row,
  fate,
  place,
}: {
  chosen: Chosen;
  onSelect: MouseEventHandler<HTMLAnchorElement>;
  row: FindingAt;
  fate: ReactNode;
  place: { index: number; total: number };
}) {
  const { params, finding, evaluation } = chosen;
  const current = finding === row.id;
  return (
    <li
      className={`${subgridRow} ${
        current
          ? "desk:border-b desk:border-line desk:last:border-b-0"
          : `border-b border-line last:border-b-0 ${finding ? "hidden desk:grid" : ""}`
      }`}
    >
      <Link
        to="/specs/$month/$day/review"
        params={params}
        search={{ rv: evaluation.line, ...(current ? {} : { finding: row.id }) }}
        state={{ fromList: true }}
        resetScroll={false}
        onClick={onSelect}
        id={`review-finding-${row.id}`}
        aria-expanded={current}
        className={`min-h-target flex-wrap items-center gap-x-2 gap-y-1 px-3 py-2 text-sm text-ink hover:bg-hover ${current ? "hidden desk:grid" : "flex"} ${subgridRow}`}
        data-chosen={current ? "" : undefined}
        data-finding={row.id}
      >
        <code className="font-semibold text-accent">{row.id}</code>
        <span className="flex">{row.finding && <Severity token={row.finding.severity} />}</span>
        <span
          className={`w-full min-w-0 desk:w-auto ${current ? "break-words" : rowText}`}
          data-written=""
        >
          {row.finding ? <Inline text={row.finding.title} /> : ""}
        </span>
        <span className="hidden desk:flex">{fate}</span>
      </Link>
      {current && <FindingDetail chosen={chosen} row={row} fate={fate} place={place} />}
    </li>
  );
}
