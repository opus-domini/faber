import { describe, expect, it } from "vite-plus/test";
import type { Spec } from "../api.gen";
import { copy, goldens } from "../testing/test-goldens";
import {
  fatesOf,
  findingsAt,
  firstOf,
  judgementOf,
  limitsOf,
  passedAfter,
  repairsOf,
  runsOf,
  storyOf,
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
});

describe("the repairs of a finding", () => {
  it("are the entries that settled an item for it, and none that failed", () => {
    const spec = copy(expire);
    const [entry, failed] = spec.records.execution.events;
    entry!.outcomes = [{ ...entry!.outcomes[0]!, word: "Done", findings: ["REV-001"] }];
    failed!.outcomes = [{ ...failed!.outcomes[0]!, word: "Failed", findings: ["REV-001"] }];
    expect(repairsOf(spec, "REV-001").map((e) => e.id)).toEqual([entry!.id]);
    expect(repairsOf(spec, "REV-002")).toEqual([]);
  });
});

// decided is the fixture with entries that repair REV-002 and evaluations that
// decide about it: the word of each, the last entry it read, and its sources.
function decided(repairs: string[], ...decisions: [string, string, string[]?][]): Spec {
  const spec = copy(expire);
  const { review, execution } = spec.records;
  for (const entry of execution.events) {
    entry.outcomes = repairs.includes(entry.id)
      ? [{ ...entry.outcomes[0]!, word: "Passed", findings: ["REV-002"] }]
      : [];
  }
  review.evaluations = [
    review.evaluations[0]!,
    ...decisions.map(([word, after, sources = []], i) => ({
      ...review.evaluations[1]!,
      id: `EVAL-00${i + 2}`,
      after,
      decisions: [{ word, ids: ["REV-002"], text: "", line: 90 + i, sources }],
    })),
  ];
  Object.assign(review.findings[1]!, {
    word: decisions.at(-1)?.[0] ?? "Open",
    evaluation: `EVAL-00${decisions.length + 1}`,
  });
  return spec;
}

const told = (spec: Spec) =>
  storyOf(spec, "REV-002").map((step) =>
    "repair" in step ? step.repair.map(({ id }) => id) : step.decision.word,
  );

describe("what happened to a finding", () => {
  it("puts each repair before the first decision that read it", () => {
    expect(
      told(decided(["EV-001", "EV-003", "EV-004"], ["Partial", "EV-002"], ["Resolved", "EV-005"])),
    ).toEqual([["EV-001"], "Partial", ["EV-003", "EV-004"], "Resolved"]);
    expect(told(decided(["EV-004"], ["Resolved", "EV-003"]))).toEqual(["Resolved", ["EV-004"]]);
  });

  it("asks the decision when an evaluation does not name the last entry it read", () => {
    expect(told(decided(["EV-001"], ["Open", ""], ["Resolved", ""]))).toEqual([
      "Open",
      ["EV-001"],
      "Resolved",
    ]);
    expect(told(decided(["EV-001", "EV-003"], ["Open", "", ["EV-001"]]))).toEqual([
      ["EV-001"],
      "Open",
      ["EV-003"],
    ]);
  });

  it("ends what a partial decision read at the last entry it rests on", () => {
    const repairs = ["EV-001", "EV-002", "EV-004"];
    expect(told(decided(repairs, ["Partial", "", ["EV-002"]], ["Resolved", ""]))).toEqual([
      ["EV-001", "EV-002"],
      "Partial",
      ["EV-004"],
      "Resolved",
    ]);
    // One that names no entry read what there was.
    expect(told(decided(repairs, ["Partial", ""]))).toEqual([repairs, "Partial"]);
  });

  it("is empty until something happens", () => {
    expect(told(decided([]))).toEqual([]);
  });
});

describe("where the findings stand now", () => {
  const stand = (spec: Spec) =>
    fatesOf(spec, spec.records.review.findings).map(({ state, evaluation, findings }) => [
      evaluation ?? state,
      ...findings.map(({ id }) => id),
    ]);

  it("parts what is open, what waits for an evaluation, and what each one resolved", () => {
    expect(stand(expire)).toEqual([
      ["open", "REV-002"],
      ["EVAL-002", "REV-001"],
    ]);
    expect(stand(decided(["EV-004"], ["Partial", "EV-003"]))[0]).toEqual(["repaired", "REV-002"]);
    expect(stand(decided(["EV-001"], ["Partial", "EV-003"]))[0]).toEqual(["open", "REV-002"]);
    expect(stand(decided([], ["Open", ""], ["Resolved", ""]))).toEqual([
      ["EVAL-003", "REV-002"],
      ["EVAL-002", "REV-001"],
    ]);
  });

  it("puts the worst first in each part", () => {
    const spec = copy(expire);
    const [major, minor] = spec.records.review.findings;
    const open = { word: "Open", evaluation: "EVAL-001" };
    spec.records.review.findings = [
      { ...minor!, ...open },
      { ...major!, ...open },
      { ...minor!, ...open, id: "REV-003", severity: "blocker" },
      { ...minor!, ...open, id: "REV-004", severity: "unheard" },
    ];
    expect(stand(spec)).toEqual([["open", "REV-003", "REV-001", "REV-002", "REV-004"]]);
  });
});

describe("a criterion that did not pass", () => {
  it("names the first evaluation after it that passed it", () => {
    expect(passedAfter(expire, first!, "AC-02")).toBe("EVAL-002");
    expect(passedAfter(expire, second!, "AC-02")).toBeUndefined();
    // A carried result checked nothing again.
    expect(passedAfter(expire, first!, "AC-01")).toBeUndefined();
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
