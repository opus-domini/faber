import { Link } from "@tanstack/react-router";
import { counted, locks, recordKinds, type Counted, type RecordKind } from "../../domain/facts";
import { count, useLabels, type Labels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { RecordState } from "../../spec/marks";

const names: Record<RecordKind, keyof Labels> = {
  requirements: "requirementsRecord",
  research: "researchRecord",
  plan: "plan",
  execution: "executionRecord",
  review: "review",
};

// The view that holds the work of a record. Read shows the others, and any
// record whose view is locked.
const viewOf = { plan: "plan", execution: "evidence", review: "review" } as const;

const countKeys: (keyof Counted)[] = [
  "criteria",
  "milestones",
  "items",
  "entries",
  "evaluations",
  "findings",
];

// Between a phone and the strip, each record is a row on the columns of the list.
const row =
  "@lg:@max-7xl:col-span-full @lg:@max-7xl:grid @lg:@max-7xl:grid-cols-subgrid @lg:@max-7xl:gap-x-6";

const cell =
  "flex h-full min-h-target flex-wrap content-start items-baseline gap-x-3 gap-y-1 px-4 py-3 text-sm text-ink hover:bg-hover";

// Records lists the records of the spec in the order the work goes through
// them. Every record has the same shape, its name, its file and one line of
// what the inspection counted in it, so neither the number of records nor the
// size of one changes the others: a strip of equal columns where it fits, and
// a list under that. The verdicts and the days are in the history.
export function Records() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const lock = locks(spec);
  const present = recordKinds.filter((kind) => spec.records[kind].state !== "absent");
  return (
    <nav aria-label={l.records} data-panel="overview-records" className="@container">
      <ul className="grid divide-line overflow-clip rounded-panel border border-line bg-panel @max-7xl:divide-y @lg:@max-7xl:grid-cols-[auto_minmax(0,1fr)_auto] @lg:@max-7xl:gap-x-6 @7xl:auto-cols-fr @7xl:grid-flow-col @7xl:divide-x">
        {present.map((kind) => {
          const view = kind in viewOf ? viewOf[kind as keyof typeof viewOf] : undefined;
          const props = {
            id: `overview-record-${kind}`,
            className: `${cell} ${row}`,
            "data-overview-record": kind,
          };
          return (
            <li key={kind} className={`min-w-0 ${row}`}>
              {view && !lock[view] ? (
                <Link {...props} to={`/specs/$month/$day/${view}`} params={params}>
                  <Facts kind={kind} />
                </Link>
              ) : (
                <Link
                  {...props}
                  to="/specs/$month/$day/read/$record"
                  params={{ ...params, record: kind }}
                >
                  <Facts kind={kind} />
                </Link>
              )}
            </li>
          );
        })}
      </ul>
    </nav>
  );
}

function Facts({ kind }: { kind: RecordKind }) {
  const { data: spec } = useSpec();
  const l = useLabels();
  const record = spec.records[kind];
  const what = counted(record);
  const facts = countKeys
    .filter((key) => what[key] !== undefined)
    .map((key) => count(l, key, what[key]!));
  if (kind === "requirements" && record.state === "recognized") {
    facts.unshift(count(l, "rules", Object.keys(record.rules).length));
  }
  if (kind === "research") facts.push(count(l, "lines", record.lines));
  return (
    <>
      <b className="flex-1">{l[names[kind]]}</b>
      <span className="order-last flex basis-full flex-wrap items-baseline gap-x-3 text-muted @lg:@max-7xl:order-none">
        {record.state !== "recognized" && <RecordState state={record.state} ground={false} />}
        {facts.length > 0 && <span data-counted="">{facts.join(" · ")}</span>}
      </span>
      <code className="text-right text-xs text-muted" translate="no">
        {kind}.md
      </code>
    </>
  );
}
