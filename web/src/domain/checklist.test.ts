import { describe, expect, it } from "vite-plus/test";
import type { Item } from "../api.gen";
import {
  entriesOf,
  filterCounts,
  groupsOf,
  historyOf,
  kindOf,
  latestResult,
  placeOf,
  shown,
  stateOf,
  waits,
} from "./checklist";
import { copy, goldens } from "../testing/test-goldens";

const plan = goldens.expire.records.plan;
const reopenings = goldens.expire.summary.reopenings;

function at(id: string, items: Item[] = plan.items): Item {
  const found = items.find((item) => item.id === id);
  expect(found, id).toBeDefined();
  return found!;
}

const ids = (items: Item[]) => items.map((item) => item.id);

describe("the kind of an item", () => {
  it("is the word between the milestone and the number", () => {
    expect(kindOf("M01.TASK01")).toBe("TASK");
    expect(kindOf("M12.VAL103")).toBe("VAL");
    expect(kindOf("M02.CLOSE01")).toBe("CLOSE");
  });
});

describe("the waiting of a closure check", () => {
  it("holds while a task or a validation of its milestone is open", () => {
    expect(at("M02.VAL01").checked).toBe(false);
    expect(waits(at("M02.CLOSE01"), plan.items)).toBe(true);
  });

  it("ends when every task and validation of its milestone is marked", () => {
    const items = plan.items.map((item) =>
      item.id === "M02.VAL01" ? { ...item, checked: true } : item,
    );
    expect(waits(at("M02.CLOSE01", items), items)).toBe(false);
    expect(stateOf(at("M02.CLOSE01", items), items, reopenings)).toBe("open");
  });

  it("never holds for a marked check, for an item that is not a closure check, or for another milestone", () => {
    expect(waits(at("M01.CLOSE01"), plan.items)).toBe(false);
    expect(waits(at("M02.VAL01"), plan.items)).toBe(false);
    const items = [
      ...plan.items,
      {
        id: "M03.CLOSE01",
        phase: "",
        text: "Close.",
        line: 60,
        checked: false,
        mark: 0,
        criteria: [],
        impacts: [],
      },
    ];
    expect(waits(at("M03.CLOSE01", items), items)).toBe(false);
  });

  it("is not the state of a closure check that was reopened", () => {
    expect(stateOf(at("M02.CLOSE01"), plan.items, reopenings)).toBe("waiting");
    expect(stateOf(at("M02.CLOSE01"), plan.items, { ...reopenings, "M02.CLOSE01": 1 })).toBe(
      "reopened",
    );
  });
});

describe("the state of an item", () => {
  it("is marked for a marked item, reopened or not", () => {
    expect(reopenings["M01.VAL01"]).toBe(1);
    expect(stateOf(at("M01.VAL01"), plan.items, reopenings)).toBe("marked");
  });

  it("is open for an open item that waits for nothing and was never reopened", () => {
    expect(stateOf(at("M02.VAL01"), plan.items, reopenings)).toBe("open");
  });
});

describe("the filter of the checklist", () => {
  it("keeps every item, the open ones, or the reopened ones, in their order", () => {
    expect(ids(shown(plan.items, undefined, reopenings))).toEqual(ids(plan.items));
    expect(ids(shown(plan.items, "open", reopenings))).toEqual(["M02.VAL01", "M02.CLOSE01"]);
    expect(ids(shown(plan.items, "reopened", reopenings))).toEqual(["M01.VAL01"]);
  });

  it("counts what each choice holds", () => {
    expect(filterCounts(plan.items, reopenings)).toEqual({ all: 6, open: 2, reopened: 1 });
    expect(filterCounts([], reopenings)).toEqual({ all: 0, open: 0, reopened: 0 });
  });

  it("leaves each kind its counts when it hides the items of the kind", () => {
    const items = plan.items.filter((item) => item.id.startsWith("M02."));
    const groups = groupsOf(items, shown(items, "open", reopenings));
    expect(groups.map((g) => [g.kind, ids(g.items), g.marked, g.total])).toEqual([
      ["TASK", [], 1, 1],
      ["VAL", ["M02.VAL01"], 0, 1],
      ["CLOSE", ["M02.CLOSE01"], 0, 1],
    ]);
  });

  it("gives no group to a kind the milestone does not have", () => {
    const items = plan.items.filter((item) => item.id === "M02.TASK01");
    expect(groupsOf(items, items).map((g) => g.kind)).toEqual(["TASK"]);
  });
});

