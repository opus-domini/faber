import type { Evaluation, Event, Item, Criterion, Result, Spec } from "../api.gen";
import { entriesOf, latestResult } from "./checklist";

// The chain of a criterion is what the Trace shows in four steps: the
// criterion, the items of the plan that declare it, the evidence entries of
// each, and the result each evaluation gave it. A result never joins an entry:
// an evaluation judges a revision, not an entry of the plan.

export interface Check {
  item: Item;
  entries: Event[];
}

export interface Judgement {
  evaluation: Evaluation;
  // number counts the evaluations of the review from 1.
  number: number;
  result: Result;
  // latest is true for the result of the latest completed evaluation.
  latest: boolean;
}

export interface Chain {
  criterion: Criterion | undefined;
  checks: Check[];
  // entries holds each entry once, even when it names two items of the chain.
  entries: Event[];
  judgements: Judgement[];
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
      const result = evaluation.results.find((each) => each.id === id);
      return result
        ? [{ evaluation, number: i + 1, result, latest: i === spec.summary.latest }]
        : [];
    }),
  };
}

// passes is true when the latest completed evaluation gave the criterion a
// pass. A criterion that no completed evaluation judged does not pass.
export function passes(spec: Spec, id: string): boolean {
  return latestResult(spec, id)?.status === "PASS";
}

// resultsAcross are the results the completed evaluations gave a criterion, in
// their order. An evaluation that did not judge it gives none.
export function resultsAcross(spec: Spec, id: string): { evaluation: string; status?: string }[] {
  return spec.records.review.evaluations
    .filter((evaluation) => evaluation.complete)
    .map((evaluation) => {
      const status = evaluation.results.find((each) => each.id === id)?.status;
      return { evaluation: evaluation.id, ...(status ? { status } : {}) };
    });
}

// changes tells whether two completed evaluations gave a criterion different
// results.
export function changes(spec: Spec, id: string): boolean {
  const given = resultsAcross(spec, id).flatMap(({ status }) => status ?? []);
  return new Set(given).size > 1;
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
