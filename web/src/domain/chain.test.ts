import { describe, expect, it } from "vite-plus/test";
import { chainOf, changes, criteriaShown, passes, resultsAcross } from "./chain";
import { copy, goldens } from "../testing/test-goldens";

const expire = goldens.expire;

describe("the chain of a criterion", () => {
  it("joins the criterion, the items that declare it, their entries in record order and each result", () => {
    const chain = chainOf(expire, "AC-01");
    expect(chain.criterion?.id).toBe("AC-01");
    expect(chain.checks.map((check) => check.item.id)).toEqual(["M01.VAL01"]);
    expect(chain.checks[0]!.entries.map((entry) => entry.line)).toEqual([27, 35, 43]);
    expect(chain.entries.map((entry) => entry.line)).toEqual([27, 35, 43]);
    expect(
      chain.judgements.map((j) => [j.number, j.result.status, j.evaluation.verdict, j.latest]),
    ).toEqual([
      [1, "PASS", "CHANGES_REQUESTED", false],
      [2, "PASS", "APPROVED", true],
    ]);
  });

  it("keeps a result that changed, and an item with no entry", () => {
    const chain = chainOf(expire, "AC-02");
    expect(chain.checks.map((check) => [check.item.id, check.entries.length])).toEqual([
      ["M02.VAL01", 0],
    ]);
    expect(chain.judgements.map((j) => j.result.status)).toEqual(["FAIL", "PASS"]);
  });

  it("counts an entry once when it names two items of the chain", () => {
    const spec = copy(expire);
    spec.records.plan.items[0] = { ...spec.records.plan.items[0]!, criteria: ["AC-01"] };
    const chain = chainOf(spec, "AC-01");
    expect(chain.checks.map((check) => check.item.id)).toEqual(["M01.TASK01", "M01.VAL01"]);
    expect(chain.checks.map((check) => check.entries.length)).toEqual([1, 3]);
    expect(chain.entries.map((entry) => entry.line)).toEqual([27, 35, 43]);
  });

  it("has no step for a criterion the requirements do not declare", () => {
    const chain = chainOf(expire, "AC-09");
    expect(chain.criterion).toBeUndefined();
    expect([chain.checks, chain.judgements, chain.entries]).toEqual([[], [], []]);
  });
});

describe("the criteria that do not pass", () => {
  it("are those whose latest completed evaluation gave anything but a pass", () => {
    expect([passes(expire, "AC-01"), passes(expire, "AC-02")]).toEqual([true, true]);
    expect(criteriaShown(expire, "failing")).toEqual([]);
    const earlier = copy(expire);
    earlier.summary.latest = 0;
    expect(criteriaShown(earlier, "failing").map((c) => c.id)).toEqual(["AC-02"]);
    expect(criteriaShown(earlier, undefined).map((c) => c.id)).toEqual(["AC-01", "AC-02"]);
  });

  it("are apart from those that two completed evaluations judged in different ways", () => {
    expect(resultsAcross(expire, "AC-02")).toEqual([
      { evaluation: "EVAL-001", status: "FAIL" },
      { evaluation: "EVAL-002", status: "PASS" },
    ]);
    expect([changes(expire, "AC-01"), changes(expire, "AC-02")]).toEqual([false, true]);
    expect(criteriaShown(expire, "changed").map((c) => c.id)).toEqual(["AC-02"]);
    // An evaluation that did not judge a criterion did not change its result.
    const silent = copy(expire);
    const [first] = silent.records.review.evaluations;
    first!.results = first!.results.filter((result) => result.id !== "AC-02");
    expect(resultsAcross(silent, "AC-02")).toEqual([
      { evaluation: "EVAL-001" },
      { evaluation: "EVAL-002", status: "PASS" },
    ]);
    expect(changes(silent, "AC-02")).toBe(false);
  });

  it("include every criterion when no evaluation is complete", () => {
    expect(criteriaShown(goldens.rotate, "failing").map((c) => c.id)).toEqual(["AC-01"]);
  });
});
