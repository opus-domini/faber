import type { IconName } from "./icons";

// A tone says how a state stands: done, going on, failed, or not started. Blue
// marks a selection and a link, never a state.
export type Tone = "green" | "amber" | "red" | "grey";

export interface Look {
  tone: Tone;
  icon: IconName;
}

const done: Look = { tone: "green", icon: "circle-check" };
const back: Look = { tone: "amber", icon: "rotate-ccw" };
const waits: Look = { tone: "amber", icon: "clock" };
const fails: Look = { tone: "red", icon: "circle-x" };
const missing: Look = { tone: "red", icon: "triangle-alert" };
const blocked: Look = { tone: "red", icon: "ban" };
const open: Look = { tone: "grey", icon: "circle" };

// The tokens a record writes and the states the inspection gives a record.
// Each has one tone and one icon, and is printed as written.
const tokens: Record<string, Look> = {
  Completed: done,
  PASS: done,
  APPROVED: done,
  RESOLVED: done,
  recognized: done,
  Reopened: back,
  CHANGES_REQUESTED: back,
  DEFERRED: waits,
  PARTIAL: waits,
  partial: waits,
  FAIL: fails,
  invalid: fails,
  MISSING: missing,
  BLOCKED: blocked,
  PENDING: open,
  OPEN: open,
  absent: open,
  unrecognized: open,
};

// The severity of a finding has the flag for its icon.
const severities: Record<string, Tone> = {
  BLOCKER: "red",
  MAJOR: "amber",
  MINOR: "grey",
  SUGGESTION: "grey",
};

// lookOf gives a token its tone and icon. A token outside the table is grey.
export function lookOf(token: string): Look {
  return tokens[token] ?? open;
}

export function severityOf(token: string): Look {
  return { tone: severities[token] ?? "grey", icon: "flag" };
}

// The states of an item of a plan, which the record writes as a box.
export const item = {
  marked: done,
  open,
  waiting: waits,
  reopened: back,
} as const;

// The classes of each tone: the ink and its ground.
export const toneClass: Record<Tone, string> = {
  green: "text-green-ink bg-green-ground",
  amber: "text-amber-ink bg-amber-ground",
  red: "text-red-ink bg-red-ground",
  grey: "text-grey-ink bg-grey-ground",
};

// inkClass is the ink of a tone alone, for a state drawn on the ground of its
// row.
export const inkClass: Record<Tone, string> = {
  green: "text-green-ink",
  amber: "text-amber-ink",
  red: "text-red-ink",
  grey: "text-grey-ink",
};
