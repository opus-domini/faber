import { describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../testing/test-goldens";
import { actionsOf, rangesOf, storyOf } from "./story";

describe("the story of a spec", () => {
  it("groups by day, then by record, and keeps what has no date for the end", () => {
    const days = storyOf(goldens.expire);
    expect(days.map((day) => day.date)).toEqual(["2026-12-15", "2026-12-16", "2026-12-17", ""]);
    expect(days[0]!.choices).toEqual([{ record: "requirements", ids: ["DEC-01"] }]);
    expect(days[0]!.entries).toHaveLength(5);
    expect(days[1]!.evaluations.map((e) => e.number)).toEqual([2]);
    expect(days[3]!.evaluations.map((e) => e.evaluation.id)).toEqual(["EVAL-001"]);
  });

  it("orders the days by their date, whatever the order the records write them in", () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[4]!.date = "2026-12-14";
    expect(storyOf(spec)[0]).toMatchObject({ date: "2026-12-14", entries: [{ id: "EV-005" }] });
  });

  it("leaves out a choice whose date is a word", () => {
    const spec = copy(goldens.expire);
    spec.records.requirements.choices.forEach((c) => (c.fields = { Date: "Before release" }));
    expect(storyOf(spec).flatMap((day) => day.choices)).toEqual([]);
  });
});

it("folds only the IDs that follow each other in one family", () => {
  const run = (first: string, last = first) => ({ first, last });
  expect(rangesOf(["DEC-01", "DEC-02", "DEC-04", "AMD-05", "AMD-06"])).toEqual([
    run("DEC-01", "DEC-02"),
    run("DEC-04"),
    run("AMD-05", "AMD-06"),
  ]);
  expect(rangesOf(["EV-099", "EV-100"])).toEqual([run("EV-099", "EV-100")]);
  expect(rangesOf([])).toEqual([]);
});

it("counts the entries of each action, the most frequent first", () => {
  expect(actionsOf(goldens.expire.records.execution.events)).toEqual([
    { action: "Completed", count: 3 },
    { action: "Reopened", count: 1 },
    { action: "Observed", count: 1 },
  ]);
});
