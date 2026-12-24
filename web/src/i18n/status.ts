import type { Labels } from "./words";

// The stored token controls filtering, icons and colors regardless of the language.
const labels: Record<string, keyof Labels> = {
  APPROVED: "reviewApproved",
  CHANGES_REQUESTED: "reviewChanges",
  BLOCKED: "reviewBlocked",
  Unrecorded: "verdictUnrecorded",
  BLOCKER: "severityBlocker",
  MAJOR: "severityMajor",
  MINOR: "severityMinor",
  SUGGESTION: "severitySuggestion",
  Resolved: "decisionResolved",
  Partial: "decisionPartial",
  Open: "stateOpen",
  Carried: "wordCarried",
  Missing: "wordMissing",
  Deferred: "wordDeferred",
  pending: "statusPending",
  approved: "statusApproved",
  proposed: "statusAmendment",
  reopened: "stateReopened",
  unrecorded: "unrecorded",
  Archived: "phaseArchive",
  Recorded: "wordRecorded",
  Done: "wordDone",
  Passed: "wordPassed",
  Failed: "wordFailed",
  Reopened: "wordReopened",
  "Also reopened": "wordAlsoReopened",
  Observed: "wordObserved",
  Limit: "wordLimit",
  Lifted: "wordLifted",
  Corrects: "wordCorrects",
  Where: "where",
  Fix: "fix",
  recognized: "recordRecognized",
  partial: "recordPartial",
  unreadable: "recordUnreadable",
  invalid: "recordInvalid",
  absent: "recordAbsent",
  unrecognized: "recordUnrecognized",
};

export function statusLabel(l: Labels, token: string): string {
  return Object.hasOwn(labels, token) ? l[labels[token]!] : token;
}

// What to do with a point of a research.
const points: Record<string, keyof Labels> = {
  Fix: "pointFix",
  Adopt: "pointAdopt",
  Open: "pointOpen",
  Keep: "pointKeep",
  Defer: "pointDefer",
  Reject: "pointReject",
};

export function pointLabel(l: Labels, word: string): string {
  return Object.hasOwn(points, word) ? l[points[word]!] : word;
}

// Phases are free text. Only exact matches for common phase names have labels.
const phases: Record<string, keyof Labels> = {
  local: "phaseLocal",
  archive: "phaseArchive",
  ci: "phaseCI",
  pr: "phasePR",
  publication: "phasePublication",
};

export function phaseLabel(l: Labels, phase: string): string {
  return Object.hasOwn(phases, phase) ? l[phases[phase]!] : phase;
}

const tracks: Record<string, keyof Labels> = {
  standard: "trackStandard",
  "standard (compact)": "trackCompact",
  architectural: "trackArchitectural",
};

export function trackLabel(l: Labels, track: string): string {
  return Object.hasOwn(tracks, track) ? l[tracks[track]!] : track;
}
