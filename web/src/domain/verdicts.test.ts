import { describe, expect, it } from "vite-plus/test";
import type { Result } from "../api.gen";
import { copy, goldens } from "../testing/test-goldens";
import { findingIDs, openAt, raisedIn, resolvedAt, resultsOf, sinceOf } from "./verdicts";

const expire = goldens.expire;

describe("the findings of an evaluation", () => {
  it("are open with what became of each later: its resolution, or else the last decision", () => {
    expect(
      openAt(expire, 0).map((f) => [
        f.id,
        f.finding?.severity,
        f.decision,
        f.after?.number,
        f.after?.decision.status,
      ]),
    ).toEqual([
      ["REV-001", "MAJOR", undefined, 2, "RESOLVED"],
      ["REV-002", "MINOR", undefined, 2, "PARTIAL"],
    ]);
  });

  it("stay open with the decision the evaluation wrote when it is not a resolution", () => {
    expect(openAt(expire, 1).map((f) => [f.id, f.decision?.status, f.after])).toEqual([
      ["REV-002", "PARTIAL", undefined],
    ]);
    expect(resolvedAt(expire, 1).map((f) => [f.id, f.finding?.title, f.decision?.status])).toEqual([
      ["REV-001", "A confirmation during the sweep loses its seat", "RESOLVED"],
    ]);
    expect(resolvedAt(expire, 0)).toEqual([]);
  });

  it("take a later resolution over a later decision that kept the finding open", () => {
    const spec = copy(expire);
    const [first, second, third] = spec.records.review.evaluations;
    second!.decisions = [
      { id: "REV-001", status: "OPEN", text: "Not yet.", sources: [], line: 40 },
    ];
    second!.open = ["REV-001", "REV-002"];
    third!.decisions = [
      { id: "REV-001", status: "RESOLVED", text: "Fixed.", sources: [], line: 60 },
      { id: "REV-002", status: "PARTIAL", text: "Half.", sources: [], line: 61 },
    ];
    expect(first!.open).toEqual(["REV-001", "REV-002"]);
    expect(openAt(spec, 0).map((f) => [f.id, f.after?.number, f.after?.decision.status])).toEqual([
      ["REV-001", 3, "RESOLVED"],
      ["REV-002", 3, "PARTIAL"],
    ]);
    expect(openAt(spec, 1).map((f) => [f.id, f.decision?.status])).toEqual([
      ["REV-001", "OPEN"],
      ["REV-002", undefined],
    ]);
  });

  it("keep a resolution whose finding the review does not describe", () => {
    const spec = copy(expire);
    spec.records.review.evaluations[1]!.decisions.push({
      id: "REV-404",
      status: "RESOLVED",
      text: "",
      line: 50,
      sources: [],
    });
    expect(resolvedAt(spec, 1).at(-1)).toMatchObject({ id: "REV-404", finding: undefined });
  });
});

describe("the results of an evaluation", () => {
  const result = (id: string, status: string): Result => ({
    id,
    status,
    text: "",
    sources: [],
    line: 1,
  });

  it("count the passes, the failures and the deferrals in that order, whatever order they come in", () => {
    const results = [
      result("AC-01", "DEFERRED"),
      result("AC-02", "PASS"),
      result("AC-03", "FAIL"),
      result("AC-04", "FAIL"),
      result("AC-05", "PASS"),
    ];
    const shown = resultsOf(results);
    expect(shown.tallies).toEqual([
      { status: "PASS", count: 2 },
      { status: "FAIL", count: 2 },
      { status: "DEFERRED", count: 1 },
    ]);
    expect(shown.notPassing.map((r) => r.id)).toEqual(["AC-01", "AC-03", "AC-04"]);
    // A status of no known rank comes last, in the order it comes.
    expect(
      resultsOf([result("AC-01", "PENDING"), result("AC-02", "FAIL"), result("AC-03", "BLOCKED")])
        .tallies,
    ).toEqual([
      { status: "FAIL", count: 1 },
      { status: "PENDING", count: 1 },
      { status: "BLOCKED", count: 1 },
    ]);
    expect(shown.passes.map((r) => r.id)).toEqual(["AC-02", "AC-05"]);
  });

  it("have no tally of passes when none passes", () => {
    expect(resultsOf([result("AC-01", "PENDING")]).tallies).toEqual([
      { status: "PENDING", count: 1 },
    ]);
    expect(resultsOf([]).tallies).toEqual([]);
  });
});

describe("what an evaluation changed", () => {
  it("compares with the last completed evaluation, and never with a pending one", () => {
    const spec = copy(goldens.expire);
    const { evaluations } = spec.records.review;
    evaluations.splice(1, 0, { ...evaluations[2]!, id: "EVAL-PENDING", line: 40 });
    const since = sinceOf(spec, 2)!;
    expect(since.before.evaluation.id).toBe("EVAL-001");
    expect(since.changed.map((c) => [c.id, c.was?.status, c.now.status])).toEqual([
      ["AC-02", "FAIL", "PASS"],
    ]);
    expect(since.kept).toBe(1);
    expect(sinceOf(spec, 1)).toBeUndefined();
    expect(sinceOf(spec, 0)).toBeUndefined();
  });

  it("counts a criterion the evaluation before did not judge as changed", () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations[0]!.results.shift();
    expect(sinceOf(spec, 1)!.changed.map((c) => [c.id, c.was])).toContainEqual([
      "AC-01",
      undefined,
    ]);
  });
});

it("finds the evaluation that describes a finding, or the first that leaves it open", () => {
  const spec = copy(goldens.expire);
  expect(raisedIn(spec, "REV-002")?.number).toBe(1);
  spec.records.review.findings = [];
  spec.records.review.evaluations[0]!.open = ["REV-001"];
  expect(raisedIn(spec, "REV-002")?.number).toBe(2);
  expect(raisedIn(spec, "REV-404")).toBeUndefined();
  expect(findingIDs(spec)).toEqual(["REV-001", "REV-002"]);
});
