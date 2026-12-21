import { Link, useParams } from "@tanstack/react-router";
import type { Document, Spec } from "../api.gen";
import { Icon } from "../components/icons";
import { locks } from "../domain/facts";
import { fill, useLabels } from "../i18n/labels";
import { phaseLabel } from "../i18n/status";
import { RecordState, Verdict } from "./marks";
import { openSources } from "./sources";

// SpecLine is the line of the spec on a desk: its title and four indicators.
// A title too long for the rest of the line takes a second, and indicators
// that would leave it less than 15rem go under it, where they wrap if the
// window is narrower still.
export function SpecLine({ spec }: { spec: Spec }) {
  return (
    <div className="hidden min-h-14 flex-wrap items-center gap-x-4 gap-y-2 py-2 desk:flex">
      <h1
        className="line-clamp-2 min-w-0 flex-[1_1_15rem] text-xl leading-snug font-semibold"
        title={spec.title}
        data-written=""
      >
        {spec.title}
      </h1>
      <div className="max-w-full shrink-0">
        <Indicators spec={spec} place="line" />
      </div>
    </div>
  );
}

const chip =
  "inline-flex min-h-target min-w-0 flex-wrap items-center gap-x-1.5 rounded-control border border-line bg-panel px-2.5 py-1 text-sm text-ink hover:bg-hover desk:min-h-9 desk:flex-nowrap";

// Indicators show the criteria, the plan, the final checks and the review,
// each with its count or its verdict, and each leads to its view. A record the
// inspection could not read shows its state, and leads to Read, never a zero.
export function Indicators({ spec, place }: { spec: Spec; place: "line" | "overview" }) {
  const l = useLabels();
  const { month, day } = useParams({ from: "/specs/$month/$day" });
  const lock = locks(spec);
  const id = (name: string) => `${place}-indicator-${name}`;
  if (lock.overview) {
    return (
      <button
        type="button"
        onClick={openSources}
        aria-haspopup="dialog"
        title={l.seeDiagnostics}
        className={`${chip} data-unread-spec:text-muted`}
        data-unread-spec=""
      >
        <Icon name="lock" />
        {l.notRecognized}
      </button>
    );
  }
  const { requirements, plan, review } = spec.records;
  const { summary } = spec;
  const evaluations = review.evaluations;
  const latest = evaluations[summary.latest];
  const shown = latest ?? evaluations.at(-1);
  return (
    <div
      className="grid grid-cols-2 gap-2 desk:flex desk:flex-wrap desk:items-center"
      data-indicators={place}
    >
      {requirements.state === "recognized" ? (
        !summary.plan ? (
          <Link
            to="/specs/$month/$day/read/$record"
            params={{ month, day, record: "requirements" }}
            id={id("criteria")}
            className={chip}
          >
            {l.criteria} <b>{requirements.criteria.length}</b>
          </Link>
        ) : (
          <Link
            to="/specs/$month/$day/trace"
            params={{ month, day }}
            id={id("criteria")}
            className={chip}
          >
            {l.criteria} <b>{requirements.criteria.length}</b>
          </Link>
        )
      ) : (
        <Unread record={requirements} label={l.criteria} id={id("criteria")} />
      )}
      {summary.plan ? (
        <>
          <Link
            to="/specs/$month/$day/plan"
            params={{ month, day }}
            id={id("plan")}
            className={chip}
          >
            {l.plan}{" "}
            <b>
              {fill(l.itemsMarked, { marked: summary.items.marked, total: summary.items.total })}
            </b>
          </Link>
          {summary.final.total > 0 && (
            <Link
              to="/specs/$month/$day/plan"
              params={{ month, day }}
              search={{ m: "final" }}
              id={id("final")}
              className={`${chip} col-span-2`}
            >
              {l.finalChecks}{" "}
              <b>
                {fill(l.itemsMarked, { marked: summary.final.marked, total: summary.final.total })}
              </b>
            </Link>
          )}
        </>
      ) : (
        <Unread
          record={plan.state === "recognized" ? spec.records.execution : plan}
          label={plan.state === "recognized" ? "execution.md" : l.plan}
          id={id("plan")}
        />
      )}
      {shown ? (
        <Link
          to="/specs/$month/$day/review"
          params={{ month, day }}
          search={{ rv: shown.id }}
          id={id("review")}
          className={`${chip} col-span-2`}
        >
          {l.review} <Verdict verdict={shown.verdict} ground={false} />
          <b>
            · {phaseLabel(l, shown.phase)}
            {latest && ` · ${fill(l.openCount, { n: latest.open.length })}`}
          </b>
        </Link>
      ) : (
        <Unread record={review} label={l.review} id={id("review")} wide />
      )}
    </div>
  );
}

// Unread is the indicator of a record the inspection could not read: its
// state, leading to the record in Read.
function Unread({
  record,
  label,
  id,
  wide = false,
}: {
  record: Document;
  label: string;
  id: string;
  wide?: boolean;
}) {
  const { month, day } = useParams({ from: "/specs/$month/$day" });
  return (
    <Link
      to="/specs/$month/$day/read/$record"
      params={{ month, day, record: record.kind }}
      id={id}
      className={wide ? `${chip} col-span-2` : chip}
    >
      {label} <RecordState state={record.state} ground={false} />
    </Link>
  );
}
