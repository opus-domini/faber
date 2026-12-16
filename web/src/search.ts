// The query of each view: what the address chooses and filters. A value of
// the wrong shape is left out, as if the address did not name it.

function line(value: unknown): number | undefined {
  const n = typeof value === "number" ? value : typeof value === "string" ? Number(value) : NaN;
  return Number.isInteger(n) && n > 0 ? n : undefined;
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
  return kept<ReadSearch>({ line: line(search.line), source: source ? true : undefined });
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
    entry: line(search.entry),
    phase: choice(search.phase),
    action: choice(search.action),
  });
}

export interface ReviewSearch {
  rv?: number;
  finding?: string;
}

export function reviewSearch(search: Record<string, unknown>): ReviewSearch {
  return kept<ReviewSearch>({ rv: line(search.rv), finding: word(search.finding) });
}
