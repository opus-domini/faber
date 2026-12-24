import { describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { selectReview } from "./selection";

const ids = (rows: { id: string }[]) => rows.map(({ id }) => id);

describe("the address of a review", () => {
  it("opens the latest evaluation, and the first of its findings", () => {
    const { selected, opened } = selectReview(goldens.expire, {});
    expect(selected.evaluation.id).toBe("EVAL-002");
    expect(ids(selected.rows)).toEqual(["REV-002", "REV-001"]);
    expect([selected.finding, opened?.id]).toEqual([undefined, "REV-002"]);
    const spec = copy(goldens.expire);
    spec.records.review.evaluations[1]!.open = [];
    expect(selectReview(spec, {}).opened?.id).toBe("REV-001");
    spec.records.review.evaluations[1]!.decisions = [];
    expect(selectReview(spec, {}).opened).toBeUndefined();
  });

  it("opens the evaluation that raised a finding named alone", () => {
    const { selected, opened } = selectReview(goldens.expire, { finding: "REV-002" });
    expect([selected.evaluation.id, selected.finding, opened?.id]).toEqual([
      "EVAL-001",
      "REV-002",
      "REV-002",
    ]);
  });

  it("shows any finding of the review beside the evaluation it names", () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations[1]!.decisions = [];
    const review = selectReview(spec, { rv: "EVAL-002", finding: "REV-001" });
    expect(ids(review.selected.rows)).toEqual(["REV-002"]);
    expect([review.selected.evaluation.id, review.opened?.id]).toEqual(["EVAL-002", "REV-001"]);
    expect(review.missingFinding).toBeUndefined();
  });

  it("names an unknown finding or evaluation, and keeps the choice of an address without it", () => {
    const finding = selectReview(goldens.expire, { rv: "EVAL-001", finding: "REV-404" });
    expect([finding.missingFinding, finding.selected.finding]).toEqual(["REV-404", undefined]);
    expect(finding.selected.evaluation.id).toBe("EVAL-001");
    const evaluation = selectReview(goldens.expire, { rv: "EVAL-999", finding: "REV-001" });
    expect(evaluation.missingEvaluation).toBe("EVAL-999");
    expect(evaluation.selected.evaluation.id).toBe("EVAL-002");
    expect(evaluation.selected.finding).toBe("REV-001");
  });
});
