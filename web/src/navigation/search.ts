// The query of each view: what the address chooses and filters. A value of
// the wrong shape is left out, as if the address did not name it.

function positiveInteger(value: unknown): number | undefined {
  const n = typeof value === "number" ? value : typeof value === "string" ? Number(value) : NaN;
  return Number.isSafeInteger(n) && n > 0 ? n : undefined;
}

function word(value: unknown): string | undefined {
  return typeof value === "string" && value !== "" ? value : undefined;
}

function oneOf<T extends string>(value: unknown, choices: readonly T[]): T | undefined {
  return choices.find((choice) => choice === value);
}

// kept drops the names the address did not give a value.
function kept<T extends object>(search: { [K in keyof T]: T[K] | undefined }): T {
  return Object.fromEntries(Object.entries(search).filter(([, value]) => value !== undefined)) as T;
}

export interface ReadSearch {
  line?: number;
  source?: true;
}

export function readSearch(search: Record<string, unknown>): ReadSearch {
  const source = search.source === true || search.source === 1 || search.source === "1";
  return kept<ReadSearch>({
    line: positiveInteger(search.line),
    source: source ? true : undefined,
  });
}

export interface PlanSearch {
  m?: string;
  item?: string;
  filter?: "open" | "reopened";
}

// planAt writes the query of a choice in the Plan, without the names it gives
// no value.
export function planAt(search: {
  [K in keyof PlanSearch]-?: PlanSearch[K] | undefined;
}): PlanSearch {
  return kept<PlanSearch>(search);
}

export function planSearch(search: Record<string, unknown>): PlanSearch {
  return kept<PlanSearch>({
    m: word(search.m),
    item: word(search.item),
    filter: oneOf(search.filter, ["open", "reopened"] as const),
  });
}

export interface TraceSearch {
  ac?: string;
  filter?: "failing";
}

export function traceSearch(search: Record<string, unknown>): TraceSearch {
  return kept<TraceSearch>({
    ac: word(search.ac),
    filter: oneOf(search.filter, ["failing"] as const),
  });
}

// A filter of the evidence may choose the empty value: an entry outside the
// form faber plan record writes has no phase and no action.
export interface EvidenceSearch {
  entry?: number;
  phase?: string;
  action?: string;
}

function choice(value: unknown): string | undefined {
  return typeof value === "string" ? value : undefined;
}

// evidenceAt writes the query of a choice in the Evidence, without the names
// it gives no value.
export function evidenceAt(search: {
  [K in keyof EvidenceSearch]-?: EvidenceSearch[K] | undefined;
}): EvidenceSearch {
  return kept<EvidenceSearch>(search);
}

export function evidenceSearch(search: Record<string, unknown>): EvidenceSearch {
  return kept<EvidenceSearch>({
    entry: positiveInteger(search.entry),
    phase: choice(search.phase),
    action: choice(search.action),
  });
}

export interface ReviewSearch {
  rv?: number;
  finding?: string;
}

export function reviewSearch(search: Record<string, unknown>): ReviewSearch {
  return kept<ReviewSearch>({ rv: positiveInteger(search.rv), finding: word(search.finding) });
}

export const specColumns = ["title", "date", "milestones", "progress", "review"] as const;
export type SpecColumn = (typeof specColumns)[number];
export const pageSizes = [10, 25, 50] as const;
const plans = ["none", "not-started", "in-progress", "complete"] as const;
const reviews = [
  "approved",
  "not-approved",
  "changes",
  "blocked",
  "pending",
  "unreviewed",
] as const;

export interface ListSearch {
  q?: string;
  month?: string;
  plan?: (typeof plans)[number];
  review?: (typeof reviews)[number];
  sort?: SpecColumn;
  dir?: "asc" | "desc";
  page?: number;
  size?: (typeof pageSizes)[number];
}

// Dates sort newest first. Other columns start in ascending order.
export function listSearch(search: Record<string, unknown>): ListSearch {
  const sort = oneOf(search.sort, specColumns) ?? "date";
  const month = word(search.month);
  const page = positiveInteger(search.page);
  const requestedSize = positiveInteger(search.size);
  const size = pageSizes.find((n) => n === requestedSize);
  const dir = oneOf(search.dir, ["asc", "desc"] as const);
  return kept<ListSearch>({
    q: word(search.q),
    month: month && /^\d{4}-(0[1-9]|1[0-2])$/.test(month) ? month : undefined,
    plan: oneOf(search.plan, plans),
    review: oneOf(search.review, reviews),
    sort: sort === "date" ? undefined : sort,
    dir: dir === (sort === "date" ? "desc" : "asc") ? undefined : dir,
    page: page && page > 1 ? page : undefined,
    size: size === pageSizes[0] ? undefined : size,
  });
}
