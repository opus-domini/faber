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
    // The approval of the first evaluation colors its own part alone.
    const rows = [...document.querySelectorAll("[data-evaluation]")];
    expect(rows.map((row) => row.querySelector("[data-verdict]")?.textContent)).toEqual([
      "Pending",
      "Changes requested",
      "Approved",
    ]);
    expect(rows.map((row) => row.querySelector("[data-tone]")?.getAttribute("data-tone"))).toEqual([
      "grey",
      "amber",
      "green",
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

  it("counts what is left by kind of work and quotes the next step of the review", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    expect(text("[data-purpose-line]")).toBe("requirements.md L10");
    expect(
      [...document.querySelectorAll("[data-remaining]")].map((row) => row.textContent),
    ).toEqual(["Plan items2 open", "Final checks2 open"]);
    expect(text("[data-next-step]")).toContain("Open at this revision · REV-002.");
    expect(text("#overview-next-step")).toBe("review.md L86");
  });

  it("has a part for what is left only while something is", async () => {
    const spec = copy(goldens.expire);
    spec.summary.milestones.forEach((m) => (m.marked = m.total));
    spec.summary.final.marked = spec.summary.final.total;
    openSpec(at(spec), spec);
    await drawn();
    expect(document.querySelector("#overview-remaining")).toBeNull();
    expect(text("[data-next-step]")).toContain("Open at this revision · REV-002.");
    cleanup();
    spec.records.requirements.choices[0]!.state = "open";
    openSpec(at(spec), spec);
    await drawn();
    expect(text('[data-remaining="choices"]')).toBe("Questions and decisions1 open");
  });

  it("has no next step before an evaluation recommends one", async () => {
    openSpec(at(goldens.rotate), goldens.rotate);
    await drawn();
    expect(one("#overview-purpose")).toBeDefined();
    expect(document.querySelector("[data-next-step]")).toBeNull();
  });

  it("lists the evaluations from the latest, each with its verdict, its criteria and its findings", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-evaluation]")].map((part) =>
        [...part.children].map((child) => child.textContent),
      ),
    ).toEqual([
      ["EVAL-003", "Pending", "", "", "2026-12-17"],
      ["EVAL-002", "Approved", "2 of 2 criteria pass", "1 finding open", "2026-12-16"],
      [
        "EVAL-001",
        "Changes requested",
        "1 of 2 criteria passes",
        "2 findings open",
        "Not recorded",
      ],
    ]);
  });

  it("folds the first of many evaluations after the others and lists no single one", async () => {
    const spec = copy(goldens.expire);
    const { evaluations } = spec.records.review;
    const [first] = evaluations;
    evaluations.unshift(
      ...[1, 2, 3, 4].map((n) => ({ ...first!, id: `EVAL-10${n}`, line: 100 + n })),
    );
    spec.summary.latest = 5;
    openSpec(at(spec), spec);
    await drawn();
    expect(text("[data-earlier]")).toBe("2 earlier evaluationsEVAL-101 to EVAL-102");
    expect(one("[data-earlier]").getAttribute("href")).toContain("/review?rv=EVAL-102");
    expect(ids("[data-evaluation]", "data-evaluation")).toEqual(["7", "6", "5", "4", "3"]);
    expect(before(one('[data-evaluation="3"]'), one("[data-earlier]"))).toBe(true);
    cleanup();
    const single = copy(goldens.expire);
    single.records.review.evaluations.splice(1);
    single.summary.latest = 0;
    single.summary.pending = false;
    openSpec(at(single), single);
    await drawn();
    expect(document.querySelector("#overview-evaluations")).toBeNull();
  });

  it("leads each part to the view that holds it, and Back gives the focus back where it was", async () => {
    const { app } = openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    const items = one('[data-remaining="items"]');
    items.focus();
    fireEvent.click(items);
    await waitFor(() =>
      expect(app.router.state.location.pathname).toBe(at(goldens.expire, "/plan")),
    );
    expect(app.router.state.location.search).toEqual({ m: "M02" });
    await waitFor(() => expect(document.activeElement?.id).toBe("view-title"));
    act(() => app.router.history.back());
    await waitFor(() => expect(app.router.state.location.pathname).toBe(at(goldens.expire)));
    await waitFor(() => expect(document.activeElement?.id).toBe("overview-remaining-items"));
  });

  it("leads from a goal to its trace, or to the goal in Read while Trace is locked", async () => {
    const goal = { id: "G-01", kind: "G", text: "Free the seats.", line: 9, responses: [] };
    const spec = copy(goldens.rotate);
    spec.records.requirements.scope = [goal];
    spec.records.requirements.impacts = [];
    openSpec(at(spec), spec);
    await drawn();
    expect(one("#overview-goal-G-01").getAttribute("href")).toContain("/read/requirements?line=9");
    cleanup();
    const open = copy(goldens.expire);
    open.records.requirements.scope = [goal];
    openSpec(at(open), open);
    await drawn();
    expect(one("#overview-goal-G-01").getAttribute("href")).toContain("/trace?goal=G-01");
  });
});
