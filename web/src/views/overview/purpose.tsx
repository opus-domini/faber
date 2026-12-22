import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { ScopeItem } from "../../api.gen";
import { Inline } from "../../components/inline";
import { Heading, Panel } from "../../components/panel";
import { linkedBy } from "../../domain/attention";
import { locks } from "../../domain/facts";
import { count, useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { ExitLabel, exitLink } from "../../spec/exit";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill } from "../../spec/marks";
import { RecordContent } from "../../spec/record-content";

// Purpose is what the requirements say the work is for: the first paragraph
// of their summary, the goals and what they leave out, as the record writes
// them.
export function Purpose() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { scope } = spec.records.requirements;
  const goals = scope.filter((item) => item.id.startsWith("G-"));
  const left = scope.filter((item) => item.id.startsWith("NG-"));
  if (spec.purpose.line === 0 && scope.length === 0) {
    return null;
  }
  return (
    <Panel
      title={l.purpose}
      id="overview-purpose"
      aside={
        spec.purpose.line > 0 && (
          <LineLink
            params={params}
            record="requirements"
            line={spec.purpose.line}
            id="overview-purpose-line"
            data={{ "data-purpose-line": spec.purpose.line }}
          />
        )
      }
    >
      <div className="space-y-5 px-4 py-4">
        {spec.purpose.line > 0 && <RecordContent content={spec.purpose} data-written="" />}
        {goals.length > 0 && (
          <Scope title={l.goalsTitle} items={goals}>
            {(goal) => {
              const rules = linkedBy(spec, goal.id, "Supported by").length;
              return (
                <span className="flex flex-wrap items-center gap-x-3 text-sm text-muted">
                  {rules === 0 ? l.noRuleSupports : count(l, "rulesSupport", rules)}
                  {!locks(spec).trace && (
                    <Link
                      to="/specs/$month/$day/trace"
                      params={params}
                      search={{ goal: goal.id }}
                      id={`overview-goal-${goal.id}`}
                      className={exitLink}
                    >
                      <ExitLabel id={goal.id}>{l.trace}</ExitLabel>
                    </Link>
                  )}
                </span>
              );
            }}
          </Scope>
        )}
        {left.length > 0 && <Scope title={l.leavesOut} items={left} />}
        <Link
          to="/specs/$month/$day/read/$record"
          params={{ ...params, record: "requirements" }}
          id="overview-read-requirements"
          className={exitLink}
        >
          <ExitLabel>{l.readTheRequirements}</ExitLabel>
        </Link>
      </div>
    </Panel>
  );
}

function Scope({
  title,
  items,
  children,
}: {
  title: string;
  items: ScopeItem[];
  children?: (item: ScopeItem) => ReactNode;
}) {
  const { params } = useSpec();
  return (
    <section>
      <Heading title={title} aside={items.length} />
      <ul className="mt-1 divide-y divide-line">
        {items.map((item) => (
          <li
            key={item.id}
            className="grid grid-cols-[4rem_minmax(0,1fr)] gap-x-3 py-2.5"
            data-scope-item={item.id}
          >
            <Link
              to="/specs/$month/$day/read/$record"
              params={{ ...params, record: "requirements" }}
              search={{ line: item.line }}
              id={`overview-scope-${item.id}`}
              className="flex min-h-target items-start rounded-control desk:min-h-0 hover:[&_code]:underline"
            >
              <DeclarationPill id={item.id} size="sm" />
            </Link>
            <div className="min-w-0 space-y-0.5">
              <p className="break-words" data-written="">
                <Inline text={item.text} />
              </p>
              {children?.(item)}
            </div>
          </li>
        ))}
      </ul>
    </section>
  );
}
