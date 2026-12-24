import { describe, expect, it } from "vite-plus/test";
import { chainOf, changes, criteriaShown, passes, resultsAcross } from "./chain";
import { copy, goldens } from "../testing/test-goldens";

const expire = goldens.expire;

describe("the chain of a criterion", () => {
  it("joins the criterion, the items that declare it, their entries in record order and each result", () => {
    const chain = chainOf(expire, "AC-01");
    expect(chain.criterion?.id).toBe("AC-01");
    expect(chain.checks.map((check) => check.item.id)).toEqual(["M01.VAL01"]);
    expect(chain.checks[0]!.entries.map((entry) => entry.line)).toEqual([43, 51, 58]);
    expect(chain.entries.map((entry) => entry.line)).toEqual([43, 51, 58]);
    expect(
      chain.judgements.map((j) => [j.number, j.result.word, j.evaluation.verdict, j.latest]),
    ).toEqual([
      [1, "Passed", "changes requested", false],
      [2, "Carried", "approved", true],
    ]);
  });

  it("keeps a result that changed, and an item with no entry", () => {
    const chain = chainOf(expire, "AC-02");
    expect(chain.checks.map((check) => [check.item.id, check.entries.length])).toEqual([
      ["M02.VAL01", 0],
    ]);
    expect(chain.judgements.map((j) => j.result.word)).toEqual(["Failed", "Passed"]);
  });

  it("counts an entry once when it names two items of the chain", () => {
    const spec = copy(expire);
    spec.records.plan.items[0] = { ...spec.records.plan.items[0]!, criteria: ["AC-01"] };
    const chain = chainOf(spec, "AC-01");
    expect(chain.checks.map((check) => check.item.id)).toEqual(["M01.TASK01", "M01.VAL01"]);
    expect(chain.checks.map((check) => check.entries.length)).toEqual([1, 3]);
    expect(chain.entries.map((entry) => entry.line)).toEqual([43, 51, 58]);
  });

  it("has no step for a criterion the requirements do not declare", () => {
    const chain = chainOf(expire, "AC-09");
    expect(chain.criterion).toBeUndefined();
    expect([chain.checks, chain.judgements, chain.entries]).toEqual([[], [], []]);
  });
});

describe("the criteria that do not pass", () => {
  it("are those that stand on anything but a pass", () => {
    expect([passes(expire, "AC-01"), passes(expire, "AC-02")]).toEqual([true, true]);
    expect(criteriaShown(expire, "failing")).toEqual([]);
    const failing = copy(expire);
    failing.records.review.judgements[1]!.word = "Failed";
    expect(criteriaShown(failing, "failing").map((c) => c.id)).toEqual(["AC-02"]);
    expect(criteriaShown(failing, undefined).map((c) => c.id)).toEqual(["AC-01", "AC-02"]);
  });

  it("are apart from those that two evaluations judged in different ways", () => {
    expect(resultsAcross(expire, "AC-02")).toEqual([
      { evaluation: "EVAL-001", word: "Failed" },
      { evaluation: "EVAL-002", word: "Passed" },
    ]);
    // A pass that was carried is the same pass.
    expect(resultsAcross(expire, "AC-01").map(({ word }) => word)).toEqual(["Passed", "Carried"]);
    expect([changes(expire, "AC-01"), changes(expire, "AC-02")]).toEqual([false, true]);
    expect(criteriaShown(expire, "changed").map((c) => c.id)).toEqual(["AC-02"]);
    // An evaluation that did not judge a criterion did not change its result.
    const silent = copy(expire);
    const [first] = silent.records.review.evaluations;
    first!.results = first!.results.filter(({ ids }) => !ids.includes("AC-02"));
    expect(resultsAcross(silent, "AC-02")).toEqual([
      { evaluation: "EVAL-001" },
      { evaluation: "EVAL-002", word: "Passed" },
    ]);
    expect(changes(silent, "AC-02")).toBe(false);
  });

  it("include every criterion when the review has no evaluation", () => {
    expect(criteriaShown(goldens.rotate, "failing").map((c) => c.id)).toEqual(["AC-01"]);
  });
});
