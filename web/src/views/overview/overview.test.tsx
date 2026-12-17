import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { goldens } from "../../testing/test-goldens";
import { asking, at, before, drawn, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("the Overview", () => {
  it("says first where the latest completed evaluation stands, in its tone, and the pending one apart in grey", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    const latest = one('[data-standing="latest"]');
    expect(latest.dataset.tone).toBe("green");
    expect(latest.textContent).toContain("The latest review approves.");
    expect(latest.textContent).toContain(
      "Evaluation 2 read d4e5f6a and left 1 finding open. No criterion fails.",
    );
    const pending = one('[data-standing="pending"]');
    expect(pending.dataset.tone).toBe("grey");
    expect(pending.textContent).toContain("Evaluation 3 at e5f6a7b is pending.");
    expect(pending.textContent).not.toContain("d4e5f6a");
  });

  it("names the evaluation that asks for changes, its revision, its open findings and the criterion that fails, before the purpose", async () => {
    openSpec(at(goldens.expire), asking());
    await drawn();
    const latest = one('[data-standing="latest"]');
    expect(latest.dataset.tone).toBe("amber");
    expect(latest.textContent).toContain("The latest review asks for changes.");
    expect(latest.textContent).toContain("Evaluation 2 read f0254f2 and left 2 findings open.");
    expect(text('[data-failing="AC-02"]')).toBe("AC-02Failed");
    const findings = [...document.querySelectorAll("[data-open-findings] [data-finding]")];
    expect(findings.map((row) => row.getAttribute("data-finding"))).toEqual(["REV-001", "REV-002"]);
    expect(before(findings[0]!, one("#overview-purpose-line"))).toBe(true);
    // The approval of the first evaluation colors its own row alone.
    const rows = [...document.querySelectorAll("[data-evaluation]")];
    expect(rows.map((row) => row.querySelector("[data-verdict]")?.textContent)).toEqual([
      "Approved",
      "Changes requested",
      "Pending",
    ]);
    expect(rows.map((row) => row.querySelector("[data-tone]")?.getAttribute("data-tone"))).toEqual([
      "green",
      "amber",
      "grey",
    ]);
  });

  it("shows the purpose with its line, the milestones, the final checks apart, the records and the latest four entries", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    expect(text("[data-purpose-line]")).toBe("requirements.md L10");
    expect(text('[data-milestone="M01"]')).toContain("Release stale seats");
    expect(text('[data-milestone="M01"] [data-reopened]')).toBe("Reopened once");
    expect(text('[data-milestone="M01"]')).toContain("3 of 3");
    expect(text('[data-milestone="M02"]')).toContain("1 of 3");
    expect(text('[data-milestone="M02"]')).toContain("2 open");
    expect(text("[data-final]")).toContain("Final checks0 of 2");
    expect(
      [...document.querySelectorAll("[data-overview-record]")].map((row) =>
        row.getAttribute("data-overview-record"),
      ),
    ).toEqual(["requirements", "plan", "execution", "review"]);
    expect(text('[data-overview-record="requirements"] [data-counted]')).toBe("2 criteria");
    expect(text('[data-overview-record="plan"] [data-counted]')).toBe("2 milestones · 6 items");
    expect(text('[data-overview-record="execution"] [data-counted]')).toBe("5 evidence entries");
    expect(text('[data-overview-record="review"] [data-counted]')).toBe(
      "3 evaluations · 2 findings",
    );
    expect(
      [...document.querySelectorAll('[data-panel="overview-evidence"] [data-entry]')].map((e) =>
        e.getAttribute("data-entry"),
      ),
    ).toEqual(["82", "65", "41", "33"]);
    expect(text('[data-entry="82"] [data-token="Observed"]')).toBe("Observed");
    expect(text("#overview-all-entries")).toBe("All 5 entries");
  });

  it("leads each part to the view that holds it, and Back gives the focus back where it was", async () => {
    const { app } = openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    const milestone = one('[data-milestone="M02"]');
    milestone.focus();
    fireEvent.click(milestone);
    await waitFor(() =>
      expect(app.router.state.location.pathname).toBe(at(goldens.expire, "/plan")),
    );
    expect(app.router.state.location.search).toEqual({ m: "M02" });
    await waitFor(() => expect(document.activeElement?.id).toBe("view-title"));
    act(() => app.router.history.back());
    await waitFor(() => expect(app.router.state.location.pathname).toBe(at(goldens.expire)));
    await waitFor(() => expect(document.activeElement?.id).toBe("overview-milestone-M02"));
  });
});
