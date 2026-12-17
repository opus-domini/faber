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
  // entries and reopenings count each entry once, even when it names two
  // items of the chain.
  entries: number;
  reopenings: number;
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
    entries: events.size,
    reopenings: [...events.values()].filter((e) => e.action === "Reopened").length,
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

// criteriaShown are the criteria the filter keeps, in the order the
// requirements declare them.
export function criteriaShown(spec: Spec, filter: "failing" | undefined): Criterion[] {
  const criteria = spec.records.requirements.criteria;
  return filter === "failing" ? criteria.filter((c) => !passes(spec, c.id)) : criteria;
}
