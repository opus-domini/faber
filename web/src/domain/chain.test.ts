import { describe, expect, it } from "vite-plus/test";
import { chainOf, criteriaShown, passes } from "./chain";
import { copy, goldens } from "../testing/test-goldens";

const expire = goldens.expire;

describe("the chain of a criterion", () => {
  it("joins the criterion, the items that declare it, their entries in record order and each result", () => {
    const chain = chainOf(expire, "AC-01");
    expect(chain.criterion?.id).toBe("AC-01");
    expect(chain.checks.map((check) => check.item.id)).toEqual(["M01.VAL01"]);
    expect(chain.checks[0]!.entries.map((entry) => entry.line)).toEqual([44, 46, 48]);
    expect([chain.entries, chain.reopenings]).toEqual([3, 1]);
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
    expect([chain.entries, chain.reopenings]).toEqual([3, 1]);
  });

  it("has no step for a criterion the requirements do not declare", () => {
    const chain = chainOf(expire, "AC-09");
    expect(chain.criterion).toBeUndefined();
    expect([chain.checks, chain.judgements, chain.entries]).toEqual([[], [], 0]);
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

  it("include every criterion when no evaluation is complete", () => {
    expect(criteriaShown(goldens.rotate, "failing").map((c) => c.id)).toEqual(["AC-01"]);
  });
});
