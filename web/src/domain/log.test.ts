import { describe, expect, it } from "vite-plus/test";
import type { Event } from "../api.gen";
import { choicesOf, earlierOn, logShown } from "./log";
import { goldens } from "../testing/test-goldens";

const events = goldens.expire.records.plan.events;
const lines = (shown: Event[]) => shown.map((event) => event.line);
const entry = (line: number) => events.find((event) => event.line === line)!;

describe("the filters of the evidence", () => {
  it("count every entry, the one outside the form under no phase and no action", () => {
    const phases = choicesOf(events, "phase", {});
    const actions = choicesOf(events, "action", {});
    expect(phases).toEqual({
      all: 5,
      choices: [
        { value: "local", count: 3 },
        { value: "ci", count: 1 },
        { value: "", count: 1 },
      ],
    });
    expect(actions).toEqual({
      all: 5,
      choices: [
        { value: "Completed", count: 3 },
        { value: "Reopened", count: 1 },
        { value: "", count: 1 },
      ],
    });
  });

  it("count each choice under the other filter, so the counts add up to the rows shown", () => {
    const filter = { action: "Completed" };
    const phases = choicesOf(events, "phase", filter);
    expect(phases.choices.map((c) => [c.value, c.count])).toEqual([
      ["local", 2],
      ["ci", 1],
      ["", 0],
    ]);
    expect(phases.all).toBe(logShown(events, filter).length);
    expect(phases.choices.reduce((sum, c) => sum + c.count, 0)).toBe(phases.all);
  });

  it("keep the entries both choices hold, in record order", () => {
    expect(lines(logShown(events, {}))).toEqual([44, 46, 48, 50, 51]);
    expect(lines(logShown(events, { action: "Reopened" }))).toEqual([46]);
    expect(lines(logShown(events, { action: "Completed", phase: "ci" }))).toEqual([48]);
    expect(lines(logShown(events, { action: "Reopened", phase: "ci" }))).toEqual([]);
    expect(lines(logShown(events, { action: "" }))).toEqual([51]);
  });
});

describe("the entries earlier on the items of an entry", () => {
  it("are those before it that name one of its items, newest first", () => {
    expect(lines(earlierOn(entry(48), events))).toEqual([46, 44]);
    expect(lines(earlierOn(entry(44), events))).toEqual([]);
    expect(lines(earlierOn(entry(51), events))).toEqual([]);
  });
});
