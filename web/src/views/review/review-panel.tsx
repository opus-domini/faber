import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { HeadTabLabel, HeadTabs, headTab } from "../../components/head-tabs";
import { useLabels } from "../../i18n/labels";
import type { Chosen } from "./selection";

type List = "evaluations" | "findings";

// ReviewPanel is the list of the Review, and its head chooses what it lists: the
// evaluations, or what all of them found. The head stays drawn and in its place,
// so the choice that was pressed keeps the focus. A review without a finding has
// nothing to choose.
export function ReviewPanel({
  chosen,
  list,
  children,
}: {
  chosen: Chosen;
  list: List;
  children: ReactNode;
}) {
  const l = useLabels();
  const { params, evaluations, rows } = chosen;
  const names = { evaluations: l.evaluations, findings: l.findingsTitle };
  const choice = (each: List, n: number) => (
    <li key={each}>
      <Link
        to="/specs/$month/$day/review"
        params={params}
        search={each === "findings" ? { group: each } : {}}
        state={{ fromList: true }}
        resetScroll={false}
        id={`review-show-${each}`}
        activeOptions={{ exact: true, includeSearch: true }}
        aria-current={each === list ? "true" : undefined}
        className={headTab(each === list, 2)}
      >
        <HeadTabLabel name={names[each]} n={n} current={each === list} />
      </Link>
    </li>
  );
  return (
    <section
      className="@container overflow-clip rounded-panel border border-line bg-panel"
      aria-labelledby="review-list"
      data-panel="review-list"
    >
      <h3 id="review-list" className="sr-only">
        {names[list]}
      </h3>
      {rows.length > 0 && (
        <HeadTabs label={l.whatToReview} data="review">
          {choice("evaluations", evaluations.length)}
          {choice("findings", rows.length)}
        </HeadTabs>
      )}
      {children}
    </section>
  );
}
