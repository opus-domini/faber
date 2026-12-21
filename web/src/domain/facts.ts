import type { Document, Evaluation, Finding, Result, Spec } from "../api.gen";

// The six views of a spec, in the order of their tabs.
export const views = ["overview", "read", "plan", "trace", "evidence", "review"] as const;
export type View = (typeof views)[number];

// The five records of a spec, in the order Read lists them.
export const recordKinds = ["requirements", "research", "plan", "execution", "review"] as const;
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

// openFindings are the findings that an evaluation leaves open, in the order
// the review raised them.
export function openFindings(spec: Spec, evaluation: Evaluation): Finding[] {
  const findings = spec.records.review.findings;
  return evaluation.open.flatMap((id) => findings.filter((finding) => finding.id === id));
}

// failing are the results of an evaluation that are not a pass and not
// pending: a FAIL, a MISSING or a DEFERRED.
export function failing(evaluation: Evaluation): Result[] {
  return evaluation.results.filter(
    (result) => result.status !== "PASS" && result.status !== "PENDING",
  );
}

// Standing is what the Overview says first: the latest completed evaluation,
// with the results that do not pass, and the one pending after it when there
// is one. Their numbers count from 1.
export interface Standing {
  latest?: { number: number; evaluation: Evaluation; failing: Result[] };
  pending?: { number: number; evaluation: Evaluation };
}

export function standing(spec: Spec): Standing {
  const evaluations = spec.records.review.evaluations;
  const out: Standing = {};
  const latest = evaluations[spec.summary.latest];
  if (latest) {
    out.latest = {
      number: spec.summary.latest + 1,
      evaluation: latest,
      failing: failing(latest),
    };
  }
  const last = evaluations.at(-1);
  if (spec.summary.pending && last) {
    out.pending = { number: evaluations.length, evaluation: last };
  }
  return out;
}

// shortRevision is the revision an evaluation or an entry names, for the
// places that show it beside other facts: the commit alone when the revision
// starts with one, "69872f5" for "69872f5 on feat/x: the fixes of …", cut to
// seven characters as Git abbreviates it; otherwise the whole revision, as
// "working diff A on d96b230", for words would lose what tells two revisions
// apart. A whole digest inside those words is cut too, to twelve characters
// for a SHA-256 and to seven for a commit. Backticks that write it as code are
// dropped. The places give the whole revision on hover.
export function shortRevision(revision: string): string {
  const plain = revision.replace(/`+([^`]*)`+/g, "$1").trim();
  const first = plain.split(/\s+/)[0] ?? "";
  if (/^[0-9a-f]{7,40}$/i.test(first)) return first.slice(0, 7);
  return plain.replace(/\b(?:[0-9a-f]{64}|[0-9a-f]{40})\b/gi, (digest) =>
    digest.length === 40 ? digest.slice(0, 7) : `${digest.slice(0, 12)}…`,
  );
}

// milestoneOf is the milestone of an item: M05 for M05.VAL03.
export function milestoneOf(id: string): string {
  return id.startsWith("FINAL") ? "final" : (id.split(".")[0] ?? id);
}

// counted says what the inspection counted in a record. The inspection gives
// criteria, milestones, items and entries for a recognized record alone, and
// the evaluations of a partial review too, so any other record counts nothing,
// and the interface never shows a count of zero for work it could not read.
export interface Counted {
  criteria?: number;
  milestones?: number;
  items?: number;
  entries?: number;
  evaluations?: number;
  findings?: number;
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
    default:
      return {};
  }
}
