import { Link, useLocation } from "@tanstack/react-router";
import type { Criterion } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText, selectableRow } from "../../components/layout";
import { Panel } from "../../components/panel";
import { Segments, filterBar, segment } from "../../components/segments";
import { criteriaShown, resultsAcross, type CriteriaFilter } from "../../domain/chain";
import { fill, useLabels } from "../../i18n/labels";
import { useReveal } from "../../navigation/place";
import { ResultIcon } from "../../spec/marks";
import type { Chosen } from "./selection";

// Criteria lists the criteria with one mark for the result of each completed
// evaluation, under the filters of those that do not pass and those whose
// result changed. A filter that leaves the chosen criterion out leaves it
// unchosen.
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
  const fromList = useLocation({ select: (location) => location.state.fromList });
  // A criterion chosen by a link of another view or by the steps of the
  // chain, or opened by the view itself, is brought into sight beside its
  // chain.
  useReveal(current && !fromList ? `trace-ac-${current.id}` : undefined, "center", implicit);
  const words = { failing: l.filterFailing, changed: l.filterChanged };
  const first = visible[0] && resultsAcross(spec, visible[0].id);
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
    <Panel title={l.criteria} id="trace-criteria">
      <div className={filterBar}>
        <Segments label={l.filterItems}>{[undefined, ...filters].map(choice)}</Segments>
        {first && first.length > 1 && (
          <p className="text-xs text-muted" data-marks-note="">
            {fill(l.markPerEvaluation, { id: first[0]!.evaluation })}
          </p>
        )}
      </div>
      {visible.length === 0 ? (
        <p className="px-4 py-3 text-sm text-muted" data-none="">
          {search.filter === "changed" ? l.noResultChanged : l.everyCriterionPasses}
        </p>
      ) : (
        <ul className="space-y-0.5 p-1.5" data-criteria="">
          {visible.map((criterion) => (
            <li key={criterion.id}>
              <Link
                to="/specs/$month/$day/trace"
                params={params}
                search={{ ac: criterion.id, ...(search.filter ? { filter: search.filter } : {}) }}
                state={{ fromList: true }}
                resetScroll={false}
                id={`trace-ac-${criterion.id}`}
                className={selectableRow}
                data-chosen={criterion === current ? (implicit ? "first" : "") : undefined}
                data-criterion={criterion.id}
              >
                <span className="min-w-0 flex-1">
                  <span className="flex flex-wrap items-center justify-between gap-x-3">
                    <code className="text-xs font-semibold" translate="no">
                      {criterion.id}
                    </code>
                    <span className="flex gap-1" data-marks="">
                      {resultsAcross(spec, criterion.id).map(({ evaluation, status }) => (
                        <ResultIcon key={evaluation} evaluation={evaluation} status={status} />
                      ))}
                    </span>
                  </span>
                  <span className={rowText} data-written="">
                    <Inline text={criterion.text} />
                  </span>
                </span>
                <span className="self-center text-muted desk:hidden">
                  <Icon name="chevron-right" />
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </Panel>
  );
}
