import {
  columnFilteringFeature,
  createFilteredRowModel,
  createPaginatedRowModel,
  createSortedRowModel,
  rowPaginationFeature,
  rowSortingFeature,
  sortFn_basic,
  tableFeatures,
  useTable,
  type ColumnDef,
} from "@tanstack/react-table";
import { useMemo } from "react";
import type { SpecRow, Summary } from "../../api.gen";
import { pageSizes, type ListSearch } from "../../navigation/search";

const features = tableFeatures({
  columnFilteringFeature,
  filteredRowModel: createFilteredRowModel(),
  rowSortingFeature,
  sortedRowModel: createSortedRowModel(),
  rowPaginationFeature,
  paginatedRowModel: createPaginatedRowModel(),
});

function normalized(text: string) {
  return text.toLowerCase().normalize("NFD").replace(/\p{M}/gu, "");
}

// marks counts the final checks too, so a plan is complete only when nothing
// is left to do.
export function marks({ items, final }: Summary) {
  return { marked: items.marked + final.marked, total: items.total + final.total };
}

function progress(summary: Summary) {
  const { marked, total } = marks(summary);
  return summary.plan && total > 0 ? marked / total : undefined;
}

export function planState({ summary, records }: SpecRow) {
  if (!summary.plan)
    return records.some((r) => r.kind === "plan" && r.state !== "absent") ? "unavailable" : "none";
  const share = progress(summary);
  if (!share) return "not-started";
  return share === 1 ? "complete" : "in-progress";
}

function matchesReview({ latest, verdict }: Summary, filter: ListSearch["review"]) {
  const approved = latest >= 0 && verdict === "approved";
  switch (filter) {
    case "approved":
      return approved;
    case "not-approved":
      return !approved;
    case "changes":
      return latest >= 0 && verdict === "changes requested";
    case "blocked":
      return latest >= 0 && verdict === "blocked";
    case "unreviewed":
      return latest < 0;
    default:
      return true;
  }
}

function columnsFor(language: string): ColumnDef<typeof features, SpecRow>[] {
  const titles = new Intl.Collator(language, { numeric: true, sensitivity: "base" });
  return [
    {
      id: "title",
      accessorKey: "title",
      sortFn: (a, b) => titles.compare(a.original.title, b.original.title),
      filterFn: ({ original }, _, terms: string[]) => {
        const text = normalized(original.id + " " + original.title);
        return terms.every((term) => text.includes(term));
      },
    },
    {
      // Dated IDs sort chronologically with the slug as a stable tie breaker.
      id: "date",
      accessorKey: "id",
      sortFn: sortFn_basic,
      filterFn: ({ original }, _, month: string) => original.id.startsWith(month),
    },
    {
      id: "milestones",
      accessorFn: ({ summary }) => (summary.plan ? summary.milestones.length : undefined),
      sortFn: sortFn_basic,
      sortUndefined: "last",
    },
    {
      id: "progress",
      accessorFn: ({ summary }) => progress(summary),
      sortFn: sortFn_basic,
      sortUndefined: "last",
      filterFn: ({ original }, _, state: string) => planState(original) === state,
    },
    {
      id: "review",
      accessorFn: ({ summary }) => (summary.latest >= 0 ? summary.verdict : undefined),
      sortFn: sortFn_basic,
      sortUndefined: "last",
      filterFn: ({ original }, _, filter: ListSearch["review"]) =>
        matchesReview(original.summary, filter),
    },
  ];
}

// Only the URL owns table state. Reading the project again can shorten the
// list, so the view corrects a page beyond the end after filtering.
export function useSpecTable(data: SpecRow[], search: ListSearch, language: string) {
  const columns = useMemo(() => columnsFor(language), [language]);
  const sort = search.sort ?? "date";
  const desc = search.dir ? search.dir === "desc" : sort === "date";
  const page = search.page ?? 1;
  const size = search.size ?? pageSizes[0];
  const state = useMemo(
    () => ({
      columnFilters: [
        {
          id: "title",
          value: search.q?.trim() ? normalized(search.q.trim()).split(/\s+/) : undefined,
        },
        { id: "date", value: search.month },
        { id: "progress", value: search.plan },
        { id: "review", value: search.review },
      ].filter(({ value }) => value !== undefined),
      sorting: [{ id: sort, desc }],
      pagination: { pageIndex: page - 1, pageSize: size },
    }),
    [search.q, search.month, search.plan, search.review, sort, desc, page, size],
  );
  const table = useTable({
    features,
    data,
    columns,
    state,
    getRowId: (spec) => spec.id,
    autoResetPageIndex: false,
  });
  const total = table.getRowCount();
  return {
    rows: table.getRowModel().rows,
    total,
    pages: Math.max(1, table.getPageCount()),
    page,
    size,
    sort,
    desc,
  };
}
