import { Link } from "@tanstack/react-router";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { PickMenu, pickLink } from "../../spec/pick-menu";
import { count, fill, useLabels } from "../../i18n/labels";
import { planAt } from "../../navigation/search";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill } from "../../spec/marks";
import { MilestoneLabel, type MilestoneRow } from "./milestones";
import { final, type Chosen } from "./selection";

// MilestoneHead stands over the checklist and the detail: the chosen milestone,
// what it delivers, its place and its count. Under 69.5rem, where the index
// gives way, its title opens the list of the milestones, and two arrows lead to
// the ones before and after it.
export function MilestoneHead({ chosen, rows }: { chosen: Chosen; rows: MilestoneRow[] }) {
  const l = useLabels();
  const at = rows.findIndex((m) => m.id === chosen.milestone);
  const current = rows[at]!;
  const passage = chosen.spec.records.plan.milestones.find((m) => m.id === current.id);
  const title = (
    <>
      <span className="flex shrink-0">
        {passage ? <DeclarationPill id={passage.id} /> : <Icon name="list-checks" />}
      </span>
      <span className="min-w-0 break-words" data-written={passage && ""}>
        <Inline text={current.text} />
      </span>
    </>
  );
  const row = "flex min-w-0 items-center gap-2.5 text-lg/6 font-semibold";
  return (
    <section
      className="menu-anchor grid grid-cols-[minmax(0,1fr)_auto] items-center @min-[48rem]/head:grid-cols-[minmax(0,1fr)_auto_auto] gap-y-1.5 rounded-panel border border-line bg-panel px-4 py-3"
      aria-labelledby="plan-m-current"
      data-panel="plan-milestone"
    >
      <h3 className="min-w-0">
        <span id="plan-m-current" className={`${row} hidden @plan/view:flex`}>
          {title}
        </span>
        <button
          type="button"
          popoverTarget="milestone-menu"
          className={`${row} -mx-2 min-h-target max-w-full rounded-control px-2 py-1 text-left hover:bg-hover desk:min-h-9 @plan/view:hidden`}
          title={l.chooseMilestone}
          aria-describedby="plan-m-progress"
          id="plan-m-selector"
          data-selector=""
        >
          {title}
          <span className="flex text-muted">
            <Icon name="chevron-down" />
          </span>
        </button>
      </h3>
      <div className="col-start-2 row-start-1 ml-4 flex gap-1.5 self-start @min-[48rem]/head:col-start-3 @plan/view:hidden">
        <Arrow chosen={chosen} row={rows[at - 1]} which="previous" />
        <Arrow chosen={chosen} row={rows[at + 1]} which="next" />
      </div>
      {passage?.delivers && (
        <p
          className="col-span-full max-w-measure text-sm/relaxed break-words"
          data-delivers=""
          data-written=""
        >
          <Inline text={passage.delivers.text} />
        </p>
      )}
      <p
        className="col-span-full flex flex-wrap items-baseline gap-x-3 text-sm text-muted @min-[48rem]/head:col-span-1 @min-[48rem]/head:col-start-2 @min-[48rem]/head:row-start-1 @min-[48rem]/head:ml-4"
        id="plan-m-progress"
      >
        <span>
          {passage && `${fill(l.milestonePlace, { n: at + 1, total: rows.length - 1 })} · `}
          <span data-marked="">
            {fill(count(l, "markedOf", current.total), { marked: current.marked })}
          </span>
          {current.reopenings > 0 && ` · ${count(l, "reopenedInEntries", current.reopenings)}`}
        </span>
        {passage && (
          <LineLink
            id="plan-milestone-read"
            params={chosen.params}
            record="plan"
            line={passage.line}
          />
        )}
      </p>
      <MilestoneMenu chosen={chosen} rows={rows} />
    </section>
  );
}

// Arrow leads to a milestone beside the chosen one, or stands faint where
// there is none, so neither arrow moves.
function Arrow({
  chosen,
  row,
  which,
}: {
  chosen: Chosen;
  row: MilestoneRow | undefined;
  which: "previous" | "next";
}) {
  const l = useLabels();
  const label = which === "previous" ? l.previousMilestone : l.nextMilestone;
  const icon = <Icon name={which === "previous" ? "chevron-left" : "chevron-right"} />;
  const frame =
    "flex size-target items-center justify-center rounded-control border border-line desk:size-9";
  return row ? (
    <Link
      to="/specs/$month/$day/plan"
      params={chosen.params}
      search={planAt({ m: row.id, item: undefined, filter: chosen.search.filter })}
      resetScroll={false}
      id={`plan-m-${which}`}
      aria-label={label}
      title={label}
      className={`${frame} hover:bg-hover`}
    >
      {icon}
    </Link>
  ) : (
    <span aria-disabled="true" className={`${frame} text-muted opacity-50`}>
      {icon}
    </span>
  );
}

function MilestoneMenu({ chosen, rows }: { chosen: Chosen; rows: MilestoneRow[] }) {
  return (
    <PickMenu id="milestone-menu" rows={rows} apart={final}>
      {(m, close) => (
        <Link
          to="/specs/$month/$day/plan"
          params={chosen.params}
          search={planAt({ m: m.id, item: undefined, filter: chosen.search.filter })}
          resetScroll={false}
          onClick={close}
          id={`plan-pick-${m.id}`}
          className={pickLink}
          data-chosen={m.id === chosen.milestone ? "" : undefined}
        >
          <MilestoneLabel m={m} />
        </Link>
      )}
    </PickMenu>
  );
}
