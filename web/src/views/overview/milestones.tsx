import { Link } from "@tanstack/react-router";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { subgridRow } from "../../components/layout";
import { Meter } from "../../components/meter";
import { Panel } from "../../components/panel";
import { count, fill, useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { ReopenedChip } from "../../spec/marks";
import { overviewRow } from "./rows";

function Progress({ marked, total }: { marked: number; total: number }) {
  const l = useLabels();
  return (
    <>
      <Meter className="hidden w-20 desk:block" marked={marked} total={total} />
      <span className="shrink-0 text-right text-sm whitespace-nowrap tabular-nums">
        {fill(l.itemsMarked, { marked, total })}
        {total > marked && (
          <span className="block text-xs text-muted">
            {fill(l.openCount, { n: total - marked })}
          </span>
        )}
      </span>
    </>
  );
}

// The columns of the milestones on a desk: the ID, the title, the meter and
// the count. Each row lays its cells on them, so every title starts at one x
// and has the same room.
const milestoneColumns = "desk:grid desk:grid-cols-[auto_minmax(0,1fr)_auto_auto] desk:gap-x-3";

// Milestones gives each milestone its marked and open items and how many times
// it was reopened, and the final checks apart.
export function Milestones() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { summary } = spec;
  const titles = new Map(spec.records.plan.milestones.map((m) => [m.id, m.text]));
  return (
    <Panel
      title={l.milestones}
      id="overview-milestones"
      aside={fill(count(l, "itemsMarkedOf", summary.items.total), {
        marked: summary.items.marked,
      })}
    >
      <ul className={`divide-y divide-line ${milestoneColumns}`}>
        {summary.milestones.map((m) => (
          <li key={m.id} className={subgridRow}>
            <Link
              to="/specs/$month/$day/plan"
              params={params}
              search={{ m: m.id }}
              id={`overview-milestone-${m.id}`}
              className={`${overviewRow} ${subgridRow}`}
              data-milestone={m.id}
            >
              <code className="shrink-0 text-sm text-accent">{m.id}</code>
              <span className="min-w-0 flex-1">
                <span className="block font-medium break-words" data-written="">
                  <Inline text={titles.get(m.id) ?? ""} />
                </span>
                {m.reopenings > 0 && (
                  <span className="mt-1 block">
                    <ReopenedChip n={m.reopenings} />
                  </span>
                )}
              </span>
              <Progress marked={m.marked} total={m.total} />
            </Link>
          </li>
        ))}
        {summary.final.total > 0 && (
          <li className={subgridRow}>
            <Link
              to="/specs/$month/$day/plan"
              params={params}
              search={{ m: "final" }}
              id="overview-final"
              className={`${overviewRow} ${subgridRow} bg-muted-ground/60`}
              data-final=""
            >
              <span className="flex shrink-0 text-muted">
                <Icon name="list-checks" />
              </span>
              <span className="min-w-0 flex-1 font-medium">{l.finalChecks}</span>
              <Progress marked={summary.final.marked} total={summary.final.total} />
            </Link>
          </li>
        )}
      </ul>
    </Panel>
  );
}
