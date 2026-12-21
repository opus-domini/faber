import type { Criterion, Spec } from "../api.gen";
import { linkedBy } from "./attention";
import { chainOf, passes } from "./chain";

// A goal reaches its criteria through the rules that support it.
export function rulesOf(spec: Spec, goal: string): string[] {
  return linkedBy(spec, goal, "Supported by");
}

// criteriaOf are the criteria that cover one of the rules, each once, in the
// order the requirements declare them.
export function criteriaOf(spec: Spec, rules: string[]): Criterion[] {
  return spec.records.requirements.criteria.filter((criterion) =>
    criterion.requirements.some((id) => rules.includes(id)),
  );
}

export interface LinkCount {
  link:
    | "rulesCovered"
    | "criteriaPlanned"
    | "criteriaCompleted"
    | "criteriaPassing"
    | "goalsSupported"
    | "risksAnswered"
    | "impactsSourced"
    | "impactsPlanned";
  n: number;
  total: number;
}

export interface Links {
  // judged are the links a review follows from a rule to its result.
  judged: LinkCount[];
  // context are the links that explain the work and that nothing judges.
  context: LinkCount[];
}

// linksOf counts, for each link between the records, how many declarations
// have it. A kind the requirements do not declare has no count, and neither
// has a result that no completed evaluation gave.
export function linksOf(spec: Spec): Links {
  const { requirements } = spec.records;
  const { criteria, impacts, scope, scope_links } = requirements;
  const rules = Object.keys(requirements.rules);
  const count = <T>(link: LinkCount["link"], all: T[], has: (one: T) => boolean): LinkCount => ({
    link,
    n: all.filter(has).length,
    total: all.length,
  });
  const relates = (id: string, relation: string) =>
    scope_links[id]?.some((link) => link.relation === relation) ?? false;
  const chains = new Map(criteria.map((c) => [c.id, chainOf(spec, c.id)]));
  const present = (counts: LinkCount[]) => counts.filter(({ total }) => total > 0);
  const planned = spec.summary.plan;
  return {
    judged: present([
      count("rulesCovered", rules, (id) => criteria.some((c) => c.requirements.includes(id))),
      ...(planned
        ? [
            count("criteriaPlanned", criteria, (c) => chains.get(c.id)!.checks.length > 0),
            count("criteriaCompleted", criteria, (c) =>
              chains
                .get(c.id)!
                .checks.some((check) => check.entries.some((e) => e.action === "Completed")),
            ),
          ]
        : []),
      ...(spec.summary.latest >= 0
        ? [count("criteriaPassing", criteria, (c) => passes(spec, c.id))]
        : []),
    ]),
    context: present([
      count(
        "goalsSupported",
        scope.filter((item) => item.kind === "G"),
        (goal) => relates(goal.id, "Supported by"),
      ),
      count(
        "risksAnswered",
        scope.filter((item) => item.kind === "RISK"),
        (risk) =>
          ["Mitigation", "Check"].every((kind) => risk.responses.some((r) => r.kind === kind)),
      ),
      count("impactsSourced", impacts, (impact) => impact.sources.length > 0),
      ...(requirements.impact_plan === "complete"
        ? [count("impactsPlanned", impacts, (impact) => relates(impact.id, "Addressed by"))]
        : []),
    ]),
  };
}
