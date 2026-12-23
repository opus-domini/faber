import { describe, expect, it } from "vite-plus/test";
import { item, lookOf } from "./states";

describe("the states", () => {
  it.each([
    ["PASS", "green", "circle-check"],
    ["FAIL", "red", "circle-x"],
    ["APPROVED", "green", "circle-check"],
    ["CHANGES_REQUESTED", "amber", "rotate-ccw"],
    ["BLOCKED", "red", "ban"],
    ["Reopened", "amber", "rotate-ccw"],
    ["Failed", "amber", "circle-x"],
  ])("color the judgement %s in %s with the icon %s", (token, tone, icon) => {
    expect(lookOf(token)).toEqual({ tone, icon });
  });

  it.each([
    ["Done", "check"],
    ["Passed", "check"],
    ["RESOLVED", "check"],
    ["PARTIAL", "clock"],
    ["DEFERRED", "clock"],
    ["MISSING", "triangle-alert"],
    ["PENDING", "circle"],
    ["OPEN", "circle"],
    ["recognized", "check"],
    ["partial", "clock"],
    ["absent", "circle"],
    ["unrecognized", "circle"],
  ])("leave %s in grey, with the icon %s", (token, icon) => {
    expect(lookOf(token)).toEqual({ tone: "grey", icon });
  });

  it.each(["invalid", "unreadable"])("keep red for the fault of a record that is %s", (token) => {
    expect(lookOf(token).tone).toBe("red");
  });

  it("give a token outside the table the grey of an open state", () => {
    expect(lookOf("WITHDRAWN")).toEqual({ tone: "grey", icon: "circle" });
    expect(lookOf("pass")).toEqual({ tone: "grey", icon: "circle" });
  });

  it("leave every state of an item in grey", () => {
    expect(new Set(Object.values(item).map((look) => look.tone))).toEqual(new Set(["grey"]));
  });
});
