import { describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../testing/test-goldens";
import { scoped } from "../testing/test-scope";
import { coverageOf, criteriaOf, rulesOf, uncoveredRules } from "./links";
import type { Spec } from "../api.gen";

const kinds = ["goals", "criteria", "risks", "impacts"] as const;

const words = (spec: Spec, kind: (typeof kinds)[number]) => {
  const coverage = coverageOf(spec, kind);
  return coverage ? `${coverage.link} ${coverage.n}/${coverage.total}` : "";
};

describe("the links between the records", () => {
  it("lead from a goal to its rules and on to the criteria that cover them, each once", () => {
    const spec = scoped();
    expect(rulesOf(spec, "G-01")).toEqual(["FR-01", "NFR-01"]);
    expect(rulesOf(spec, "G-02")).toEqual([]);
    expect(criteriaOf(spec, ["FR-01", "NFR-01"]).map((c) => c.id)).toEqual(["AC-01", "AC-02"]);
    expect(criteriaOf(spec, ["FR-02"]).map((c) => c.id)).toEqual(["AC-02"]);
    expect(criteriaOf(spec, [])).toEqual([]);
  });

  it("count how many declarations of each kind are linked", () => {
    const spec = scoped();
    expect(kinds.map((kind) => words(spec, kind))).toEqual([
      "goalsSupported 1/2",
      "criteriaPassing 2/2",
      "risksAnswered 1/2",
      "impactsPlanned 1/2",
    ]);
  });

  it("need both a mitigation and a check to answer a risk", () => {
    const spec = scoped();
    spec.records.requirements.scope[2]!.responses.pop();
    expect(words(spec, "risks")).toBe("risksAnswered 0/2");
  });

  it("rest on the marks of the plan and on the source rules until the records say more", () => {
    const spec = copy(goldens.expire);
    spec.summary.latest = -1;
    spec.records.requirements.impact_plan = "missing";
    // AC-02 has one item in the plan, and it is open.
    expect(words(spec, "criteria")).toBe("criteriaMarked 1/2");
    expect(words(spec, "impacts")).toBe("impactsSourced 1/2");
    // Without an item there is nothing that could be marked.
    spec.records.plan.items = spec.records.plan.items.filter((item) => item.id !== "M02.VAL01");
    expect(words(spec, "criteria")).toBe("criteriaMarked 1/2");
    spec.summary.plan = false;
    expect(words(spec, "criteria")).toBe("");
    expect(words(spec, "goals")).toBe("");
  });

  it("leave out a rule that no criterion covers", () => {
    const spec = scoped();
    expect(uncoveredRules(spec)).toEqual([]);
    for (const criterion of spec.records.requirements.criteria) {
      criterion.requirements = criterion.requirements.filter((id) => id !== "FR-02");
    }
    expect(uncoveredRules(spec)).toEqual(["FR-02"]);
  });
});
