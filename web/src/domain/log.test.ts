import { describe, expect, it } from "vite-plus/test";
import type { Event } from "../api.gen";
import { choicesOf, earlierOn, logShown } from "./log";
import { goldens } from "../testing/test-goldens";

const events = goldens.expire.records.execution.events;
const ids = (shown: Event[]) => shown.map((event) => event.id);
const entry = (id: string) => events.find((event) => event.id === id)!;

describe("the filters of the evidence", () => {
  it("count the entries that write each word, in the order the record writes them", () => {
    expect(choicesOf(events, "action", {})).toEqual([
      { value: "Done", count: 2 },
      { value: "Passed", count: 2 },
      { value: "Reopened", count: 1 },
      { value: "Observed", count: 1 },
      { value: "Limit", count: 1 },
    ]);
  });

  it("count each choice under the other filters", () => {
    expect(choicesOf(events, "group", { action: "Done" })).toEqual([
      { value: "M01", count: 1 },
      { value: "M02", count: 1 },
      { value: "FINAL", count: 0 },
    ]);
  });

  it("hold an entry in each group it names, and the final checks last", () => {
    const shared = structuredClone(events);
    shared[4]!.outcomes[0]!.ids = ["FINAL", "M01"];
    expect(choicesOf(shared, "group", {})).toEqual([
      { value: "M01", count: 4 },
      { value: "M02", count: 1 },
      { value: "FINAL", count: 1 },
    ]);
    expect(ids(logShown(shared, { group: "FINAL" }))).toEqual(["EV-005"]);
    expect(ids(logShown(shared, { group: "M01" }))).toEqual([
      "EV-001",
      "EV-002",
      "EV-003",
      "EV-005",
    ]);
  });

  it("keep apart the entries that name a finding", () => {
    expect(choicesOf(events, "links", {})).toEqual([]);
    const named = structuredClone(events);
    named[2]!.outcomes[0]!.findings = ["REV-001"];
    expect(choicesOf(named, "links", {})).toEqual([{ value: "finding", count: 1 }]);
    expect(ids(logShown(named, { links: "finding" }))).toEqual(["EV-003"]);
  });

  it("keep the entries of one item, with a correction of one of them", () => {
    expect(ids(logShown(events, { item: "M01.TASK01" }))).toEqual(["EV-001"]);
    const corrected = structuredClone(events);
    const [line] = corrected[4]!.outcomes;
    corrected.push({
      ...corrected[4]!,
      id: "EV-006",
      outcomes: [{ ...line!, word: "Corrects", ids: [], entries: ["EV-001"] }],
    });
    expect(ids(logShown(corrected, { item: "M01.TASK01" }))).toEqual(["EV-001", "EV-006"]);
    expect(
      choicesOf(corrected, "action", { item: "M01.TASK01" }).map((c) => [c.value, c.count]),
    ).toEqual([
      ["Done", 1],
      ["Passed", 1],
      ["Reopened", 0],
      ["Observed", 0],
      ["Limit", 0],
      ["Corrects", 1],
    ]);
  });

  it("keep the entries both choices hold, in record order", () => {
    expect(ids(logShown(events, {}))).toEqual(ids(events));
    expect(ids(logShown(events, { action: "Passed" }))).toEqual(["EV-001", "EV-003"]);
    expect(ids(logShown(events, { action: "Done", group: "M02" }))).toEqual(["EV-004"]);
    expect(ids(logShown(events, { action: "Reopened", group: "M02" }))).toEqual([]);
  });
});

describe("the entries earlier on the items of an entry", () => {
  it("are those before it that name one of its items, newest first", () => {
    expect(ids(earlierOn(entry("EV-003"), events))).toEqual(["EV-002", "EV-001"]);
    expect(ids(earlierOn(entry("EV-001"), events))).toEqual([]);
    expect(ids(earlierOn(entry("EV-005"), events))).toEqual([]);
  });
});
