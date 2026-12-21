import { describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../testing/test-goldens";
import { scoped } from "../testing/test-scope";
import { criteriaOf, linksOf, rulesOf } from "./links";

const words = (counts: ReturnType<typeof linksOf>["judged"]) =>
  counts.map(({ link, n, total }) => `${link} ${n}/${total}`);

describe("the links between the records", () => {
  it("lead from a goal to its rules and on to the criteria that cover them, each once", () => {
    const spec = scoped();
    expect(rulesOf(spec, "G-01")).toEqual(["FR-01", "NFR-01"]);
    expect(rulesOf(spec, "G-02")).toEqual([]);
    expect(criteriaOf(spec, ["FR-01", "NFR-01"]).map((c) => c.id)).toEqual(["AC-01", "AC-02"]);
    expect(criteriaOf(spec, ["FR-02"]).map((c) => c.id)).toEqual(["AC-02"]);
    expect(criteriaOf(spec, [])).toEqual([]);
  });

  it("count the declarations that have each link, apart for those a review judges", () => {
    const { judged, context } = linksOf(scoped());
    // AC-02 has an item in the plan, and no entry completes that item.
    expect(words(judged)).toEqual([
      "rulesCovered 3/3",
      "criteriaPlanned 2/2",
      "criteriaCompleted 1/2",
      "criteriaPassing 2/2",
    ]);
    expect(words(context)).toEqual([
      "goalsSupported 1/2",
      "risksAnswered 1/2",
      "impactsSourced 1/2",
      "impactsPlanned 1/2",
    ]);
  });

  it("need both a mitigation and a check to answer a risk", () => {
    const spec = scoped();
    spec.records.requirements.scope[2]!.responses.pop();
    expect(words(linksOf(spec).context)).toContain("risksAnswered 0/2");
  });

  it("leave out what no record can say yet", () => {
    const spec = copy(goldens.expire);
    spec.summary.latest = -1;
    spec.summary.plan = false;
    spec.records.requirements.impact_plan = "missing";
    const { judged, context } = linksOf(spec);
    expect(words(judged)).toEqual(["rulesCovered 3/3"]);
    expect(words(context)).toEqual(["impactsSourced 1/2"]);
  });
});
