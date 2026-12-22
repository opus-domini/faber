import { Link } from "@tanstack/react-router";
import { Panel } from "../../components/panel";
import { count, fill, useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { Verdict } from "../../spec/marks";
import { strip, stripCell } from "./rows";

// More evaluations than this fold the earlier ones into their count, so the
// strip keeps columns that hold a verdict in one line.
const columns = 6;

const row =
  "@2xl:@max-7xl:col-span-full @2xl:@max-7xl:grid @2xl:@max-7xl:grid-cols-subgrid @2xl:@max-7xl:gap-x-4";

// Evaluations lists the evaluations of the work from the latest, which can be
// under way, to the first: the verdict of each, the criteria that passed and the
// findings it left open. A single evaluation is the one the Overview starts with.
export function Evaluations() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { evaluations } = spec.records.review;
  if (evaluations.length < 2) return null;
  const earlier = evaluations.length > columns ? evaluations.length - columns + 1 : 0;
  const review = { to: "/specs/$month/$day/review", params } as const;
  return (
    <Panel title={l.evaluations} id="overview-evaluations">
      <div className="@container">
        <ol
          className={`${strip} @2xl:@max-7xl:grid-cols-[auto_auto_auto_minmax(0,1fr)_auto] @2xl:@max-7xl:gap-x-4`}
        >
          {evaluations
            .slice(earlier)
            .toReversed()
            .map((evaluation, i) => {
              const { results, open, complete } = evaluation;
              const passing = results.filter((result) => result.status === "PASS").length;
              const fact = "order-last text-muted @2xl:@max-7xl:order-none @7xl:basis-full";
              return (
                <li key={evaluation.line} className={`min-w-0 ${row}`}>
                  <Link
                    {...review}
                    search={{ rv: evaluation.id }}
                    id={`overview-evaluation-${evaluation.line}`}
                    className={`${stripCell} ${row}`}
                    data-evaluation={evaluations.length - i}
                  >
                    <code className="flex-1 font-semibold" translate="no">
                      {evaluation.id}
                    </code>
                    <span className="order-last basis-full @2xl:@max-7xl:order-none">
                      <Verdict verdict={evaluation.verdict} ground={false} />
                    </span>
                    <span className={fact}>
                      {complete &&
                        results.length > 0 &&
                        fill(count(l, "criteriaPass", passing), { total: results.length })}
                    </span>
                    <span className={fact}>
                      {complete && count(l, "openFindings", open.length)}
                    </span>
                    <span className="text-right text-muted">
                      {/^\d/.test(evaluation.date) ? evaluation.date : l.unrecorded}
                    </span>
                  </Link>
                </li>
              );
            })}
          {earlier > 0 && (
            <li className={`min-w-0 ${row}`}>
              <Link
                {...review}
                search={{ rv: evaluations[earlier - 1]!.id }}
                id="overview-earlier-evaluations"
                className={`${stripCell} @2xl:@max-7xl:col-span-full`}
                data-earlier={earlier}
              >
                <span className="basis-full @2xl:@max-7xl:basis-auto">
                  {count(l, "earlierEvaluations", earlier)}
                </span>
                <code className="text-muted" translate="no">
                  {earlier === 1
                    ? evaluations[0]!.id
                    : fill(l.idRange, {
                        first: evaluations[0]!.id,
                        last: evaluations[earlier - 1]!.id,
                      })}
                </code>
              </Link>
            </li>
          )}
        </ol>
      </div>
    </Panel>
  );
}
