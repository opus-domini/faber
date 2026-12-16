import { describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { selectReview } from "./selection";

describe("the address of a review", () => {
  it("keeps the evaluation and both groups for an unknown finding", () => {
    const review = selectReview(goldens.expire, { rv: 43, finding: "REV-404" });
    expect(review.missingFinding).toBe("REV-404");
    expect(review.elsewhere).toBeUndefined();
    expect(review.selected.finding).toBeUndefined();
    expect(review.selected.open.map((row) => row.id)).toEqual(["REV-002"]);
    expect(review.selected.resolved.map((row) => row.id)).toEqual(["REV-001"]);
    expect(review.selected.evaluation.results.map((row) => row.id)).toEqual(["AC-01", "AC-02"]);
  });

  it("keeps the list when only a different evaluation can show the finding", () => {
    const review = selectReview(goldens.expire, { rv: 57, finding: "REV-001" });
    expect(review.selected.evaluation.line).toBe(57);
    expect(review.selected.finding).toBeUndefined();
    expect(review.missingFinding).toBeUndefined();
    expect(review.elsewhere).toBe("REV-001");
    expect(review.raised).toEqual({ number: 1, line: 2 });
  });

  it("opens an available resolution even if a partial review has no passage for it", () => {
    const spec = copy(goldens.expire);
    spec.records.review.findings = [];
    const review = selectReview(spec, { rv: 43, finding: "REV-001" });
    expect(review.selected.finding).toBe("REV-001");
    expect(review.missingFinding).toBeUndefined();
    expect(review.selected.resolved[0]?.decision?.status).toBe("RESOLVED");
  });

  it("uses the latest complete evaluation for an unknown line, or the last if all are pending", () => {
    const review = selectReview(goldens.expire, { rv: 999, finding: "REV-002" });
    expect(review.missingEvaluation).toBe(999);
    expect(review.selected.evaluation.line).toBe(43);
    expect(review.selected.finding).toBe("REV-002");
    const spec = copy(goldens.expire);
    spec.summary.latest = -1;
    spec.records.review.evaluations = spec.records.review.evaluations.filter((e) => !e.complete);
    expect(selectReview(spec, {}).selected.evaluation.line).toBe(57);
  });
});
