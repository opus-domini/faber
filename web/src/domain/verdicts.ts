import type { Decision, Evaluation, Event, Finding, Result, Spec } from "../api.gen";
import { findingsOf } from "./entries";

// An evaluation of the review lists its findings in two groups, those open at
// it and those it resolved, and its results with the passes apart. Only a
// resolution closes a finding: one the evaluation decides PARTIAL or OPEN stays
// open, with that decision.

export interface FindingAt {
  id: string;
  finding: Finding | undefined;
  // decision is the one the evaluation wrote of the finding, if it wrote one.
  decision?: Decision;
  // after is what became of an open finding: the later evaluation that
  // resolved it, or else the last later decision.
  after?: { number: number; decision: Decision };
}

function findingOf(spec: Spec, id: string): Finding | undefined {
  return spec.records.review.findings.find((finding) => finding.id === id);
}

function decisionOf(evaluation: Evaluation | undefined, id: string): Decision | undefined {
  return evaluation?.decisions.find((decision) => decision.id === id);
}

// openAt are the findings the evaluation at index leaves open, in the order it
// lists them, each with the decision it wrote and what became of it later.
export function openAt(spec: Spec, index: number): FindingAt[] {
  const evaluations = spec.records.review.evaluations;
  return (evaluations[index]?.open ?? []).map((id) => {
    const later = evaluations.flatMap((evaluation, i) => {
      const decision = i > index ? decisionOf(evaluation, id) : undefined;
      return decision ? [{ number: i + 1, decision }] : [];
    });
    const after = later.find((d) => d.decision.status === "RESOLVED") ?? later.at(-1);
    const decision = decisionOf(evaluations[index], id);
    return {
      id,
      finding: findingOf(spec, id),
      ...(decision ? { decision } : {}),
      ...(after ? { after } : {}),
    };
  });
}

// resolutions counts the findings the evaluation resolved.
export function resolutions(evaluation: Evaluation): number {
  return evaluation.decisions.filter((decision) => decision.status === "RESOLVED").length;
}

// resolvedAt are the findings the evaluation at index resolved, in the order
// it decides them.
export function resolvedAt(spec: Spec, index: number): FindingAt[] {
  return (spec.records.review.evaluations[index]?.decisions ?? [])
    .filter((decision) => decision.status === "RESOLVED")
    .map((decision) => ({ id: decision.id, finding: findingOf(spec, decision.id), decision }));
}

export interface Tally {
  status: string;
  count: number;
}

export interface Results {
  // tallies count each status in one order for every evaluation, so a list of
  // them reads down a column: the passes, the failures, the deferrals, then any
  // other in the order the evaluation first writes it.
  tallies: Tally[];
  // notPassing keep their record order; the passes stand behind their count.
  notPassing: Result[];
  passes: Result[];
}

const tallyOrder = ["PASS", "FAIL", "DEFERRED"];

export function resultsOf(results: Result[]): Results {
  const passes = results.filter((result) => result.status === "PASS");
  const notPassing = results.filter((result) => result.status !== "PASS");
  const rank = (status: string) =>
    tallyOrder.includes(status) ? tallyOrder.indexOf(status) : tallyOrder.length;
  const statuses = [...new Set(results.map((result) => result.status))].sort(
    (a, b) => rank(a) - rank(b),
  );
  return {
    tallies: statuses.map((status) => ({
      status,
      count: results.filter((result) => result.status === status).length,
    })),
    notPassing,
    passes,
  };
}

export interface Numbered {
  // number counts the evaluations of the review from 1.
  number: number;
  evaluation: Evaluation;
}

// Since compares an evaluation with the one completed before it: the criteria
// whose status changed, with both results, those that kept it, and the
// findings it resolved and raised. An evaluation that judged nothing yet has
// nothing to compare.
export interface Since {
  before: Numbered;
  changed: { id: string; was: Result | undefined; now: Result }[];
  kept: number;
  resolved: string[];
  raised: string[];
}

export function sinceOf(spec: Spec, index: number): Since | undefined {
  const { evaluations } = spec.records.review;
  const evaluation = evaluations[index];
  const at = evaluations.slice(0, index).findLastIndex((e) => e.complete);
  const before = evaluations[at];
  if (!evaluation?.complete || !before) return undefined;
  const was = new Map(before.results.map((result) => [result.id, result]));
  const changed = evaluation.results
    .filter((now) => was.get(now.id)?.status !== now.status)
    .map((now) => ({ id: now.id, was: was.get(now.id), now }));
  return {
    before: { number: at + 1, evaluation: before },
    changed,
    kept: evaluation.results.length - changed.length,
    resolved: evaluation.decisions.filter((d) => d.status === "RESOLVED").map((d) => d.id),
    raised: evaluation.open.filter((id) => raisedIn(spec, id)?.evaluation === evaluation),
  };
}

// raisedIn is the evaluation that describes a finding, or, for one the review
// does not describe, the first that leaves it open.
export function raisedIn(spec: Spec, id: string): Numbered | undefined {
  const { evaluations } = spec.records.review;
  const line = findingOf(spec, id)?.line;
  const at =
    line === undefined
      ? evaluations.findIndex((evaluation) => evaluation.open.includes(id))
      : evaluations.findLastIndex((evaluation) => evaluation.line < line);
  const evaluation = evaluations[at];
  return evaluation && { number: at + 1, evaluation };
}

// FindingStory is a finding over the whole review: the evaluation that raised
// it, the entries of the execution that name it, and every decision written
// of it.
export interface FindingStory {
  id: string;
  finding: Finding | undefined;
  raised: Numbered | undefined;
  entries: Event[];
  decisions: (Numbered & { decision: Decision })[];
}

export function findingStory(spec: Spec, id: string): FindingStory {
  return {
    id,
    finding: findingOf(spec, id),
    raised: raisedIn(spec, id),
    entries: spec.records.execution.events.filter((event) => findingsOf(event).includes(id)),
    decisions: spec.records.review.evaluations.flatMap((evaluation, i) => {
      const decision = decisionOf(evaluation, id);
      return decision ? [{ number: i + 1, evaluation, decision }] : [];
    }),
  };
}

// findingIDs are the findings of the review in the order it describes them,
// then any that an evaluation lists and the review does not describe.
export function findingIDs(spec: Spec): string[] {
  const { evaluations, findings } = spec.records.review;
  return [
    ...new Set([
      ...findings.map((finding) => finding.id),
      ...evaluations.flatMap((e) => [...e.open, ...e.decisions.map((d) => d.id)]),
    ]),
  ];
}
