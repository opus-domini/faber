import { describe, expect, it } from "vite-plus/test";
import type { Event, Outcome } from "../api.gen";
import {
  aboutItem,
  answerTo,
  correctsOf,
  findingsOf,
  groupsOf,
  itemsOf,
  namedBy,
  sinceThen,
  superseded,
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

  it("name each item once under its milestone, in the order of the plan", () => {
    const written = write(
      { word: "Passed", ids: ["M02.VAL01", "FINAL01", "M01.CLOSE01"] },
      { word: "Done", ids: ["M01.TASK01", "M01.CLOSE01", "M01.TASK99"] },
      { word: "Observed", ids: ["M03"] },
      // A limit does not say what became of an item.
      { word: "Limit", ids: ["M01.VAL01"] },
    );
    expect(
      namedBy(written, items).map(({ group, items: own }) => [
        group,
        own.map(({ id, word, item }) => `${id} ${word}${item ? "" : " undeclared"}`),
      ]),
    ).toEqual([
      ["M01", ["M01.TASK01 Done", "M01.CLOSE01 Passed", "M01.TASK99 Done undeclared"]],
      ["M02", ["M02.VAL01 Passed"]],
      ["FINAL", ["FINAL01 Passed"]],
      ["M03", []],
    ]);
  });

  it("keep the order of the plan when one is named without an item", () => {
    const written = write({ word: "Observed", ids: ["FINAL01", "M02.VAL01", "M01"] });
    expect(namedBy(written, items).map(({ group }) => group)).toEqual(["M01", "M02", "FINAL"]);
  });

  it("have the word that settles an item, wherever the entry observes it", () => {
    const seen = { word: "Observed", ids: ["M01.VAL01"] };
    const passed = { word: "Passed", ids: ["M01.VAL01"] };
    for (const lines of [
      [seen, passed],
      [passed, seen],
    ]) {
      expect(namedBy(write(...lines), items)[0]!.items[0]!.word).toBe("Passed");
    }
  });
});

