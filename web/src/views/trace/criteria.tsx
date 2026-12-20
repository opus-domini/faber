import { Link, useLocation } from "@tanstack/react-router";
import type { Criterion } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText, selectableRow } from "../../components/layout";
import { Panel } from "../../components/panel";
import { Segments, filterBar, segment } from "../../components/segments";
import { inkClass, lookOf } from "../../components/states";
import { latestResult } from "../../domain/checklist";
import { useLabels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { useReveal } from "../../navigation/place";
import type { Chosen } from "./selection";

// Criteria lists the criteria with the result the latest completed evaluation
// gave each, under the filter of those that do not pass. A filter that leaves
// the chosen criterion out leaves it unchosen.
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
  const { spec, params, search, visible, failing } = chosen;
  const fromList = useLocation({ select: (location) => location.state.fromList });
  // A criterion chosen by a link of another view or by the steps of the
  // chain, or opened by the view itself, is brought into sight beside its
  // chain.
  useReveal(current && !fromList ? `trace-ac-${current.id}` : undefined, "center", implicit);
  const all = spec.records.requirements.criteria.length;
  const choice = (filter: "failing" | undefined, label: string, n: number) => {
    const on = search.filter === filter;
    const kept =
      search.ac && (filter === undefined || failing.some((c) => c.id === search.ac))
        ? { ac: search.ac }
        : {};
    return (
      <Link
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
        {label}
        <b data-filter-count="">{n}</b>
      </Link>
    );
  };
  return (
    <Panel
      title={l.criteria}
      id="trace-criteria"
      aside={
        <Link
          to="/specs/$month/$day/trace"
          params={params}
          id="trace-show-impacts"
          search={{ group: "impacts" }}
          className="inline-flex min-h-target items-center gap-1 font-medium text-accent hover:underline desk:min-h-6"
        >
          {l.impacts} · {spec.records.requirements.impacts.length} <Icon name="chevron-right" />
        </Link>
      }
    >
      <div className={filterBar}>
        <Segments label={l.filterItems}>
          {choice(undefined, l.filterAll, all)}
          {choice("failing", l.filterFailing, failing.length)}
        </Segments>
      </div>
      {visible.length === 0 ? (
        <p className="px-4 py-3 text-sm text-muted" data-none="">
          {l.everyCriterionPasses}
        </p>
      ) : (
        <ul className="space-y-0.5 p-1.5" data-criteria="">
          {visible.map((criterion) => {
            const result = latestResult(spec, criterion.id);
            const look = lookOf(result?.status ?? "");
            return (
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
                  <span
                    className={`flex shrink-0 pt-0.5 ${inkClass[look.tone]}`}
                    data-result={result?.status ?? ""}
                  >
                    <Icon name={look.icon} />
                    {result && <span className="sr-only">{statusLabel(l, result.status)}</span>}
                  </span>
                  <code className="shrink-0 pt-0.5 text-xs font-semibold">{criterion.id}</code>
                  <span className={`min-w-0 flex-1 ${rowText}`} data-written="">
                    <Inline text={criterion.text} />
                  </span>
                  <span className="self-center text-muted desk:hidden">
                    <Icon name="chevron-right" />
                  </span>
                </Link>
              </li>
            );
          })}
        </ul>
      )}
    </Panel>
  );
}
