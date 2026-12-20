import { describe, expect, it } from "vite-plus/test";
import {
  evidenceSearch,
  listSearch,
  planSearch,
  readSearch,
  reviewSearch,
  traceSearch,
} from "./search";

describe("the query of a view", () => {
  it("keeps a line that is a whole number from 1, as a number or as text", () => {
    expect(readSearch({ line: 9 })).toEqual({ line: 9 });
    expect(readSearch({ line: "61" })).toEqual({ line: 61 });
    for (const line of [0, -1, 1.5, "x", "", null, true]) {
      expect(readSearch({ line })).toEqual({});
    }
  });

  it("reads the source as asked by true or 1, and leaves it out otherwise", () => {
    expect(readSearch({ source: true })).toEqual({ source: true });
    expect(readSearch({ source: 1 })).toEqual({ source: true });
    expect(readSearch({ source: "1" })).toEqual({ source: true });
    expect(readSearch({ source: false })).toEqual({});
    expect(readSearch({ source: "yes" })).toEqual({});
  });

  it("keeps a filter the view knows and leaves out any other", () => {
    expect(planSearch({ m: "M02", item: "M02.VAL01", filter: "reopened" })).toEqual({
      m: "M02",
      item: "M02.VAL01",
      filter: "reopened",
    });
    expect(planSearch({ filter: "closed", m: "" })).toEqual({});
    expect(traceSearch({ ac: "AC-02", filter: "failing" })).toEqual({
      ac: "AC-02",
      filter: "failing",
    });
    expect(traceSearch({ filter: "open" })).toEqual({});
  });

  it("separates impact selection from criteria and their result filter", () => {
    expect(traceSearch({ impact: "IMP-02", ac: "AC-04", filter: "failing" })).toEqual({
      impact: "IMP-02",
    });
    expect(traceSearch({ group: "impacts", filter: "failing" })).toEqual({ group: "impacts" });
    expect(traceSearch({ impact: 1, group: "plan", ac: "AC-01" })).toEqual({ ac: "AC-01" });
  });

  it("reads an event by ID and an evaluation by line", () => {
    expect(evidenceSearch({ entry: "EV-002", phase: "ci", action: "Reopened" })).toEqual({
      entry: "EV-002",
      phase: "ci",
      action: "Reopened",
    });
    expect(reviewSearch({ rv: "EVAL-002", finding: "REV-002" })).toEqual({
      rv: "EVAL-002",
      finding: "REV-002",
    });
    expect(reviewSearch({ rv: "first", finding: 2 })).toEqual({});
  });

  it("drops empty filter values", () => {
    expect(evidenceSearch({ phase: "", action: "" })).toEqual({});
    expect(evidenceSearch({ phase: 2, action: null })).toEqual({});
  });
});

it("drops unknown table filters, malformed months, invalid pages and default settings", () => {
  expect(
    listSearch({
      month: "2026-13",
      review: "success",
      plan: "done",
      sort: "id",
      dir: "up",
      page: -1,
      size: 700,
    }),
  ).toEqual({});
  expect(listSearch({ month: "2026-1", page: 1, sort: "date", dir: "desc", size: "10" })).toEqual(
    {},
  );
  expect(
    listSearch({
      q: "chave",
      month: "2026-01",
      review: "pending",
      plan: "none",
      sort: "title",
      dir: "desc",
      size: "25",
      page: "2",
    }),
  ).toEqual({
    q: "chave",
    month: "2026-01",
    review: "pending",
    plan: "none",
    sort: "title",
    dir: "desc",
    size: 25,
    page: 2,
  });
});
