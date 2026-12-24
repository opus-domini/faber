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

// Kind is what the Trace can follow through the records.
export type Kind = "goals" | "criteria" | "risks" | "impacts";

export interface Coverage {
  link:
    | "goalsSupported"
    | "criteriaMarked"
    | "criteriaPassing"
    | "risksAnswered"
    | "impactsSourced"
    | "impactsPlanned";
  n: number;
  total: number;
}

// coverageOf counts how many declarations of a kind are linked as far as the
// records can say: a goal to a rule, a criterion to a pass of the latest
// evaluation, or to validations that are all marked before any evaluation, a
// risk to a mitigation and a check, and an impact to an item of the plan, or to
// its source before the plan is complete. A kind with no declaration has no
// count.
export function coverageOf(spec: Spec, kind: Kind): Coverage | undefined {
  const { criteria, impacts, impact_plan, scope, scope_links } = spec.records.requirements;
  const count = <T>(link: Coverage["link"], all: T[], has: (one: T) => boolean) =>
    all.length > 0 ? { link, n: all.filter(has).length, total: all.length } : undefined;
  const relates = (id: string, relation: string) =>
    scope_links[id]?.some((link) => link.relation === relation) ?? false;
  switch (kind) {
    case "goals":
      return count(
        "goalsSupported",
        scope.filter((item) => item.kind === "G"),
        (goal) => relates(goal.id, "Supported by"),
      );
    case "criteria":
      if (spec.summary.latest >= 0) {
        return count("criteriaPassing", criteria, (c) => passes(spec, c.id));
      }
      return spec.summary.plan
        ? count("criteriaMarked", criteria, (c) => {
            const { checks } = chainOf(spec, c.id);
            return checks.length > 0 && checks.every(({ item }) => item.checked);
          })
        : undefined;
    case "risks":
      return count(
        "risksAnswered",
        scope.filter((item) => item.kind === "RISK"),
        (risk) =>
          ["Mitigation", "Check"].every((kind) => risk.responses.some((r) => r.kind === kind)),
      );
    case "impacts":
      return impact_plan === "complete"
        ? count("impactsPlanned", impacts, (impact) => relates(impact.id, "Addressed by"))
        : count("impactsSourced", impacts, (impact) => impact.sources.length > 0);
  }
}

// uncoveredRules are the rules that no criterion covers.
export function uncoveredRules(spec: Spec): string[] {
  const { criteria, rules } = spec.records.requirements;
  return Object.keys(rules).filter((id) => !criteria.some((c) => c.requirements.includes(id)));
}
