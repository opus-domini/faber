import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { asking, at, before, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

// facts reads a list of facts as the pairs it draws.
const facts = (part: Element) =>
  Object.fromEntries(
    [...part.querySelectorAll("dt")].map((dt) => [
      dt.textContent,
      dt.nextElementSibling?.textContent,
    ]),
  );

describe("the Overview", () => {
  it("says first where the latest completed evaluation stands, and the pending one apart in grey", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    const latest = one('[data-standing="latest"]');
    expect(latest.querySelector("[data-verdict]")?.textContent).toBe("Approved");
    expect(latest.textContent).toContain("1 finding is open. All 2 criteria pass.");
    expect(facts(latest)).toEqual({ Date: "2026-12-16", Phase: "CI", Revision: "d4e5f6a" });
    expect(text("#overview-standing-latest")).toBe("Open EVAL-002 in Review");
    expect(latest.querySelector("[data-verdict] [data-tone]")?.getAttribute("data-tone")).toBe(
      "green",
    );
    const pending = one('[data-standing="pending"]');
    expect(pending.dataset.tone).toBe("grey");
    expect(pending.textContent).toContain("EVAL-003 at e5f6a7b is pending.");
    expect(pending.textContent).not.toContain("d4e5f6a");
  });

  it("names the evaluation that asks for changes, its open findings and the criterion that fails, before the purpose", async () => {
    openSpec(at(goldens.expire), asking());
    await drawn();
    const latest = one('[data-standing="latest"]');
    expect(latest.querySelector("[data-verdict]")?.textContent).toBe("Changes requested");
    expect(latest.textContent).toContain("2 findings are open. 1 of 2 criteria does not pass.");
    expect(facts(latest).Date).toBe("Not recorded");
    expect(text('[data-failing="AC-02"]')).toMatch(/^AC-02Failed/);
    expect(ids("[data-open-findings] [data-finding]", "data-finding")).toEqual([
      "REV-001",
      "REV-002",
    ]);
    expect(before(one('[data-finding="REV-001"]'), one("#overview-purpose-line"))).toBe(true);
    // The approval of the first evaluation colors its own row alone. The one
    // with no date stands after the days.
    const rows = [...document.querySelectorAll("[data-evaluation]")];
    expect(rows.map((row) => row.querySelector("[data-verdict]")?.textContent)).toEqual([
      "Approved",
      "Pending",
      "Changes requested",
    ]);
    expect(rows.map((row) => row.querySelector("[data-tone]")?.getAttribute("data-tone"))).toEqual([
      "green",
      "grey",
      "amber",
    ]);
  });

  it("gives each record the same shape: its name, its file and one line of counts", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-overview-record]")].map((row) => [
        row.querySelector("b")?.textContent,
        row.querySelector("code")?.textContent,
        row.querySelector("[data-counted]")?.textContent,
      ]),
    ).toEqual([
      ["Requirements", "requirements.md", "3 rules · 2 criteria"],
      ["Plan", "plan.md", "2 milestones · 6 items"],
      ["Execution", "execution.md", "5 evidence entries"],
      ["Review", "review.md", "3 evaluations · 2 findings"],
    ]);
  });

  it("gives a record the inspection could not read its state in place of a count", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.state = "partial";
    spec.records.execution.state = "invalid";
    openSpec(at(spec), spec);
    await drawn();
    expect(text('[data-overview-record="review"] [data-tone]')).toBe("Partial");
    expect(text('[data-overview-record="review"] [data-counted]')).toBe(
      "3 evaluations · 2 findings",
    );
    expect(text('[data-overview-record="execution"] [data-tone]')).toBe("Invalid");
    expect(document.querySelector('[data-overview-record="execution"] [data-counted]')).toBeNull();
  });

  it("lists what is still open, says what is settled and quotes the next step of the review", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    expect(text("[data-purpose-line]")).toBe("requirements.md L10");
    expect(text('[data-attention="findings"]')).toBe("1 finding open after EVAL-002");
    expect(document.querySelector('[data-milestone="M01"]')).toBeNull();
    expect(text('[data-milestone="M02"]')).toContain("2 open");
    expect(text("[data-final]")).toBe("Final checks2 open");
    expect(text("[data-settled]")).toBe(
      "All 2 criteria pass at EVAL-002 · The only question is answered",
    );
    expect(document.querySelector("[data-nothing-open]")).toBeNull();
    expect(text("[data-next-step]")).toContain("Open at this revision · REV-002.");
    expect(text("#overview-next-step")).toBe("review.md L86");
  });

  it("says that nothing is open only when no record leaves anything open", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations[1]!.open = [];
    spec.summary.milestones.forEach((m) => (m.marked = m.total));
    spec.summary.final.marked = spec.summary.final.total;
    openSpec(at(spec), spec);
    await drawn();
    expect(text("[data-nothing-open]")).toBe("Nothing is open.");
    expect(text("[data-settled]")).toContain("All 8 plan items and final checks are marked");
    cleanup();
    spec.records.requirements.choices[0]!.state = "open";
    openSpec(at(spec), spec);
    await drawn();
    expect(document.querySelector("[data-nothing-open]")).toBeNull();
    expect(text('[data-attention="Q-01"]')).toContain("How often should we check the clock?");
  });

  it("tells the history by day and by record, and never an order inside a day", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    expect(ids("[data-day]", "data-day")).toEqual(["2026-12-15", "2026-12-16", "2026-12-17", ""]);
    const first = one('[data-day="2026-12-15"]');
    expect(first.querySelector('[data-day-record="requirements"]')?.textContent).toBe(
      "DEC-01 recorded",
    );
    expect(first.querySelector('[data-day-record="execution"]')?.textContent).toBe(
      "EV-001 to EV-005 · 3 Completed, 1 Reopened, 1 Observed",
    );
    expect(text('[data-day=""]')).toContain("No date recorded");
    expect(text('[data-day=""] [data-day-record="review"]')).toContain("1 Passed · 1 Failed");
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

  it("leads from a goal to its trace only while Trace is open", async () => {
    const goal = { id: "G-01", kind: "G", text: "Free the seats.", line: 9, responses: [] };
    const spec = copy(goldens.rotate);
    spec.records.requirements.scope = [goal];
    spec.records.requirements.impacts = [];
    openSpec(at(spec), spec);
    await drawn();
    expect(one('[data-scope-item="G-01"]')).not.toBeNull();
    expect(document.querySelector("#overview-goal-G-01")).toBeNull();
    cleanup();
    const open = copy(goldens.expire);
    open.records.requirements.scope = [goal];
    openSpec(at(open), open);
    await drawn();
    expect(one("#overview-goal-G-01").getAttribute("href")).toContain("/trace?goal=G-01");
  });
});
