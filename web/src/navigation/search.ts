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
  titles?: true;
}

function on(value: unknown): true | undefined {
  return value === true || value === 1 || value === "1" ? true : undefined;
}

export function readSearch(search: Record<string, unknown>): ReadSearch {
  return kept<ReadSearch>({
    line: positiveInteger(search.line),
    source: on(search.source),
    titles: on(search.titles),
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

export const traceGroups = ["goals", "risks", "impacts"] as const;
export type TraceGroup = (typeof traceGroups)[number];

export interface TraceSearch {
  goal?: string;
  risk?: string;
  impact?: string;
  group?: TraceGroup;
  ac?: string;
  filter?: "failing" | "changed";
}

// An address names one thing to trace, or else the list of one kind. The
// criteria are the list of an address that names neither.
export function traceSearch(search: Record<string, unknown>): TraceSearch {
  const goal = word(search.goal);
  if (goal) return { goal };
  const risk = word(search.risk);
  if (risk) return { risk };
  const impact = word(search.impact);
  if (impact) return { impact };
  const group = oneOf(search.group, traceGroups);
  if (group) return { group };
  return kept<TraceSearch>({
    ac: word(search.ac),
    filter: oneOf(search.filter, ["failing", "changed"] as const),
  });
}

export const evidenceLinks = ["finding"] as const;
export type EvidenceLink = (typeof evidenceLinks)[number];

export interface EvidenceSearch {
  entry?: string;
  action?: string;
  group?: string;
  links?: EvidenceLink;
  item?: string;
  order?: "oldest";
}

// evidenceAt changes some choices of a query of the Evidence and keeps the
// others. An undefined value drops its choice.
export function evidenceAt(
  search: EvidenceSearch,
  change: { [K in keyof EvidenceSearch]?: EvidenceSearch[K] | undefined },
): EvidenceSearch {
  return kept<EvidenceSearch>({ ...search, ...change });
}

export function evidenceSearch(search: Record<string, unknown>): EvidenceSearch {
  return kept<EvidenceSearch>({
    entry: word(search.entry),
    action: word(search.action),
    group: word(search.group),
    links: oneOf(search.links, evidenceLinks),
    item: word(search.item),
    order: oneOf(search.order, ["oldest"] as const),
  });
}

export interface ReviewSearch {
  rv?: string;
  finding?: string;
  group?: "findings";
}

// An address names a finding, the list of the findings, or an evaluation. The
// evaluations are the list of an address that names none of them.
export function reviewSearch(search: Record<string, unknown>): ReviewSearch {
  const finding = word(search.finding);
  if (finding) return { finding };
  const group = oneOf(search.group, ["findings"] as const);
  if (group) return { group };
  return typeof search.rv === "string" && /^EVAL-\d{3,}$/.test(search.rv) ? { rv: search.rv } : {};
}

export const specColumns = ["title", "date", "milestones", "progress", "review"] as const;
export type SpecColumn = (typeof specColumns)[number];
export const pageSizes = [10, 25, 50] as const;
const plans = ["none", "unavailable", "not-started", "in-progress", "complete"] as const;
const reviews = ["approved", "not-approved", "changes", "blocked", "unreviewed"] as const;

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