describe("what the later entries left of one", () => {
  const left = (id: string) => sinceThen(entry(id), execution.events, items);

  it("is every mark it gave, some of them, or none", () => {
    expect(left("EV-003")).toEqual({
      proves: { n: 2, total: 2 },
      open: { n: 0, total: 0 },
      correctedBy: [],
      repairedBy: [],
      replacedBy: [],
    });
    expect(left("EV-001")).toMatchObject({ proves: { n: 1, total: 2 }, replacedBy: [] });
    expect(left("EV-002")).toMatchObject({
      proves: { n: 0, total: 0 },
      open: { n: 0, total: 1 },
      repairedBy: ["EV-003"],
      replacedBy: [],
    });
    expect(left("EV-005")).toMatchObject({
      proves: { n: 0, total: 0 },
      open: { n: 0, total: 0 },
      replacedBy: [],
    });
  });

  it("names the entries its items rest on, in record order, when none says it repaired it", () => {
    const moved = items.map((item) => ({
      ...item,
      entry: item.id === "M01.VAL01" ? "EV-005" : item.id === "M01.CLOSE01" ? "EV-004" : item.entry,
    }));
    expect(sinceThen(entry("EV-003"), execution.events, moved)).toMatchObject({
      proves: { n: 0, total: 2 },
      replacedBy: ["EV-004", "EV-005"],
    });
  });

  // Each entry is the lines it writes and the entries it repairs, and each item
  // the entry it rests on and whether it is marked.
  const story = (
    entries: Record<string, [Partial<Outcome>[], string[]?]>,
    rests: Record<string, [string, boolean]>,
  ) => {
    const events = Object.entries(entries).map(([id, [lines, repairs = []]]) => ({
      ...write(...lines),
      id,
      repairs,
    }));
    const marks = Object.entries(rests).map(([id, [by, checked]]) => ({
      ...items[0]!,
      id,
      entry: by,
      checked,
    }));
    return {
      events,
      items: marks,
      of: (id: string) =>
        sinceThen(
          events.find((each) => each.id === id)!,
          events,
          marks,
        ),
    };
  };

  it("is still open for each item that nobody marked after a reopening", () => {
    const { events, of } = story(
      {
        "EV-001": [
          [
            { word: "Reopened", ids: ["M01.VAL01", "M01.VAL02"] },
            { word: "Also reopened", ids: ["M01.CLOSE01"] },
          ],
        ],
        "EV-002": [[{ word: "Passed", ids: ["M01.VAL01"] }], ["EV-001"]],
      },
      {
        "M01.VAL01": ["EV-002", true],
        "M01.VAL02": ["EV-001", false],
        "M01.CLOSE01": ["EV-001", false],
      },
    );
    expect(of("EV-001")).toMatchObject({
      proves: { n: 0, total: 0 },
      open: { n: 2, total: 3 },
      repairedBy: ["EV-002"],
      replacedBy: [],
    });
    expect(answerTo(events[0]!, "M01.VAL01", events)).toBe("EV-002");
    expect(answerTo(events[0]!, "M01.VAL02", events)).toBeUndefined();
  });

  it("counts apart the marks an entry gave and the items it saw fail", () => {
    const { of } = story(
      {
        "EV-001": [
          [
            { word: "Passed", ids: ["M01.VAL01"] },
            { word: "Failed", ids: ["M01.VAL02"] },
          ],
        ],
      },
      { "M01.VAL01": ["EV-001", true], "M01.VAL02": ["EV-001", false] },
    );
    expect(of("EV-001")).toMatchObject({
      proves: { n: 1, total: 1 },
      open: { n: 1, total: 1 },
    });
  });

  it("still waits for an item that failed again, and says so on both entries", () => {
    const { of } = story(
      {
        "EV-001": [[{ word: "Reopened", ids: ["M01.VAL01"] }]],
        "EV-002": [[{ word: "Failed", ids: ["M01.VAL01"] }]],
      },
      { "M01.VAL01": ["EV-002", false] },
    );
    expect(of("EV-001")).toMatchObject({ open: { n: 1, total: 1 }, replacedBy: [] });
    expect(of("EV-002")).toMatchObject({ open: { n: 1, total: 1 }, replacedBy: [] });
  });

  it("is still open for the item that failed after another one was marked", () => {
    const {
      events,
      items: own,
      of,
    } = story(
      {
        "EV-001": [[{ word: "Reopened", ids: ["M01.VAL01", "M01.VAL02"] }]],
        "EV-002": [[{ word: "Passed", ids: ["M01.VAL01"] }], ["EV-001"]],
        "EV-003": [[{ word: "Failed", ids: ["M01.VAL02"] }]],
      },
      { "M01.VAL01": ["EV-002", true], "M01.VAL02": ["EV-003", false] },
    );
    expect(of("EV-001")).toMatchObject({ open: { n: 1, total: 2 }, repairedBy: ["EV-002"] });
    expect(superseded(events[0]!, { events, limits: [] }, own)).toBe(false);
  });

  it("waits no more for an item that a later entry marked, even if that mark fell too", () => {
    const {
      events,
      items: own,
      of,
    } = story(
      {
        "EV-001": [[{ word: "Reopened", ids: ["M01.VAL01"] }]],
        "EV-002": [[{ word: "Passed", ids: ["M01.VAL01"] }], ["EV-001"]],
        "EV-003": [[{ word: "Reopened", ids: ["M01.VAL01"] }]],
      },
      { "M01.VAL01": ["EV-003", false] },
    );
    expect(of("EV-001")).toMatchObject({ open: { n: 0, total: 1 }, repairedBy: ["EV-002"] });
    expect(superseded(events[0]!, { events, limits: [] }, own)).toBe(true);
    expect(of("EV-003")).toMatchObject({ open: { n: 1, total: 1 } });
  });

  it("is answered for an item by the entry that marked it, not by one that observed it", () => {
    const { events } = story(
      {
        "EV-001": [[{ word: "Reopened", ids: ["M01.VAL01", "M01.VAL02"] }]],
        "EV-002": [
          [
            { word: "Passed", ids: ["M01.VAL01"] },
            { word: "Observed", ids: ["M01.VAL02"] },
          ],
          ["EV-001"],
        ],
        "EV-003": [[{ word: "Passed", ids: ["M01.VAL02"] }], ["EV-001"]],
      },
      { "M01.VAL01": ["EV-002", true], "M01.VAL02": ["EV-003", true] },
    );
    expect(answerTo(events[0]!, "M01.VAL01", events)).toBe("EV-002");
    expect(answerTo(events[0]!, "M01.VAL02", events)).toBe("EV-003");
  });

  it("claims no proof for an archived entry", () => {
    const { of } = story(
      { "EV-001": [[{ word: "Archived", ids: ["M01.VAL01", "M01.VAL02"] }]] },
      { "M01.VAL01": ["EV-001", true], "M01.VAL02": ["EV-002", false] },
    );
    expect(of("EV-001")).toMatchObject({
      proves: { n: 0, total: 0 },
      open: { n: 0, total: 0 },
      replacedBy: [],
    });
  });
});

describe("an entry that later ones replaced", () => {
  it("has no mark and no limit that rests on it", () => {
    const past = execution.events.filter((event) => superseded(event, execution, items));
    expect(past.map(({ id }) => id)).toEqual(["EV-002"]);
  });

  it("still counts while one of its limits stands", () => {
    const moved = items.map((item) => ({ ...item, entry: "EV-009" }));
    expect(superseded(entry("EV-003"), execution, moved)).toBe(false);
    expect(superseded(entry("EV-003"), { ...execution, limits: [] }, moved)).toBe(true);
  });

  it("is never an observation, which settles nothing", () => {
    expect(superseded(entry("EV-005"), { ...execution, limits: [] }, items)).toBe(false);
  });
});
