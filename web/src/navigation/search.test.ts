import { describe, expect, it } from "vite-plus/test";
import {
  evidenceAt,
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
    expect(evidenceSearch({ entry: "EV-002", group: "M01", action: "Reopened" })).toEqual({
      entry: "EV-002",
      group: "M01",
      action: "Reopened",
    });
    expect(reviewSearch({ rv: "EVAL-002" })).toEqual({ rv: "EVAL-002" });
    expect(reviewSearch({ rv: "first", finding: 2 })).toEqual({});
  });

  it("reviews one thing at a time: a finding, the list of them, or an evaluation", () => {
    expect(reviewSearch({ rv: "EVAL-001", finding: "REV-002", group: "findings" })).toEqual({
      finding: "REV-002",
    });
    expect(reviewSearch({ rv: "EVAL-001", group: "findings" })).toEqual({ group: "findings" });
    expect(reviewSearch({ rv: "EVAL-001", group: "evaluations" })).toEqual({ rv: "EVAL-001" });
    expect(reviewSearch({ group: "evaluations" })).toEqual({});
  });

  it("traces one thing at a time: a goal, a risk or an impact, or else the list of one kind", () => {
    expect(traceSearch({ goal: "G-01", risk: "RISK-01", group: "impacts" })).toEqual({
      goal: "G-01",
    });
    expect(traceSearch({ risk: "RISK-01", impact: "IMP-01", ac: "AC-01" })).toEqual({
      risk: "RISK-01",
    });
    expect(traceSearch({ group: "goals", ac: "AC-01" })).toEqual({ group: "goals" });
    expect(traceSearch({ group: "risks" })).toEqual({ group: "risks" });
    expect(traceSearch({ filter: "changed" })).toEqual({ filter: "changed" });
  });

  it("asks for the titles alone by true or 1", () => {
    expect(readSearch({ titles: "1", line: 9 })).toEqual({ titles: true, line: 9 });
    expect(readSearch({ titles: "yes" })).toEqual({});
  });

  it("reads each filter of the evidence, and changes one without losing the others", () => {
    const search = evidenceSearch({
      group: "M02",
      links: "finding",
      item: "M02.VAL01",
      order: "oldest",
    });
    expect(search).toEqual({
      group: "M02",
      links: "finding",
      item: "M02.VAL01",
      order: "oldest",
    });
    expect(evidenceSearch({ links: "all", order: "newest" })).toEqual({});
    expect(evidenceAt(search, { links: undefined, entry: "EV-009" })).toEqual({
      group: "M02",
      item: "M02.VAL01",
      order: "oldest",
      entry: "EV-009",
    });
  });

  it("drops empty filter values", () => {
    expect(evidenceSearch({ group: "", action: "" })).toEqual({});
    expect(evidenceSearch({ group: 2, action: null })).toEqual({});
  });
});

it("drops unknown table filters, malformed months, invalid pages and default settings", () => {
  expect(
    listSearch({
      month: "2026-13",
      review: "pending",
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
      review: "blocked",
      plan: "none",
      sort: "title",
      dir: "desc",
      size: "25",
      page: "2",
    }),
  ).toEqual({
    q: "chave",
    month: "2026-01",
    review: "blocked",
    plan: "none",
    sort: "title",
    dir: "desc",
    size: 25,
    page: 2,
  });
});
