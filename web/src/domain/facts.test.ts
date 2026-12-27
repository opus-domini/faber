import { describe, expect, it } from "vite-plus/test";
import { counted, entryOf, locks, milestoneOf, revisionOf, standing } from "./facts";
import { copy, goldens } from "../testing/test-goldens";

describe("the locks", () => {
  it("lock nothing in a spec whose records are all there", () => {
    const spec = copy(goldens.expire);
    expect(locks(spec)).toEqual({});
    expect(entryOf(spec)).toBe("overview");
  });

  it("keeps the design available before execution and withholds progress on an invalid history", () => {
    const spec = copy(goldens.expire);
    spec.records.execution.state = "absent";
    expect(locks(spec)).toEqual({ evidence: { record: "execution", state: "absent" } });
    spec.records.execution.state = "invalid";
    spec.summary.plan = false;
    const lock = { record: "execution", state: "invalid" };
    expect(locks(spec)).toEqual({ plan: lock, evidence: lock });
  });

  it("keep impact traces available with requirements alone", () => {
    const spec = goldens.rotate;
    expect(locks(spec)).toEqual({
      plan: { record: "plan", state: "absent" },
      evidence: { record: "plan", state: "absent" },
      review: { record: "review", state: "absent" },
    });
    expect(entryOf(spec)).toBe("overview");
  });

  it("lock Plan, Evidence and Trace for a plan without its marker, and leave the Review", () => {
    const spec = copy(goldens.expire);
    spec.records.plan.state = "unrecognized";
    spec.records.requirements.impacts = [];
    spec.records.requirements.no_impacts = { line: 37, text: "Only examples changed." };
    spec.summary.plan = false;
    expect(locks(spec)).toEqual({
      plan: { record: "plan", state: "unrecognized" },
      evidence: { record: "plan", state: "unrecognized" },
      trace: { record: "plan", state: "unrecognized" },
    });
  });

  it("lock the Trace when the requirements are not recognized, even with a plan", () => {
    const spec = copy(goldens.expire);
    spec.records.requirements.state = "invalid";
    expect(locks(spec).trace).toEqual({ record: "requirements", state: "invalid" });
    expect(locks(spec).plan).toBeUndefined();
  });

  it("lock the Review of a readable review that has no evaluation yet", () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations = [];
    expect(locks(spec).review).toEqual({ evaluations: 0 });
  });

  it("lock every view but Read when no record is recognized, and open Read", () => {
    const spec = goldens.legacy;
    expect(Object.keys(locks(spec)).sort()).toEqual([
      "evidence",
      "overview",
      "plan",
      "review",
      "trace",
    ]);
    expect(entryOf(spec)).toBe("read");
  });
});

describe("the standing of a review", () => {
  it("names the latest evaluation, with no criterion when each one passes", () => {
    const now = standing(goldens.expire)!;
    expect([now.evaluation.id, now.evaluation.verdict]).toEqual(["EVAL-002", "approved"]);
    expect(now.evaluation.open).toEqual(["REV-002"]);
    expect(now.failing).toEqual([]);
  });

  it("gives where each criterion that does not pass stands", () => {
    const spec = copy(goldens.expire);
    spec.records.review.judgements[1]!.word = "Deferred";
    expect(standing(spec)!.failing.map(({ id, word }) => [id, word])).toEqual([
      ["AC-02", "Deferred"],
    ]);
  });

  it("says nothing of a spec with no evaluation", () => {
    expect(standing(goldens.rotate)).toBeUndefined();
  });
});

describe("the revision of an evaluation", () => {
  it("tells a commit from words, and a tree that no commit holds", () => {
    expect(revisionOf("d4e5f6a")).toEqual({ name: "d4e5f6a", commit: true, uncommitted: false });
    expect(revisionOf("845afea, uncommitted")).toEqual({
      name: "845afea",
      commit: true,
      uncommitted: true,
    });
    // A digest is as long as a page is wide, and its first characters name it.
    expect(revisionOf(`sha256:410397c${"0".repeat(57)}`)).toEqual({
      name: "sha256:410397c",
      commit: true,
      uncommitted: false,
    });
    expect(revisionOf("sha256:410397c").commit).toBe(false);
    // So does a whole commit, alone or among the words of an older record.
    const whole = "845afea1b2c3d4e5f60718293a4b5c6d7e8f9012";
    expect(revisionOf(`${whole}, uncommitted`)).toEqual({
      name: "845afea",
      commit: true,
      uncommitted: true,
    });
    expect(revisionOf(`tree ${whole}`)).toEqual({
      name: "tree 845afea",
      commit: false,
      uncommitted: false,
    });
    expect(revisionOf("CI 24681012141 / 9190084ef").name).toBe("CI 24681012141 / 9190084ef");
    expect(revisionOf("working diff A")).toEqual({
      name: "working diff A",
      commit: false,
      uncommitted: false,
    });
  });
});

describe("what the inspection counted", () => {
  it("counts the criteria, the plan and the review, and nothing in a record it did not recognize", () => {
    const { records } = goldens.expire;
    expect(counted(records.requirements)).toEqual({ criteria: 2 });
    // The plan has five lines under Evidence: four entries and a note written by hand,
    // which is not an entry.
    expect(counted(records.plan)).toEqual({ milestones: 2, items: 6 });
    expect(counted(records.execution)).toEqual({ entries: 5 });
    expect(counted(records.review)).toEqual({ evaluations: 2, findings: 2 });
    expect(counted(records.research)).toEqual({});
    const { research } = goldens.rotate.records;
    expect(counted(research)).toEqual({ recommendations: 5, openPoints: 2 });
    const answered = research.recommendations.map((rec) => ({ ...rec, waits: false }));
    expect(counted({ ...research, recommendations: answered })).toEqual({ recommendations: 5 });
    expect(counted({ ...research, state: "partial" })).toEqual({});
    expect(counted(goldens.legacy.records.requirements)).toEqual({});
  });

  it("counts nothing in partial requirements or a partial plan, and no evaluation in a review without one", () => {
    const spec = copy(goldens.expire);
    spec.records.requirements.state = "partial";
    spec.records.plan.state = "partial";
    expect(counted(spec.records.requirements)).toEqual({});
    expect(counted(spec.records.plan)).toEqual({});
    Object.assign(spec.records.review, { state: "partial", evaluations: [], findings: [] });
    expect(counted(spec.records.review)).toEqual({ evaluations: 0, findings: 0 });
    spec.records.review.state = "invalid";
    expect(counted(spec.records.review)).toEqual({});
  });

  it("finds the milestone of an item", () => {
    expect(milestoneOf("M05.VAL03")).toBe("M05");
    expect(milestoneOf("M12.CLOSE01")).toBe("M12");
  });
});
