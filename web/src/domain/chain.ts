import type { Evaluation, Event, Item, Criterion, Result, Spec } from "../api.gen";
import { entriesOf } from "./checklist";
import { judgementOf } from "./verdicts";

// The chain of a criterion is what the Trace shows in four steps: the
// criterion, the items of the plan that declare it, the evidence entries of
// each, and the result each evaluation gave it. A result never joins an entry:
// an evaluation judges a revision, not an entry of the plan.

export interface Check {
  item: Item;
  entries: Event[];
}

export interface Judged {
  evaluation: Evaluation;
  // number counts the evaluations of the review from 1.
  number: number;
  result: Result;
  // latest is true for the result of the latest evaluation.
  latest: boolean;
}

export interface Chain {
  criterion: Criterion | undefined;
  checks: Check[];
  // entries holds each entry once, even when it names two items of the chain.
  entries: Event[];
  judgements: Judged[];
}

export function chainOf(spec: Spec, id: string): Chain {
  const { requirements, plan, execution, review } = spec.records;
  const checks = plan.items
    .filter((item) => item.criteria.includes(id))
    .map((item) => ({ item, entries: entriesOf(item.id, execution.events) }));
  const events = new Map(checks.flatMap((check) => check.entries).map((e) => [e.id, e]));
  return {
    criterion: requirements.criteria.find((criterion) => criterion.id === id),
    checks,
    entries: [...events.values()],
    judgements: review.evaluations.flatMap((evaluation, i) => {
      const result = evaluation.results.find(({ ids }) => ids.includes(id));
      return result
        ? [{ evaluation, number: i + 1, result, latest: i === spec.summary.latest }]
        : [];
    }),
  };
}

// passes is true when the criterion stands as passed after the latest
// evaluation. A criterion that no evaluation judged does not pass.
export function passes(spec: Spec, id: string): boolean {
  return judgementOf(spec, id)?.word === "Passed";
}

// resultsAcross are the results the evaluations gave a criterion, in their
// order. An evaluation that did not judge it gives none.
export function resultsAcross(spec: Spec, id: string): { evaluation: string; word?: string }[] {
  return spec.records.review.evaluations.map((evaluation) => {
    const word = evaluation.results.find(({ ids }) => ids.includes(id))?.word;
    return { evaluation: evaluation.id, ...(word ? { word } : {}) };
  });
}

// changes tells whether two evaluations gave a criterion different results.
// Only a pass can be carried, so carrying one changes nothing.
export function changes(spec: Spec, id: string): boolean {
  const given = resultsAcross(spec, id).flatMap(({ word }) => word ?? []);
  return new Set(given.map((word) => (word === "Carried" ? "Passed" : word))).size > 1;
}

export type CriteriaFilter = "failing" | "changed";

// criteriaShown are the criteria the filter keeps, in the order the
// requirements declare them.
export function criteriaShown(spec: Spec, filter: CriteriaFilter | undefined): Criterion[] {
  const criteria = spec.records.requirements.criteria;
  switch (filter) {
    case "failing":
      return criteria.filter((c) => !passes(spec, c.id));
    case "changed":
      return criteria.filter((c) => changes(spec, c.id));
    default:
      return criteria;
  }
}
