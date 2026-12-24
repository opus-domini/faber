import type { Decision, Evaluation, Event, Finding, Judgement, Result, Spec } from "../api.gen";

// evaluationOf finds an evaluation of the review by its ID.
export function evaluationOf(spec: Spec, id: string): Evaluation | undefined {
  return spec.records.review.evaluations.find((evaluation) => evaluation.id === id);
}

// judgementOf says where a criterion stands after the latest evaluation. It is
// nothing for a criterion that no evaluation judged.
export function judgementOf(spec: Spec, criterion: string): Judgement | undefined {
  return spec.records.review.judgements.find(({ id }) => id === criterion);
}

export interface Limit {
  text: string;
  // evaluation is the one that states the limit.
  evaluation: string;
}

// limitsOf lists what an evaluation does not cover, and then what the ones do
// not cover that its carried results rest on, the newest first. The same words
// come once, from the newest.
export function limitsOf(spec: Spec, evaluation: Evaluation): Limit[] {
  const base = new Set(evaluation.results.map(({ from }) => from));
  const under = spec.records.review.evaluations.filter(({ id }) => base.has(id)).toReversed();
  const all = [evaluation, ...under].flatMap(({ id, limits }) =>
    limits.map((text) => ({ text, evaluation: id })),
  );
  return all.filter((limit, i) => all.findIndex(({ text }) => text === limit.text) === i);
}

// deferredAt are the results the evaluation puts off, each with its condition.
export function deferredAt(evaluation: Evaluation): Result[] {
  return evaluation.results.filter(({ word }) => word === "Deferred");
}

// FindingsAt are the findings an evaluation is about: those it raised, those
// it left open that an earlier one raised, and those it resolved.
export interface FindingsAt {
  raised: Finding[];
  kept: Finding[];
  resolved: Finding[];
}

export function findingsAt(spec: Spec, { raised, open, decisions }: Evaluation): FindingsAt {
  const resolved = decisions.filter(({ word }) => word === "Resolved").flatMap(({ ids }) => ids);
  const among = (ids: string[]) => spec.records.review.findings.filter((f) => ids.includes(f.id));
  return {
    raised: among(raised),
    kept: among(open.filter((id) => !raised.includes(id))),
    resolved: among(resolved),
  };
}

const settled = new Set(["Done", "Passed"]);

// repairsOf are the entries of the execution that record a repair of a finding.
export function repairsOf(spec: Spec, finding: string): Event[] {
  return spec.records.execution.events.filter(({ outcomes }) =>
    outcomes.some(({ word, findings }) => settled.has(word) && findings.includes(finding)),
  );
}

export interface Decided {
  evaluation: Evaluation;
  decision: Decision;
}

// decisionsOn are what later evaluations decided about a finding, the latest
// first: only that one says where the finding stands.
export function decisionsOn(spec: Spec, finding: string): Decided[] {
  return spec.records.review.evaluations
    .flatMap((evaluation) =>
      evaluation.decisions
        .filter(({ ids }) => ids.includes(finding))
        .map((decision) => ({ evaluation, decision })),
    )
    .toReversed();
}

// runsOf writes IDs the way a record compacts them: AC-01–AC-05 for five.
export function runsOf(ids: string[]): string[] {
  const runs: string[][] = [];
  for (const id of ids) {
    const run = runs.at(-1);
    if (run && follows(run.at(-1)!, id)) run.push(id);
    else runs.push([id]);
  }
  return runs.flatMap((run) => (run.length > 2 ? [`${run[0]}–${run.at(-1)}`] : run));
}

function follows(before: string, id: string): boolean {
  const [family, n] = before.split("-");
  const [other, next] = id.split("-");
  return family === other && Number(next) === Number(n) + 1;
}

// firstOf is the ID a run starts with.
export const firstOf = (run: string) => run.split("–")[0]!;
