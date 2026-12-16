import type { RecordState, SpecRow, Summary } from "../api.gen";

// summary is the summary of a spec with no plan and no review.
export function summary(change: Partial<Summary> = {}): Summary {
  return {
    plan: false,
    items: { id: "", marked: 0, total: 0, reopenings: 0 },
    milestones: [],
    final: { id: "", marked: 0, total: 0, reopenings: 0 },
    reopenings: {},
    latest: -1,
    verdict: "",
    revision: "",
    pending: false,
    ...change,
  };
}

function records(states: Record<string, string>): RecordState[] {
  return ["research", "requirements", "plan", "review"].map((kind) => ({
    kind,
    state: states[kind] ?? "absent",
  }));
}

// The three specs of AC-11, newest first as the server lists them.
export const listed: SpecRow[] = [
  {
    id: "2026-12/15-check-busy-orders",
    title: "Check busy orders",
    records: records({ requirements: "recognized", plan: "recognized", review: "recognized" }),
    summary: summary({
      plan: true,
      items: { id: "", marked: 9, total: 12, reopenings: 1 },
      latest: 1,
      verdict: "CHANGES_REQUESTED",
      revision: "f0254f2",
    }),
  },
  {
    id: "2026-12/14-rotate-keys",
    title: "Rotate keys",
    records: records({ requirements: "recognized" }),
    summary: summary(),
  },
  {
    id: "2026-11/03-legacy-notes",
    title: "legacy notes",
    records: records({ requirements: "unrecognized", plan: "unrecognized" }),
    summary: summary(),
  },
];
