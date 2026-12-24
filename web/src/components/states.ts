import type { IconName } from "./icons";

// Color tells a judgement: the verdict of an evaluation, the result it gives a
// criterion, the severity of a finding that stays open, and an entry of the
// evidence that takes a mark away. Every other state says itself with its word
// and its icon, in grey. A record Faber cannot read is the one exception: it is
// a fault, not a state of the work. Blue marks a selection and a link.
export type Tone = "green" | "amber" | "red" | "grey";

export interface Look {
  tone: Tone;
  icon: IconName;
}

const approves: Look = { tone: "green", icon: "circle-check" };
const done: Look = { tone: "grey", icon: "check" };
const back: Look = { tone: "grey", icon: "rotate-ccw" };
const waits: Look = { tone: "grey", icon: "clock" };
const open: Look = { tone: "grey", icon: "circle" };
const note: Look = { tone: "grey", icon: "file-text" };

// The tokens a record writes and the states the inspection gives a record.
// Each has one tone and one icon across languages.
const tokens: Record<string, Look> = {
  pending: open,
  approved: done,
  reopened: back,
  unrecorded: { tone: "grey", icon: "minus" },
  Done: done,
  Passed: done,
  Failed: { tone: "amber", icon: "circle-x" },
  Reopened: { tone: "amber", icon: "rotate-ccw" },
  "Also reopened": back,
  Archived: note,
  Observed: { tone: "grey", icon: "eye" },
  Limit: { tone: "grey", icon: "triangle-alert" },
  Lifted: done,
  Corrects: back,
  recognized: done,
  partial: waits,
  invalid: { tone: "red", icon: "circle-x" },
  unreadable: { tone: "red", icon: "triangle-alert" },
  absent: open,
  unrecognized: open,
};

// lookOf gives a token its tone and icon. A token outside the table is grey.
export function lookOf(token: string): Look {
  return tokens[token] ?? open;
}

// The verdict of an evaluation. A decision on the requirements or the plan is
// also written as approved, and it is a state of the work, not a judgement.
const verdicts: Record<string, Look> = {
  approved: approves,
  "changes requested": { tone: "amber", icon: "rotate-ccw" },
  blocked: { tone: "red", icon: "ban" },
};

export function verdictLook(verdict: string): Look {
  return verdicts[verdict] ?? { tone: "grey", icon: "minus" };
}

// The results an evaluation gives a criterion. The evidence uses some of the
// same words for an item, which a review judges and the evidence only reports.
// A carried result was checked by an earlier evaluation, so it has no color.
const results: Record<string, Look> = {
  Passed: approves,
  Carried: done,
  Failed: { tone: "red", icon: "circle-x" },
  Missing: { tone: "amber", icon: "triangle-alert" },
  Deferred: waits,
};

export function resultLook(word: string): Look {
  return results[word] ?? open;
}

// A finding that stays open has the color of its severity.
const severities: Record<string, Tone> = { blocker: "red", major: "amber" };

export function severityTone(token: string): Tone {
  return severities[token] ?? "grey";
}

// The states of an item of a plan, which the record writes as a box.
export const item = {
  marked: done,
  open,
  waiting: waits,
  failed: { tone: "grey", icon: "circle-x" },
  reopened: back,
} as const;

// The classes of each tone: the ink and its ground.
export const toneClass: Record<Tone, string> = {
  green: "text-success bg-success-ground",
  amber: "text-warning bg-warning-ground",
  red: "text-danger bg-danger-ground",
  grey: "text-muted bg-muted-ground",
};

// inkClass is the ink of a tone alone, for a state drawn on the ground of its
// row.
export const inkClass: Record<Tone, string> = {
  green: "text-success",
  amber: "text-warning",
  red: "text-danger",
  grey: "text-muted",
};
