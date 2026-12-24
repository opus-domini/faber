import { describe, expect, it } from "vite-plus/test";
import { item, lookOf, resultLook, severityTone } from "./states";

describe("the states", () => {
  it.each([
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
    ["Unrecorded", "minus"],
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

  it("color the result a review gives a criterion, and not one it carried or put off", () => {
    expect(
      ["Passed", "Failed", "Missing", "Carried", "Deferred", ""].map(
        (word) => resultLook(word).tone,
      ),
    ).toEqual(["green", "red", "amber", "grey", "grey", "grey"]);
  });

  it("color a finding by how much it matters", () => {
    expect(["BLOCKER", "MAJOR", "MINOR"].map(severityTone)).toEqual(["red", "amber", "grey"]);
  });

  it("give a token outside the table the grey of an open state", () => {
    expect(lookOf("WITHDRAWN")).toEqual({ tone: "grey", icon: "circle" });
    expect(lookOf("pass")).toEqual({ tone: "grey", icon: "circle" });
  });

  it("leave every state of an item in grey", () => {
    expect(new Set(Object.values(item).map((look) => look.tone))).toEqual(new Set(["grey"]));
  });
});
