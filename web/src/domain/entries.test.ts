import { describe, expect, it } from "vite-plus/test";
import type { Event, Outcome } from "../api.gen";
import {
  aboutItem,
  correctsOf,
  findingsOf,
  groupsOf,
  itemsOf,
  superseded,
  tallyOf,
  wordsAcross,
  wordsOf,
} from "./entries";
import { goldens } from "../testing/test-goldens";

const { execution, plan } = goldens.expire.records;
const items = [...plan.items, ...plan.final];
const entry = (id: string) => execution.events.find((event) => event.id === id)!;

function write(...lines: Partial<Outcome>[]): Event {
  const outcomes = lines.map((line, i) => ({
    word: "Passed",
    ids: [],
    findings: [],
    entries: [],
    text: "",
    line: i,
    ...line,
  }));
  return { ...entry("EV-001"), id: "EV-099", outcomes };
}

describe("the lines of an entry", () => {
  it("name items, findings, milestones and entries once each", () => {
    const written = write(
      { word: "Reopened", ids: ["M01.VAL01", "M02.TASK01"], findings: ["REV-001"] },
      { word: "Also reopened", ids: ["M01.CLOSE01", "FINAL01"] },
      { word: "Observed", ids: ["M03", "M01.VAL01"], findings: ["REV-001", "REV-002"] },
      { word: "Corrects", entries: ["EV-001"] },
    );
    expect(itemsOf(written)).toEqual(["M01.VAL01", "M02.TASK01", "M01.CLOSE01", "FINAL01"]);
    expect(groupsOf(written)).toEqual(["M01", "M02", "FINAL", "M03"]);
    expect(findingsOf(written)).toEqual(["REV-001", "REV-002"]);
    expect(correctsOf(written)).toEqual(["EV-001"]);
    expect(wordsOf(written)).toEqual(["Reopened", "Observed", "Corrects"]);
  });

  it("are about an item only when they name it", () => {
    expect(aboutItem(entry("EV-003"), "M01.VAL01").map(({ word }) => word)).toEqual([
      "Passed",
      "Limit",
    ]);
    expect(aboutItem(entry("EV-003"), "M01.TASK01")).toEqual([]);
  });

  it("count the items each word settles, and leave out what settles nothing", () => {
    expect(tallyOf(entry("EV-003"))).toEqual([{ word: "Passed", count: 2 }]);
    expect(tallyOf(entry("EV-005"))).toEqual([]);
    expect(tallyOf(write({ ids: ["M01.VAL01", "M01.VAL02"] }, { ids: ["M01.VAL01"] }))).toEqual([
      { word: "Passed", count: 2 },
    ]);
  });
});

describe("the words about some items", () => {
  it("count each entry once, the most frequent first", () => {
    // EV-001 also marks a task, which is not among the items.
    expect(wordsAcross(execution.events, ["M01.VAL01"])).toEqual([
      { word: "Passed", count: 2 },
      { word: "Reopened", count: 1 },
      { word: "Limit", count: 1 },
    ]);
    expect(wordsAcross(execution.events, ["M01.VAL01", "M01.CLOSE01"])[0]).toEqual({
      word: "Passed",
      count: 2,
    });
    expect(wordsAcross(execution.events, [])).toEqual([]);
  });
});

describe("an entry that later ones replaced", () => {
  it("has no mark and no limit that rests on it", () => {
    const past = execution.events.filter((event) => superseded(event, items, execution.limits));
    expect(past.map(({ id }) => id)).toEqual(["EV-002"]);
  });

  it("still counts while one of its limits stands", () => {
    const moved = items.map((item) => ({ ...item, entry: "EV-009" }));
    expect(superseded(entry("EV-003"), moved, execution.limits)).toBe(false);
    expect(superseded(entry("EV-003"), moved, [])).toBe(true);
  });

  it("is never an observation, which settles nothing", () => {
    expect(superseded(entry("EV-005"), items, [])).toBe(false);
  });
});
