import type { Decision, Evaluation, Finding, Result, Spec } from "../api.gen";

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
