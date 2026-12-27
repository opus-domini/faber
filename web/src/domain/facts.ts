import type { Document, Evaluation, Judgement, Spec } from "../api.gen";

// The six views of a spec, in the order of their tabs.
export const views = ["overview", "read", "plan", "trace", "evidence", "review"] as const;
export type View = (typeof views)[number];

// The five records of a spec, in the order somebody writes them.
export const recordKinds = ["research", "requirements", "plan", "execution", "review"] as const;
export type RecordKind = (typeof recordKinds)[number];

// Why a view is locked: the record it needs is not readable, or the review
// is readable and has no evaluation.
export type Lock = { record: RecordKind; state: string } | { evaluations: 0 };

// locks gives each view that the inspection gives nothing to show the reason
// it is locked. Read is never locked.
export function locks(spec: Spec): Partial<Record<View, Lock>> {
  const out: Partial<Record<View, Lock>> = {};
  const requirements = spec.records.requirements;
  const plan = spec.records.plan;
  const execution = spec.records.execution;
  const planLock: Lock | undefined =
    plan.state !== "recognized"
      ? { record: "plan", state: plan.state }
      : spec.summary.plan
        ? undefined
        : { record: "execution", state: execution.state };
  if (planLock) {
    out.plan = planLock;
    out.evidence = planLock;
  } else if (execution.state !== "recognized") {
    out.evidence = { record: "execution", state: execution.state };
  }
  if (requirements.state !== "recognized") {
    out.trace = { record: "requirements", state: requirements.state };
  } else if (planLock && requirements.impacts.length === 0) {
    out.trace = planLock;
  }
  const review = spec.records.review;
  if (review.evaluations.length === 0) {
    out.review =
      review.state === "recognized" || review.state === "partial"
        ? { evaluations: 0 }
        : { record: "review", state: review.state };
  }
  if (recordKinds.every((kind) => spec.records[kind].state !== "recognized")) {
    out.overview = { record: "requirements", state: requirements.state };
  }
  return out;
}

// entryOf is the view a spec opens on: the Overview, or Read when the Overview
// is locked.
export function entryOf(spec: Spec): "overview" | "read" {
  return locks(spec).overview ? "read" : "overview";
}

// Standing is what the Overview says first: the latest evaluation, with where
// each criterion that does not pass stands after it.
export interface Standing {
  evaluation: Evaluation;
  failing: Judgement[];
}

export function standing(spec: Spec): Standing | undefined {
  const { evaluations, judgements } = spec.records.review;
  const evaluation = evaluations[spec.summary.latest];
  return evaluation && { evaluation, failing: judgements.filter(({ word }) => word !== "Passed") };
}

const uncommitted = ", uncommitted";

// A whole commit or digest: 40 or 64 characters, of which the first ones name it.
const wholeHash = /\b([0-9a-f]{7})(?:[0-9a-f]{33}|[0-9a-f]{57})\b/g;

// revisionOf takes apart the revision an evaluation read: its name, whether
// that is a commit or a digest, and whether it had changes that no commit holds.
// A whole commit or digest goes by its first characters, alone or among words.
export function revisionOf(revision: string) {
  const dirty = revision.endsWith(uncommitted);
  const name = dirty ? revision.slice(0, -uncommitted.length) : revision;
  return {
    name: name.replace(wholeHash, "$1"),
    commit: /^(?:[0-9a-f]{4,64}|sha256:[0-9a-f]{64})$/.test(name),
    uncommitted: dirty,
  };
}

// milestoneOf is the milestone of an item: M05 for M05.VAL03.
export function milestoneOf(id: string): string {
  return id.startsWith("FINAL") ? "final" : (id.split(".")[0] ?? id);
}

// counted says what the inspection counted in a record. The inspection gives
// criteria, milestones, items, entries and evaluations for a recognized record
// alone, so any other counts nothing, and the interface never shows a count of
// zero for work it could not read. A partial review has no evaluation yet.
export interface Counted {
  criteria?: number;
  milestones?: number;
  items?: number;
  entries?: number;
  evaluations?: number;
  findings?: number;
  recommendations?: number;
  openPoints?: number;
}

export function counted(record: Document): Counted {
  const recognized = record.state === "recognized";
  switch (record.kind) {
    case "requirements":
      return recognized ? { criteria: record.criteria.length } : {};
    case "plan":
      return recognized
        ? {
            milestones: record.milestones.length,
            items: record.items.length,
          }
        : {};
    case "execution":
      return recognized ? { entries: record.events.length } : {};
    case "review":
      return recognized || record.state === "partial"
        ? { evaluations: record.evaluations.length, findings: record.findings.length }
        : {};
    case "research": {
      if (!recognized) return {};
      const { recommendations } = record;
      const open = recommendations.filter(({ waits }) => waits).length;
      return { recommendations: recommendations.length, ...(open && { openPoints: open }) };
    }
    default:
      return {};
  }
}
