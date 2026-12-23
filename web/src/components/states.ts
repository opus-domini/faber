import type { IconName } from "./icons";

// Color tells a judgement: the result an evaluation gives a criterion, PASS or
// FAIL, its verdict, and an entry of the evidence that takes a mark away. Every
// other state says itself with its word and its icon, in grey. A record Faber
// cannot read is the one exception: it is a fault, not a state of the work.
// Blue marks a selection and a link.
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
  PASS: approves,
  FAIL: { tone: "red", icon: "circle-x" },
  APPROVED: approves,
  CHANGES_REQUESTED: { tone: "amber", icon: "rotate-ccw" },
  BLOCKED: { tone: "red", icon: "ban" },
  pending: open,
  approved: done,
  proposed: waits,
  reopened: back,
  unrecorded: { tone: "grey", icon: "minus" },
  Done: done,
  Passed: done,
  Failed: { tone: "amber", icon: "circle-x" },
  Reopened: { tone: "amber", icon: "rotate-ccw" },
  "Also reopened": back,
  Archived: note,
  Observed: note,
  Limit: { tone: "grey", icon: "triangle-alert" },
  Lifted: done,
  Corrects: back,
  RESOLVED: done,
  PARTIAL: waits,
  DEFERRED: waits,
  MISSING: { tone: "grey", icon: "triangle-alert" },
  PENDING: open,
  OPEN: open,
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

// The severity of a finding has the flag for its icon, and its word says the rest.
export const severity: Look = { tone: "grey", icon: "flag" };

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
