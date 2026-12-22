import { cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("impact traces", () => {
  it("follows rule, choice and task links in both directions without adding validation or progress", async () => {
    const spec = copy(goldens.expire);
    const other = spec.records.plan.items[3]!;
    // A third impact shares the rule and the task of the first.
    const { impacts, scope_links } = spec.records.requirements;
    impacts.push({ ...impacts[0]!, id: "IMP-03", line: 45, end_line: 45, sources: ["FR-01"] });
    scope_links["FR-01"]!.push({ relation: "Source of", id: "IMP-03", line: 45 });
    other.impacts = ["IMP-01", "IMP-03"];
    scope_links["IMP-01"]!.push({
      relation: "Addressed by",
      id: other.id,
      line: other.line,
    });
    const { app } = openSpec(at(spec, "/trace?ac=AC-01"), spec);
    await drawn();
    expect(ids("[data-check]", "data-check")).toEqual(["M01.VAL01"]);
    fireEvent.click(one("#trace-show-impacts"));
    await waitFor(() =>
      expect(ids("[data-impact]", "data-impact")).toEqual(["IMP-01", "IMP-02", "IMP-03"]),
    );
    expect(ids("[data-relation=sources] [data-declaration]", "data-declaration")).toEqual([
      "FR-01",
      "NFR-01",
    ]);
    expect(one("#trace-rule-FR-01").getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=25"),
    );
    expect(one("#trace-rule-NFR-01").getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=28"),
    );
    expect(one("#trace-FR-01-to-IMP-03").getAttribute("href")).toBe(
      at(spec, "/trace?impact=IMP-03"),
    );
    expect(text("[data-impact-choice]")).toContain("Affected by");
    expect(one("#trace-choice-DEC-01").getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=56"),
    );
    expect(ids("[data-impact-task]", "data-impact-task")).toEqual(["M01.TASK01", "M02.TASK01"]);
    expect(one('[id="trace-task-line-M01.TASK01"]').getAttribute("href")).toBe(
      at(spec, "/read/plan?line=37"),
    );
    expect(one('[id="trace-M02.TASK01-to-IMP-03"]').getAttribute("href")).toBe(
      at(spec, "/trace?impact=IMP-03"),
    );
    expect(
      document.querySelector("[data-response-state], [data-chain], [data-judgement], [data-check]"),
    ).toBeNull();
    fireEvent.click(one('[id="trace-task-M01.TASK01"]'));
    await waitFor(() => expect(text("[data-addresses]")).toContain("Scheduler"));
    expect(app.router.state.location.search).toEqual({ m: "M01", item: "M01.TASK01" });
    expect(document.querySelector("[data-proves]")).toBeNull();
    expect(one("[data-item-state]").dataset.itemState).toBe("marked");
    fireEvent.click(one("#plan-trace-IMP-01"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ impact: "IMP-01" }));
    fireEvent.click(one("#trace-impact-IMP-02"));
    await waitFor(() =>
      expect(text('[data-impact-detail="IMP-02"]')).toContain("No source rule declared."),
    );
    expect(text("[data-response-state]")).toBe("No planned response");
    expect(
      document.querySelector("[data-impact-task], [data-relation=sources], [data-impact-choice]"),
    ).toBeNull();
    fireEvent.click(one("#trace-impact-source"));
    await waitFor(() =>
      expect(one("[data-rendered-of=requirements] [data-chosen]").dataset.line).toBe("44"),
    );
    expect(text("[data-rendered-of=requirements] [data-chosen]")).toContain("IMP-02");
  });

  it("keeps declared responses when an invalid execution withholds marks", async () => {
    const spec = copy(goldens.expire);
    spec.summary.plan = false;
    spec.records.execution.state = "invalid";
    for (const item of spec.records.plan.items) item.checked = null;
    openSpec(at(spec, "/trace?impact=IMP-01"), spec);
    await drawn();
    expect(text("[data-impact-task]")).toContain("Add the sweep.");
    expect(
      document.querySelector(
        "[data-response-state], [data-item-state], #trace-show-criteria, [id='trace-task-M01.TASK01']",
      ),
    ).toBeNull();
    expect(one('[id="trace-task-line-M01.TASK01"]').getAttribute("href")).toContain(
      "/read/plan?line=37",
    );
  });

  it.each([
    ["missing", "No plan yet"],
    ["partial", "Incomplete plan"],
    ["invalid", "Invalid plan"],
    ["unreadable", "Unable to inspect the plan"],
  ] as const)("distinguishes a %s plan from a known absence", async (state, message) => {
    const spec = copy(goldens.rotate);
    spec.records.requirements.impact_plan = state;
    if (state !== "missing") {
      spec.records.plan.state = state;
      spec.records.plan.diagnostics.push({
        line: 1,
        code: "plan",
        message: "The plan needs attention.",
      });
    }
    openSpec(at(spec, "/trace?impact=IMP-01"), spec);
    await drawn();
    expect(text("[data-response-state]")).toBe(message);
    expect(document.querySelector("[data-chain], [data-impact-task]")).toBeNull();
    expect(text("main")).not.toContain("No planned response");
    if (state === "missing") expect(document.querySelector("[data-plan-diagnostic]")).toBeNull();
    else {
      expect(text("[data-plan-diagnostic]")).toContain("The plan needs attention.");
      if (state === "unreadable")
        expect(document.querySelector("[data-plan-diagnostic] a")).toBeNull();
      else
        expect(one("[data-plan-diagnostic] a").getAttribute("href")).toBe(
          at(spec, "/read/plan?line=1"),
        );
    }
  });

  it("shows an explicit reason without inventing an identifier", async () => {
    const spec = copy(goldens.expire);
    spec.records.requirements.no_impacts = { text: "Only the review changed.", line: 43 };
    spec.records.requirements.impacts = [];
    openSpec(at(spec, "/trace?group=impacts"), spec);
    await drawn();
    expect(text("[data-no-impacts]")).toContain("Only the review changed.");
    expect(one("[data-no-impacts] a").getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=43"),
    );
    expect(document.querySelector("[data-impact], [data-chain]")).toBeNull();
    fireEvent.click(one("#trace-show-criteria"));
    await waitFor(() => expect(one("[data-chain]").dataset.chain).toBe("AC-01"));
  });

  it("does not substitute a live impact for a retired one", async () => {
    const spec = goldens.rotate;
    openSpec(at(spec, "/trace?impact=IMP-04"), spec);
    await drawn();
    expect(text("[data-notice=missing]")).toContain("IMP-04");
    expect(document.querySelector("[data-impact-detail]")).toBeNull();
    fireEvent.click(one("#sources-button"));
    fireEvent.click(one("[data-retired=IMP-04]"));
    await waitFor(() =>
      expect(text("[data-source-of] [data-chosen]").trim()).toBe("- Retired: IMP-04"),
    );
  });
});
