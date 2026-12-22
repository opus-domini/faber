import type { Labels } from "./words";

// The stored token controls filtering, icons and colors regardless of the language.
const labels: Record<string, keyof Labels> = {
  APPROVED: "reviewApproved",
  CHANGES_REQUESTED: "reviewChanges",
  BLOCKED: "reviewBlocked",
  PENDING: "verdictPending",
  BLOCKER: "severityBlocker",
  MAJOR: "severityMajor",
  MINOR: "severityMinor",
  SUGGESTION: "severitySuggestion",
  RESOLVED: "decisionResolved",
  PARTIAL: "decisionPartial",
  OPEN: "stateOpen",
  PASS: "resultPassed",
  FAIL: "resultFailed",
  MISSING: "resultMissing",
  DEFERRED: "resultDeferred",
  pending: "statusPending",
  approved: "statusApproved",
  "amendment proposed": "statusAmendment",
  "renewal required": "statusRenewal",
  unrecorded: "unrecorded",
  Archived: "phaseArchive",
  Completed: "actionCompleted",
  Observed: "actionObserved",
  Corrected: "actionCorrected",
  Reopened: "stateReopened",
  recognized: "recordRecognized",
  partial: "recordPartial",
  unreadable: "recordUnreadable",
  invalid: "recordInvalid",
  absent: "recordAbsent",
  unrecognized: "recordUnrecognized",
};

const plurals: Record<string, keyof Labels> = {
  PASS: "resultsPassed",
  FAIL: "resultsFailed",
  MISSING: "resultsMissing",
  DEFERRED: "resultsDeferred",
};

export function statusLabel(l: Labels, token: string, n = 1): string {
  const words = n !== 1 && Object.hasOwn(plurals, token) ? plurals : labels;
  return Object.hasOwn(words, token) ? l[words[token]!] : token;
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
