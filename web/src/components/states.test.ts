import { describe, expect, it } from "vite-plus/test";
import { lookOf, severityOf } from "./states";

describe("the states", () => {
  it.each([
    ["Completed", "green", "circle-check"],
    ["PASS", "green", "circle-check"],
    ["APPROVED", "green", "circle-check"],
    ["RESOLVED", "green", "circle-check"],
    ["recognized", "green", "circle-check"],
    ["Reopened", "amber", "rotate-ccw"],
    ["CHANGES_REQUESTED", "amber", "rotate-ccw"],
    ["DEFERRED", "amber", "clock"],
    ["PARTIAL", "amber", "clock"],
    ["partial", "amber", "clock"],
    ["FAIL", "red", "circle-x"],
    ["invalid", "red", "circle-x"],
    ["MISSING", "red", "triangle-alert"],
    ["BLOCKED", "red", "ban"],
    ["PENDING", "grey", "circle"],
    ["OPEN", "grey", "circle"],
    ["absent", "grey", "circle"],
    ["unrecognized", "grey", "circle"],
  ])("%s is %s with the icon %s", (token, tone, icon) => {
    expect(lookOf(token)).toEqual({ tone, icon });
  });

  it("give a token outside the table the grey of an open state", () => {
    expect(lookOf("WITHDRAWN")).toEqual({ tone: "grey", icon: "circle" });
    expect(lookOf("pass")).toEqual({ tone: "grey", icon: "circle" });
  });

  it("never give FAIL and DEFERRED one tone", () => {
    expect(lookOf("FAIL").tone).not.toBe(lookOf("DEFERRED").tone);
  });

  it.each([
    ["BLOCKER", "red"],
    ["MAJOR", "amber"],
    ["MINOR", "grey"],
    ["SUGGESTION", "grey"],
    ["CRITICAL", "grey"],
  ])("give the severity %s the flag in %s", (token, tone) => {
    expect(severityOf(token)).toEqual({ tone, icon: "flag" });
  });
});
