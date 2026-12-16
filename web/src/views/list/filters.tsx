import { useNavigate } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Icon, type IconName } from "../../components/icons";
import { useLabels, type Labels } from "../../i18n/labels";
import { listSearch, specColumns, type ListSearch, type SpecColumn } from "../../navigation/search";

export const columnLabels = {
  title: "title",
  date: "date",
  milestones: "milestones",
  progress: "planProgress",
  review: "latestReview",
} as const satisfies Record<SpecColumn, keyof Labels>;

function Filter({
  field,
  icon,
  label,
  value,
  onChange,
  children,
}: {
  field: "month" | "plan" | "review" | "sort";
  icon?: IconName;
  label: string;
  value: string;
  onChange: (value: string) => void;
  children: ReactNode;
}) {
  return (
    <label className="relative flex min-w-0 items-center text-sm">
      {icon && (
        <span className="pointer-events-none absolute left-3 hidden text-muted trio:flex">
          <Icon name={icon} />
        </span>
      )}
      <select
        id={`filter-${field}`}
        aria-label={label}
        className={`min-h-target w-full min-w-0 cursor-pointer appearance-none truncate rounded-control border pr-8 pl-3 font-medium hover:bg-hover desk:field-sizing-content desk:w-auto ${icon ? "trio:pl-9" : ""} ${value && icon ? "border-accent bg-selected text-accent" : "border-line bg-panel"}`}
        value={value}
        onChange={(e) => onChange(e.currentTarget.value)}
      >
        {children}
      </select>
      <span className="pointer-events-none absolute right-2.5 text-muted">
        <Icon name="chevron-down" />
      </span>
    </label>
  );
}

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
      <Filter
        field="month"
        icon="calendar"
        label={l.specDate}
        value={search.month ?? ""}
        onChange={(value) => change("month", value)}
      >
        <option value="">{l.allMonths}</option>
        {months.map((month) => (
          <option key={month} value={month} data-written="">
            {monthFormat.format(new Date(month + "-01"))}
          </option>
        ))}
      </Filter>
      <Filter
        field="plan"
        icon="list-checks"
        label={l.planProgress}
        value={search.plan ?? ""}
        onChange={(value) => change("plan", value)}
      >
        <option value="">{l.allProgress}</option>
        <option value="none">{l.planMissing}</option>
        <option value="not-started">{l.planUnstarted}</option>
        <option value="in-progress">{l.planStarted}</option>
        <option value="complete">{l.planComplete}</option>
      </Filter>
      <Filter
        field="review"
        icon="clipboard-check"
        label={l.latestReview}
        value={search.review ?? ""}
        onChange={(value) => change("review", value)}
      >
        <option value="">{l.allReviews}</option>
        <option value="approved">{l.reviewApproved}</option>
        <option value="not-approved">{l.reviewNotApproved}</option>
        <option value="changes">{l.reviewChanges}</option>
        <option value="blocked">{l.reviewBlocked}</option>
        <option value="pending">{l.reviewWaiting}</option>
        <option value="unreviewed">{l.reviewMissing}</option>
      </Filter>
      <div className="flex min-w-0 gap-1 desk:hidden">
        <Filter
          field="sort"
          label={l.sortSpecs}
          value={sort}
          onChange={(value) => change("sort", value)}
        >
          {specColumns.map((column) => (
            <option key={column} value={column}>
              {l[columnLabels[column]]}
            </option>
          ))}
        </Filter>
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
