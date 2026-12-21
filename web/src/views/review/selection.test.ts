import { describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { selectReview } from "./selection";

describe("the address of a review", () => {
  it("keeps the evaluation and both groups for an unknown finding", () => {
    const review = selectReview(goldens.expire, { rv: "EVAL-002", finding: "REV-404" });
    expect(review.missingFinding).toBe("REV-404");
    expect(review.selected.finding).toBeUndefined();
    expect(review.selected.open.map((row) => row.id)).toEqual(["REV-002"]);
    expect(review.selected.resolved.map((row) => row.id)).toEqual(["REV-001"]);
    expect(review.selected.evaluation.results.map((row) => row.id)).toEqual(["AC-01", "AC-02"]);
  });

  it("shows a finding of the review beside an evaluation that neither leaves it open nor resolves it", () => {
    const review = selectReview(goldens.expire, { rv: "EVAL-003", finding: "REV-001" });
    expect(review.selected.evaluation.line).toBe(88);
    expect(review.selected.finding).toBe("REV-001");
    expect(review.opened).toBe("REV-001");
    expect(review.missingFinding).toBeUndefined();
  });

  it("opens the first finding left open, and else the first resolved, when the address names none", () => {
    expect(selectReview(goldens.expire, { rv: "EVAL-002" })).toMatchObject({
      opened: "REV-002",
      selected: { finding: undefined },
    });
    const spec = copy(goldens.expire);
    spec.records.review.evaluations[1]!.open = [];
    expect(selectReview(spec, { rv: "EVAL-002" }).opened).toBe("REV-001");
    spec.records.review.evaluations[1]!.decisions = [];
    expect(selectReview(spec, { rv: "EVAL-002" }).opened).toBeUndefined();
  });

  it("opens an available resolution even if a partial review has no passage for it", () => {
    const spec = copy(goldens.expire);
    spec.records.review.findings = [];
    const review = selectReview(spec, { rv: "EVAL-002", finding: "REV-001" });
    expect(review.selected.finding).toBe("REV-001");
    expect(review.missingFinding).toBeUndefined();
    expect(review.selected.resolved[0]?.decision?.status).toBe("RESOLVED");
  });

  it("uses the latest complete evaluation for an unknown line, or the last if all are pending", () => {
    const review = selectReview(goldens.expire, { rv: "EVAL-999", finding: "REV-002" });
    expect(review.missingEvaluation).toBe("EVAL-999");
    expect(review.selected.evaluation.line).toBe(57);
    expect(review.selected.finding).toBe("REV-002");
    const spec = copy(goldens.expire);
    spec.summary.latest = -1;
    spec.records.review.evaluations = spec.records.review.evaluations.filter((e) => !e.complete);
    expect(selectReview(spec, {}).selected.evaluation.line).toBe(88);
  });
});
