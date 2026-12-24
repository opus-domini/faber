import { Link } from "@tanstack/react-router";
import { Fragment } from "react";
import type { Criterion, Spec } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Segments, segment } from "../../components/segments";
import { chainOf, criteriaShown, runsAcross, type CriteriaFilter } from "../../domain/chain";
import { uncoveredRules } from "../../domain/links";
import { fill, useLabels } from "../../i18n/labels";
import { ResultIcon, StateIcon } from "../../spec/marks";
import { Linked } from "./kinds";
import { Row, Rows } from "./parts";
import type { Chosen } from "./selection";

// Criteria lists the criteria with where each one stands, under the filters of
// those that do not pass and those whose result changed, and names the rules
// that no criterion covers. A filter that leaves the chosen criterion out
// leaves it unchosen.
export function Criteria({
  chosen,
  current,
  implicit,
}: {
  chosen: Chosen;
  current: Criterion | undefined;
  implicit: boolean;
}) {
  const l = useLabels();
  const { spec, params, search, visible, filters } = chosen;
  const words = { failing: l.filterFailing, changed: l.filterChanged };
  const uncovered = uncoveredRules(spec);
  const choice = (filter: CriteriaFilter | undefined) => {
    const on = search.filter === filter;
    const rows = criteriaShown(spec, filter);
    const kept = search.ac && rows.some((c) => c.id === search.ac) ? { ac: search.ac } : {};
    return (
      <Link
        key={filter ?? "all"}
        to="/specs/$month/$day/trace"
        params={params}
        search={{ ...kept, ...(filter ? { filter } : {}) }}
        resetScroll={false}
        id={`trace-filter-${filter ?? "all"}`}
        activeOptions={{ exact: true }}
        aria-current={on ? "true" : undefined}
        className={segment}
        data-chosen={on ? "" : undefined}
        data-filter={filter ?? "all"}
      >
        {filter ? words[filter] : l.filterAll}
        <b data-filter-count="">{rows.length}</b>
      </Link>
    );
  };
  return (
    <>
      <Linked
        spec={spec}
        kind="criteria"
        filter={
          filters.length > 0 && (
            <Segments label={l.filterItems}>{[undefined, ...filters].map(choice)}</Segments>
          )
        }
      >
        {uncovered.length > 0 && (
          <p className="flex flex-wrap items-baseline gap-x-2" data-uncovered="">
            <span className="text-ink">{l.rulesUncovered}</span>
            {uncovered.map((id) => (
              <Link
                key={id}
                to="/specs/$month/$day/read/$record"
                params={{ ...params, record: "requirements" }}
                search={{ line: spec.records.requirements.rules[id]!.line }}
                id={`trace-uncovered-${id}`}
                className="inline-flex min-h-target min-w-target items-center font-mono text-xs text-accent hover:underline desk:min-h-0 desk:min-w-0"
                translate="no"
              >
                {id}
              </Link>
            ))}
          </p>
        )}
      </Linked>
      {visible.length === 0 ? (
        <p className="px-4 py-3 text-sm text-muted" data-none="">
          {search.filter === "changed" ? l.noResultChanged : l.everyCriterionPasses}
        </p>
      ) : (
        <Rows opened={current && `trace-ac-${current.id}`} implicit={implicit}>
          {visible.map((criterion) => (
            <Row
              key={criterion.id}
              id={criterion.id}
              dom={`trace-ac-${criterion.id}`}
              search={{ ac: criterion.id, ...(search.filter ? { filter: search.filter } : {}) }}
              chosenAs={criterion === current ? (implicit ? "first" : "") : undefined}
              mark={<Standing spec={spec} id={criterion.id} />}
              data-criterion={criterion.id}
            >
              <span data-written="">
                <Inline text={criterion.text} />
              </span>
            </Row>
          ))}
        </Rows>
      )}
    </>
  );
}

// Standing is where a criterion stands in its row: the result of the latest
// evaluation, after the ones it changed from. Until an evaluation judges it,
// how many of its validations are marked.
function Standing({ spec, id }: { spec: Spec; id: string }) {
  const l = useLabels();
  const runs = runsAcross(spec, id);
  if (spec.records.review.evaluations.length > 0) {
    return (
      <span className="flex h-5 items-center gap-0.5">
        {runs.map(({ word, from, to }, i) => (
          <Fragment key={from}>
            {i > 0 && (
              <span className="flex text-muted [&>svg]:size-3">
                <Icon name="chevron-right" />
              </span>
            )}
            <ResultIcon
              evaluation={from === to ? from : fill(l.idRange, { first: from, last: to })}
              word={word}
            />
          </Fragment>
        ))}
        {runs.length === 0 && (
          <ResultIcon evaluation={spec.records.review.evaluations.at(-1)!.id} word={undefined} />
        )}
      </span>
    );
  }
  const { checks } = chainOf(spec, id);
  const marked = checks.filter(({ item }) => item.checked).length;
  const whole = checks.length > 0 && marked === checks.length;
  return (
    <span
      className="flex h-5 items-center gap-1.5 text-xs whitespace-nowrap text-muted [&>[data-state]>svg]:size-3.5"
      data-checks=""
    >
      <StateIcon state={whole ? "marked" : "open"} />
      <span className={whole ? "" : "font-semibold text-ink"}>
        {checks.length > 0 ? fill(l.itemsMarked, { marked, total: checks.length }) : l.noValidation}
      </span>
    </span>
  );
}
