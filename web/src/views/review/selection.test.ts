import { describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { selectReview } from "./selection";

const ids = (rows: { id: string }[]) => rows.map(({ id }) => id);

describe("the address of a review", () => {
  it("opens the latest evaluation, above the ones before it", () => {
    const { selected, opened, implicit } = selectReview(goldens.expire, {});
    expect(selected.evaluation).toBe(selected.latest);
    expect(ids(selected.evaluations)).toEqual(["EVAL-002", "EVAL-001"]);
    expect([opened, implicit]).toEqual([undefined, true]);
  });

  it("opens the evaluation it names", () => {
    const { selected, opened, implicit } = selectReview(goldens.expire, { rv: "EVAL-001" });
    expect([selected.evaluation.id, selected.latest.id]).toEqual(["EVAL-001", "EVAL-002"]);
    expect([opened, implicit]).toEqual([undefined, false]);
  });

  it("opens a finding among all of the review, the open ones first", () => {
    const listed = selectReview(goldens.expire, { group: "findings" });
    expect(ids(listed.selected.rows)).toEqual(["REV-002", "REV-001"]);
    expect([listed.opened?.id, listed.implicit]).toEqual(["REV-002", true]);
    const named = selectReview(goldens.expire, { finding: "REV-001" });
    expect([named.opened?.id, named.implicit]).toEqual(["REV-001", false]);
    expect(named.missingFinding).toBeUndefined();
  });

  it("stays on the evaluations when nothing was found", () => {
    const spec = copy(goldens.expire);
    spec.records.review.findings = [];
    expect(selectReview(spec, { group: "findings" })).toMatchObject({
      opened: undefined,
      implicit: true,
    });
  });

  it("names an unknown finding or evaluation, and opens the first of its list", () => {
    const finding = selectReview(goldens.expire, { finding: "REV-404" });
    expect([finding.missingFinding, finding.opened?.id]).toEqual(["REV-404", "REV-002"]);
    expect(finding.implicit).toBe(true);
    const evaluation = selectReview(goldens.expire, { rv: "EVAL-999" });
    expect(evaluation.missingEvaluation).toBe("EVAL-999");
    expect([evaluation.selected.evaluation.id, evaluation.implicit]).toEqual(["EVAL-002", true]);
  });
});
