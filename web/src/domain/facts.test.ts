import { describe, expect, it } from "vite-plus/test";
import { counted, entryOf, locks, milestoneOf, revisionOf, shortRevision, standing } from "./facts";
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
    expect([now.evaluation.id, now.evaluation.verdict]).toEqual(["EVAL-002", "APPROVED"]);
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
    expect(counted(research)).toEqual({ recommendations: 4, openPoints: 1 });
    const answered = research.recommendations.map((rec) => ({ ...rec, answered_by: ["FR-01"] }));
    expect(counted({ ...research, recommendations: answered })).toEqual({ recommendations: 4 });
    expect(counted({ ...research, recommendations: [] })).toEqual({});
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

  it("shortens a revision that starts with a commit to the commit, and keeps one written in words whole", () => {
    expect(shortRevision("69872f5 on feat/latest: the fixes over 4a1663d")).toBe("69872f5");
    expect(shortRevision("working diff b5868b25a5ad")).toBe("working diff b5868b25a5ad");
    expect(shortRevision(`tree ${"a".repeat(40)} and ${"b".repeat(64)}`)).toBe(
      `tree aaaaaaa and ${"b".repeat(12)}…`,
    );
    expect(shortRevision("working diff A on d96b230")).not.toBe(
      shortRevision("working diff B on d96b230"),
    );
    expect(shortRevision("Guide diff A, final pass")).toBe("Guide diff A, final pass");
    expect(shortRevision("f0254f2")).toBe("f0254f2");
    expect(shortRevision("`f0254f2` on `feat/latest`, ten commits over `main`")).toBe("f0254f2");
    expect(shortRevision("``a1b2c3d``")).toBe("a1b2c3d");
    expect(shortRevision("a`b")).toBe("a`b");
    expect(shortRevision("`M05` working diff")).toBe("M05 working diff");
    expect(shortRevision("")).toBe("");
    expect(shortRevision("0c84b18ae18411276fb6deb4142f975715f6778e on feat/x, five commits")).toBe(
      "0c84b18",
    );
    expect(shortRevision("`b5868b25a5ad`")).toBe("b5868b2");
    expect(shortRevision("0c84b18ae18411276fb6deb4142f975715f6778e0")).toBe(
      "0c84b18ae18411276fb6deb4142f975715f6778e0",
    );
    expect(shortRevision("working-diff")).toBe("working-diff");
  });

  it("finds the milestone of an item", () => {
    expect(milestoneOf("M05.VAL03")).toBe("M05");
    expect(milestoneOf("M12.CLOSE01")).toBe("M12");
  });
});
