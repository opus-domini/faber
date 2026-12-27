import type { Decision, Evaluation, Event, Finding, Judgement, Spec } from "../api.gen";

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

// decisionsOn are what later evaluations decided about a finding, in order.
function decisionsOn(spec: Spec, finding: string): Decided[] {
  return spec.records.review.evaluations.flatMap((evaluation) =>
    evaluation.decisions
      .filter(({ ids }) => ids.includes(finding))
      .map((decision) => ({ evaluation, decision })),
  );
}

// A Repair is the entries that an evaluation found recorded when it decided about
// a finding, or the ones that no evaluation has read yet.
export interface Repair {
  repair: Event[];
}

// storyOf tells what happened to a finding after an evaluation raised it, in
// order: its repairs and the decisions about them. An evaluation names the last
// entry it read. For one that names none, a decision that part of the work is done
// read up to the last entry it rests on, one that leaves the finding open read the
// entries it rests on, and one that resolves it read them all.
export function storyOf(spec: Spec, finding: string): (Repair | Decided)[] {
  const place = (id: string) => spec.records.execution.events.findIndex((each) => each.id === id);
  const read = ({ id }: Event, { evaluation: { after }, decision: { word, sources } }: Decided) => {
    const last = after ? [after] : word === "Partial" ? sources : [];
    return last.length > 0
      ? place(id) <= Math.max(...last.map(place))
      : word !== "Open" || sources.includes(id);
  };
  const story: (Repair | Decided)[] = [];
  let repairs = repairsOf(spec, finding);
  for (const decided of decisionsOn(spec, finding)) {
    const repair = repairs.filter((entry) => read(entry, decided));
    if (repair.length > 0) story.push({ repair });
    repairs = repairs.filter((entry) => !repair.includes(entry));
    story.push(decided);
  }
  return repairs.length > 0 ? [...story, { repair: repairs }] : story;
}

const severities = ["blocker", "major", "minor", "suggestion"];

// worstFirst orders findings by severity, and the ones that share it as the
// review gives them.
function worstFirst(findings: Finding[]): Finding[] {
  const rank = ({ severity }: Finding) => {
    const at = severities.indexOf(severity);
    return at < 0 ? severities.length : at;
  };
  return findings.toSorted((a, b) => rank(a) - rank(b));
}

// openIn are the findings that an evaluation left open, the worst first.
export function openIn(spec: Spec, { open }: Evaluation): Finding[] {
  return worstFirst(spec.records.review.findings.filter(({ id }) => open.includes(id)));
}

// Fate is where some findings of a list stand now: open, open with a repair that
// no evaluation has read, or resolved in one evaluation.
export interface Fate {
  state: "open" | "repaired" | "resolved";
  // The evaluation that resolved them.
  evaluation?: string;
  findings: Finding[];
}

// fatesOf parts findings by where they stand now, the open ones first and then
// the ones that the latest evaluations resolved. The worst come first in each.
export function fatesOf(spec: Spec, findings: Finding[]): Fate[] {
  const sorted = worstFirst(findings);
  const open = sorted.filter(({ word }) => word !== "Resolved");
  const repaired = open.filter(({ id }) => {
    const last = storyOf(spec, id).at(-1);
    return last !== undefined && "repair" in last;
  });
  return [
    { state: "open" as const, findings: open.filter((each) => !repaired.includes(each)) },
    { state: "repaired" as const, findings: repaired },
    ...spec.records.review.evaluations.toReversed().map(({ id }) => ({
      state: "resolved" as const,
      evaluation: id,
      findings: sorted.filter((each) => each.word === "Resolved" && each.evaluation === id),
    })),
  ].filter((fate) => fate.findings.length > 0);
}

// passedAfter is the first evaluation after this one that a criterion passed.
export function passedAfter(spec: Spec, { id }: Evaluation, criterion: string): string | undefined {
  const { evaluations } = spec.records.review;
  return evaluations
    .slice(evaluations.findIndex((each) => each.id === id) + 1)
    .find(({ results }) =>
      results.some(({ word, ids }) => word === "Passed" && ids.includes(criterion)),
    )?.id;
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
