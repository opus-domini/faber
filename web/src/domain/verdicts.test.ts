import { describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../testing/test-goldens";
import {
  decisionsOn,
  deferredAt,
  evaluationOf,
  findingsAt,
  firstOf,
  judgementOf,
  limitsOf,
  repairsOf,
  runsOf,
  type FindingsAt,
} from "./verdicts";

const expire = goldens.expire;
const [first, second] = expire.records.review.evaluations;

const idsAt = ({ raised, kept, resolved }: FindingsAt) =>
  [raised, kept, resolved].map((found) => found.map(({ id }) => id));

describe("the findings of an evaluation", () => {
  it("are those it raised, those it kept open and those it resolved", () => {
    expect(idsAt(findingsAt(expire, first!))).toEqual([["REV-001", "REV-002"], [], []]);
    expect(idsAt(findingsAt(expire, second!))).toEqual([[], ["REV-002"], ["REV-001"]]);
  });

  it("are the ones of the evaluation the address names", () => {
    expect(evaluationOf(expire, "EVAL-002")).toBe(second);
    expect(evaluationOf(expire, "EVAL-404")).toBeUndefined();
  });
});

describe("the story of a finding", () => {
  it("gives what each later evaluation decided, the latest first", () => {
    const spec = copy(expire);
    const { evaluations } = spec.records.review;
    evaluations.push({
      ...evaluations[1]!,
      id: "EVAL-003",
      decisions: [{ word: "Resolved", ids: ["REV-002"], text: "Renamed.", line: 90, sources: [] }],
    });
    expect(decisionsOn(spec, "REV-002").map((d) => [d.evaluation.id, d.decision.word])).toEqual([
      ["EVAL-003", "Resolved"],
      ["EVAL-002", "Partial"],
    ]);
    expect(decisionsOn(spec, "REV-404")).toEqual([]);
  });

  it("names the entries that settled an item for it, and none that failed", () => {
    const spec = copy(expire);
    const [entry, failed] = spec.records.execution.events;
    entry!.outcomes = [{ ...entry!.outcomes[0]!, word: "Done", findings: ["REV-001"] }];
    failed!.outcomes = [{ ...failed!.outcomes[0]!, word: "Failed", findings: ["REV-001"] }];
    expect(repairsOf(spec, "REV-001").map((e) => e.id)).toEqual([entry!.id]);
    expect(repairsOf(spec, "REV-002")).toEqual([]);
  });
});

describe("what an evaluation does not cover", () => {
  it("adds the limits of the evaluations its carried results rest on", () => {
    expect(limitsOf(expire, first!)).toEqual([
      { text: "The mobile client was read and not run.", evaluation: "EVAL-001" },
    ]);
    expect(limitsOf(expire, second!)).toEqual([
      { text: "One region, with `now` fixed.", evaluation: "EVAL-002" },
      { text: "The mobile client was read and not run.", evaluation: "EVAL-001" },
    ]);
  });

  it("says the same words once, from the newest evaluation", () => {
    const spec = copy(expire);
    const [older, latest] = spec.records.review.evaluations;
    older!.limits = [...latest!.limits, "Nobody checked macOS."];
    expect(limitsOf(spec, latest!)).toEqual([
      { text: "One region, with `now` fixed.", evaluation: "EVAL-002" },
      { text: "Nobody checked macOS.", evaluation: "EVAL-001" },
    ]);
  });

  it("leaves out an earlier evaluation that nothing rests on", () => {
    const spec = copy(expire);
    const latest = spec.records.review.evaluations[1]!;
    latest.results = latest.results.filter(({ word }) => word !== "Carried");
    expect(limitsOf(spec, latest).map((limit) => limit.evaluation)).toEqual(["EVAL-002"]);
  });

  it("lists the results it puts off", () => {
    expect(deferredAt(second!)).toEqual([]);
    const spec = copy(expire);
    const latest = spec.records.review.evaluations[1]!;
    latest.results[0]!.word = "Deferred";
    expect(deferredAt(latest).map(({ ids }) => ids)).toEqual([["AC-02"]]);
  });
});

describe("where a criterion stands", () => {
  it("names the evaluation that checked it, and not the one that carried it", () => {
    expect(judgementOf(expire, "AC-01")).toMatchObject({ word: "Passed", evaluation: "EVAL-001" });
    expect(judgementOf(expire, "AC-02")).toMatchObject({ word: "Passed", evaluation: "EVAL-002" });
    expect(judgementOf(expire, "AC-09")).toBeUndefined();
  });
});

describe("the runs of IDs", () => {
  it("are compact for three in a row and more, within one family", () => {
    expect(runsOf(["AC-01", "AC-02", "AC-03", "AC-05", "AC-06", "NAC-07"])).toEqual([
      "AC-01–AC-03",
      "AC-05",
      "AC-06",
      "NAC-07",
    ]);
    expect(runsOf([])).toEqual([]);
    expect(["AC-01–AC-03", "AC-05"].map(firstOf)).toEqual(["AC-01", "AC-05"]);
  });
});
