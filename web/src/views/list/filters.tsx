import { useNavigate } from "@tanstack/react-router";
import { Icon } from "../../components/icons";
import { Select } from "../../components/select";
import { useLabels, type Labels } from "../../i18n/labels";
import { listSearch, specColumns, type ListSearch, type SpecColumn } from "../../navigation/search";

export const columnLabels = {
  title: "title",
  date: "date",
  milestones: "milestones",
  progress: "planProgress",
  review: "latestReview",
} as const satisfies Record<SpecColumn, keyof Labels>;

export function Filters({
  search,
  months,
  monthFormat,
}: {
  search: ListSearch;
  months: string[];
  monthFormat: Intl.DateTimeFormat;
}) {
  const l = useLabels();
  const navigate = useNavigate({ from: "/" });
  // A second filter can change before the preceding navigation renders.
  const change = (name: keyof ListSearch, value: string) =>
    void navigate({
      search: (previous) =>
        listSearch({
          ...previous,
          dir: name === "sort" ? undefined : previous.dir,
          [name]: value,
          page: 1,
        }),
      replace: name === "q",
      resetScroll: false,
    });
  const sort = search.sort ?? "date";
  const direction = search.dir ?? (sort === "date" ? "desc" : "asc");
  return (
    <div className="grid grid-cols-2 gap-2 desk:flex desk:gap-3">
      <label className="relative col-span-full flex min-w-0 items-center desk:flex-1">
        <span className="pointer-events-none absolute left-3 text-muted">
          <Icon name="search" />
        </span>
        <input
          id="search-specs"
          type="search"
          value={search.q ?? ""}
          onChange={(e) => change("q", e.currentTarget.value)}
          placeholder={l.searchSpecs}
          aria-label={l.searchSpecs}
          className="min-h-target w-full rounded-control border border-line bg-panel pr-3 pl-10 text-sm placeholder:text-muted"
        />
      </label>
      <Select
        id="filter-month"
        icon="calendar"
        label={l.specDate}
        value={search.month ?? ""}
        highlighted={!!search.month}
        onChange={(value) => change("month", value)}
        options={[
          { value: "", label: l.allMonths },
          ...months.map((month) => ({
            value: month,
            label: monthFormat.format(new Date(month + "-01")),
            written: true,
          })),
        ]}
      />
      <Select
        id="filter-plan"
        icon="list-checks"
        label={l.planProgress}
        value={search.plan ?? ""}
        highlighted={!!search.plan}
        onChange={(value) => change("plan", value)}
        options={[
          { value: "", label: l.allProgress },
          { value: "none", label: l.planMissing },
          { value: "unavailable", label: l.planUnavailable },
          { value: "not-started", label: l.planUnstarted },
          { value: "in-progress", label: l.planStarted },
          { value: "complete", label: l.planComplete },
        ]}
      />
      <Select
        id="filter-review"
        icon="clipboard-check"
        label={l.latestReview}
        value={search.review ?? ""}
        highlighted={!!search.review}
        onChange={(value) => change("review", value)}
        options={[
          { value: "", label: l.allReviews },
          { value: "approved", label: l.reviewApproved },
          { value: "not-approved", label: l.reviewNotApproved },
          { value: "changes", label: l.reviewChanges },
          { value: "blocked", label: l.reviewBlocked },
          { value: "pending", label: l.reviewWaiting },
          { value: "unreviewed", label: l.reviewMissing },
        ]}
      />
      <div className="flex min-w-0 gap-1 desk:hidden">
        <Select
          id="filter-sort"
          className="flex-1"
          label={l.sortSpecs}
          value={sort}
          onChange={(value) => change("sort", value)}
          options={specColumns.map((column) => ({ value: column, label: l[columnLabels[column]] }))}
        />
        <button
          className="flex size-target shrink-0 items-center justify-center rounded-control border border-line bg-panel text-accent"
          aria-label={direction === "asc" ? l.descending : l.ascending}
          onClick={() => change("dir", direction === "asc" ? "desc" : "asc")}
        >
          <Icon name={direction === "asc" ? "arrow-up" : "arrow-down"} />
        </button>
      </div>
    </div>
  );
}
