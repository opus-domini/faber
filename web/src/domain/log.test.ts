import { describe, expect, it } from "vite-plus/test";
import type { Event } from "../api.gen";
import { actionsOf, choicesOf, earlierOn, logShown } from "./log";
import { goldens } from "../testing/test-goldens";

const events = goldens.expire.records.execution.events;
const lines = (shown: Event[]) => shown.map((event) => event.line);
const entry = (line: number) => events.find((event) => event.line === line)!;

describe("the filters of the evidence", () => {
  it("count every event, including observations", () => {
    const phases = choicesOf(events, "phase", {});
    const actions = choicesOf(events, "action", {});
    expect(phases).toEqual([
      { value: "local", count: 4 },
      { value: "ci", count: 1 },
    ]);
    expect(actions).toEqual([
      { value: "Completed", count: 3 },
      { value: "Reopened", count: 1 },
      { value: "Observed", count: 1 },
    ]);
  });

  it("count each choice under the other filter, so the counts add up to the rows shown", () => {
    const filter = { action: "Completed" };
    const phases = choicesOf(events, "phase", filter);
    expect(phases.map((c) => [c.value, c.count])).toEqual([
      ["local", 2],
      ["ci", 1],
    ]);
    expect(phases.reduce((sum, c) => sum + c.count, 0)).toBe(logShown(events, filter).length);
  });

  it("hold an observation in each group it names, and the final checks last", () => {
    const shared = structuredClone(events);
    const observation = shared.find((event) => event.action === "Observed")!;
    observation.group = "FINAL";
    observation.milestones = ["M01"];
    expect(choicesOf(shared, "group", {})).toEqual([
      { value: "M01", count: 4 },
      { value: "M02", count: 1 },
      { value: "FINAL", count: 1 },
    ]);
    expect(lines(logShown(shared, { group: "FINAL" }))).toEqual([82]);
    expect(lines(logShown(shared, { group: "M01" }))).toEqual([25, 33, 41, 82]);
  });

  it("keep apart the entries that name a finding and those that name no item", () => {
    const named = structuredClone(events);
    expect(choicesOf(named, "links", {})).toEqual([{ value: "no-item", count: 1 }]);
    named[2]!.findings = ["REV-001"];
    expect(choicesOf(named, "links", {})).toEqual([
      { value: "finding", count: 1 },
      { value: "no-item", count: 1 },
    ]);
    expect(lines(logShown(named, { links: "finding" }))).toEqual([41]);
    expect(lines(logShown(named, { links: "no-item" }))).toEqual([82]);
  });

  it("keep the entries of one item, with a correction of one of them", () => {
    expect(lines(logShown(events, { item: "M01.TASK01" }))).toEqual([25]);
    const corrected = structuredClone(events);
    corrected.push({ ...corrected[4]!, line: 95, id: "EV-006", corrects: "EV-001", ids: [] });
    expect(lines(logShown(corrected, { item: "M01.TASK01" }))).toEqual([25, 95]);
    expect(choicesOf(corrected, "action", { item: "M01.TASK01" }).map((c) => c.count)).toEqual([
      1, 0, 1,
    ]);
  });

  it("keep the entries both choices hold, in record order", () => {
    expect(lines(logShown(events, {}))).toEqual([25, 33, 41, 65, 82]);
    expect(lines(logShown(events, { action: "Reopened" }))).toEqual([33]);
    expect(lines(logShown(events, { action: "Completed", phase: "ci" }))).toEqual([41]);
    expect(lines(logShown(events, { action: "Reopened", phase: "ci" }))).toEqual([]);
    expect(lines(logShown(events, { action: "Observed" }))).toEqual([82]);
  });
});

describe("the entries earlier on the items of an entry", () => {
  it("are those before it that name one of its items, newest first", () => {
    expect(lines(earlierOn(entry(41), events))).toEqual([33, 25]);
    expect(lines(earlierOn(entry(25), events))).toEqual([]);
    expect(lines(earlierOn(entry(82), events))).toEqual([]);
  });
});

it("counts the entries of each action, the most frequent first", () => {
  expect(actionsOf(events)).toEqual([
    { action: "Completed", count: 3 },
    { action: "Reopened", count: 1 },
    { action: "Observed", count: 1 },
  ]);
});