describe("the detail of an item", () => {
  it("lists the entries that name the item, in record order", () => {
    expect(
      entriesOf("M01.VAL01", goldens.expire.records.execution.events).map((e) => [
        e.line,
        e.action,
      ]),
    ).toEqual([
      [25, "Completed"],
      [33, "Reopened"],
      [41, "Completed"],
    ]);
    expect(entriesOf("M02.VAL01", goldens.expire.records.execution.events)).toEqual([]);
  });

  it("traces corrections back to the affected items, even if the file places them above newer groups", () => {
    const events = copy(goldens.expire).records.execution.events;
    events.push({
      ...events[0]!,
      id: "EV-006",
      line: 43,
      ids: [],
      corrects: "EV-001",
      action: "Corrected",
    });
    expect(entriesOf("M01.TASK01", events).map((e) => e.id)).toEqual(["EV-001", "EV-006"]);
    expect(entriesOf("M02.TASK01", events).map((e) => e.id)).toEqual(["EV-004"]);
  });

  it("gives a criterion the result of the latest completed evaluation, with its revision", () => {
    expect(latestResult(goldens.expire, "AC-02")).toEqual({
      status: "PASS",
      revision: "d4e5f6a",
      evaluation: 2,
    });
    expect(latestResult(goldens.expire, "AC-09")).toBeUndefined();
  });

  it("gives no result before a completed evaluation", () => {
    const spec = copy(goldens.expire);
    spec.summary.latest = -1;
    expect(latestResult(spec, "AC-02")).toBeUndefined();
  });

  it("splits the history of an item at the entry that says where it stands", () => {
    const item = plan.items.find((each) => each.id === "M01.VAL01")!;
    const entries = entriesOf(item.id, goldens.expire.records.execution.events);
    const at = (history: ReturnType<typeof historyOf>) => [
      history.now.map((entry) => entry.line),
      history.earlier.map((entry) => entry.line),
    ];
    // A marked item stands at its last completion, and an open one at its last
    // reopening with what came after it.
    expect(at(historyOf(item, entries))).toEqual([[41], [33, 25]]);
    expect(at(historyOf({ ...item, checked: false }, entries))).toEqual([[33, 41], [25]]);
    // An entry the view keeps stands with the one of now, in record order.
    expect(at(historyOf(item, entries, (entry) => entry.action === "Reopened"))).toEqual([
      [33, 41],
      [25],
    ]);
    // Without a completion or a reopening, the last entry is the one of now.
    const observed = entries.map((entry) => ({ ...entry, action: "Observed" }));
    expect(at(historyOf(item, observed))).toEqual([[41], [33, 25]]);
    expect(at(historyOf(item, []))).toEqual([[], []]);
  });

  it("places an item among the items shown, with the ones before and after it", () => {
    const open = shown(plan.items, "open", reopenings);
    expect(placeOf(plan.items, "M02.TASK01")).toEqual({
      index: 4,
      total: 6,
      previous: "M01.CLOSE01",
      next: "M02.VAL01",
    });
    expect(placeOf(open, "M02.VAL01")).toEqual({
      index: 1,
      total: 2,
      previous: undefined,
      next: "M02.CLOSE01",
    });
    expect(placeOf(open, "M01.TASK01")).toBeUndefined();
  });
});
