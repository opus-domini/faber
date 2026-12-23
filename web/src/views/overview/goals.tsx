import { Link } from "@tanstack/react-router";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { Panel } from "../../components/panel";
import { linkedBy } from "../../domain/attention";
import { locks } from "../../domain/facts";
import { count, useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { ExitLabel, exitLink } from "../../spec/exit";
import { DeclarationPill } from "../../spec/marks";
import { overviewRow } from "./rows";

// Goals gives a row to each goal of the requirements, with the rules that
// support it. A row leads to the trace of its goal, or to the goal in Read
// while Trace is locked. What the work leaves out is one link to the record.
export function Goals() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { scope } = spec.records.requirements;
  const goals = scope.filter((item) => item.id.startsWith("G-"));
  const left = scope.filter((item) => item.id.startsWith("NG-"));
  const read = { to: "/specs/$month/$day/read/$record", record: "requirements" } as const;
  const traced = !locks(spec).trace;
  if (goals.length === 0) return null;
  return (
    <Panel
      title={l.goalsTitle}
      id="overview-goals"
      aside={
        left[0] && (
          <Link
            to={read.to}
            params={{ ...params, record: read.record }}
            search={{ line: left[0].line }}
            id="overview-out-of-scope"
            className={exitLink}
          >
            <ExitLabel>
              {l.familyNG} · {left.length}
            </ExitLabel>
          </Link>
        )
      }
    >
      <ul className="@container divide-y divide-line">
        {goals.map((goal) => {
          const rules = linkedBy(spec, goal.id, "Supported by").length;
          const props = {
            id: `overview-goal-${goal.id}`,
            className: `${overviewRow} px-4 @max-2xl:flex-wrap`,
            "data-scope-item": goal.id,
          };
          const cells = (
            <>
              <span className="w-14 shrink-0">
                <DeclarationPill id={goal.id} size="sm" />
              </span>
              <span
                className={`caps-middle min-w-0 flex-1 text-base @max-2xl:order-last @max-2xl:basis-full ${rowText}`}
                data-written=""
              >
                <Inline text={goal.text} />
              </span>
              <span className="caps-middle shrink-0 text-muted @max-2xl:ml-auto">
                {rules === 0 ? l.noRuleSupports : count(l, "rules", rules)}
              </span>
            </>
          );
          return (
            <li key={goal.id}>
              {traced ? (
                <Link
                  {...props}
                  to="/specs/$month/$day/trace"
                  params={params}
                  search={{ goal: goal.id }}
                >
                  {cells}
                </Link>
              ) : (
                <Link
                  {...props}
                  to={read.to}
                  params={{ ...params, record: read.record }}
                  search={{ line: goal.line }}
                >
                  {cells}
                </Link>
              )}
            </li>
          );
        })}
      </ul>
    </Panel>
  );
}
