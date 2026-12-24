import type { Labels } from "./words";

// The stored token controls filtering, icons and colors regardless of the language.
const labels: Record<string, keyof Labels> = {
  blocker: "severityBlocker",
  major: "severityMajor",
  minor: "severityMinor",
  suggestion: "severitySuggestion",
  Resolved: "decisionResolved",
  Partial: "decisionPartial",
  Open: "stateOpen",
  Carried: "wordCarried",
  Missing: "wordMissing",
  Deferred: "wordDeferred",
  pending: "statusPending",
  approved: "statusApproved",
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

const verdicts: Record<string, keyof Labels> = {
  approved: "reviewApproved",
  "changes requested": "reviewChanges",
  blocked: "reviewBlocked",
  unrecorded: "verdictUnrecorded",
};

export function verdictLabel(l: Labels, verdict: string): string {
  return Object.hasOwn(verdicts, verdict) ? l[verdicts[verdict]!] : verdict;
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
