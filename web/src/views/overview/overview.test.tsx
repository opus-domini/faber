import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import {
  asking,
  at,
  before,
  diagnosed,
  drawn,
  ids,
  one,
  openSpec,
  text,
} from "../../testing/test-view";

afterEach(cleanup);

describe("the Overview", () => {
  it("says first where the latest evaluation stands: its verdict, its title and what is open", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    const latest = one('[data-standing="latest"]');
    expect(latest.dataset.tone).toBe("green");
    expect(latest.querySelector("[data-verdict]")?.textContent).toBe("Approved");
    expect(latest.querySelector("[data-reviewed]")?.textContent).toBe("2026-12-16 · d4e5f6a");
    expect(latest.textContent).toContain("The sweep keeps a seat that a guest confirms");
    // Criteria that all pass need no sentence, and never a ratio.
    expect(latest.textContent).toContain("1 finding is open. REV-002");
    expect(text("#overview-standing-latest")).toBe("Open EVAL-002 in Review");
    expect(document.querySelector("[data-failing]")).toBeNull();
  });

  it("names the evaluation that asks for changes, its open findings and the criterion that fails, before the purpose", async () => {
    openSpec(at(goldens.expire), asking());
    await drawn();
    const latest = one('[data-standing="latest"]');
    expect(latest.querySelector("[data-verdict]")?.textContent).toBe("Changes requested");
    expect(latest.textContent).toContain("2 findings are open. 1 of 2 criteria does not pass.");
    expect(latest.querySelector("[data-reviewed]")?.textContent).toBe(
      "Not recorded · c3d4e5f + uncommitted",
    );
    expect(text('[data-failing="AC-02"]')).toMatch(/^AC-02Failed/);
    expect(ids("[data-open-findings] [data-finding]", "data-finding")).toEqual([
      "REV-001",
      "REV-002",
    ]);
    expect(before(one('[data-finding="REV-001"]'), one("#overview-purpose-line"))).toBe(true);
    // A single evaluation is the one the page starts with.
    expect(document.querySelector("#overview-evaluations")).toBeNull();
  });

  it("lists the worst of many open findings first and the others on request, also after Back", async () => {
    const spec = asking();
    const { review } = spec.records;
    const severities = ["minor", "suggestion", "major", "blocker"];
    review.findings = Array.from({ length: 12 }, (_, i) => ({
      ...review.findings[0]!,
      id: `REV-${String(i + 1).padStart(3, "0")}`,
      severity: severities[i % 4]!,
    }));
    review.evaluations[0]!.open = review.findings.map(({ id }) => id);
    const { app } = openSpec(at(spec), spec);
    await drawn();
    const listed = () => ids("[data-open-findings] [data-finding]", "data-finding");
    const worst = ["004", "008", "012", "003", "007", "011", "001", "005"].map((n) => `REV-${n}`);
    expect(listed()).toEqual(worst);
    // The criterion that fails is not behind the button of the findings.
    expect(one('[data-failing="AC-02"]')).not.toBeNull();
    expect(text("#overview-findings-toggle")).toBe("Show 4 more");
    fireEvent.click(one("#overview-findings-toggle"));
    expect(listed()).toEqual([...worst, "REV-009", "REV-002", "REV-006", "REV-010"]);
    const last = one("#overview-finding-REV-010");
    last.focus();
    fireEvent.click(last);
    await waitFor(() => expect(app.router.state.location.pathname).toContain("/review"));
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement?.id).toBe("overview-finding-REV-010"));
    // Another visit has a list of its own, and leaves this one as it was.
    fireEvent.click(one("#tab-review"));
    await waitFor(() => expect(app.router.state.location.pathname).toContain("/review"));
    fireEvent.click(one("#tab-overview"));
    await waitFor(() => expect(listed()).toHaveLength(8));
    fireEvent.click(one("#overview-findings-toggle"));
    fireEvent.click(one("#overview-findings-toggle"));
    act(() => app.router.history.go(-2));
    await waitFor(() => expect(listed()).toHaveLength(12));
    act(() => app.router.history.go(2));
    await waitFor(() => expect(listed()).toHaveLength(8));
  });

  it("has a button of its own for many criteria that do not pass", async () => {
    const spec = asking();
    const { review } = spec.records;
    const failed = review.judgements.find(({ word }) => word === "Failed")!;
    review.judgements = Array.from({ length: 11 }, (_, i) => ({
      ...failed,
      id: `AC-${String(i + 1).padStart(2, "0")}`,
    }));
    openSpec(at(spec), spec);
    await drawn();
    expect(document.querySelectorAll("[data-failing]")).toHaveLength(8);
    expect(text("#overview-criteria-toggle")).toBe("Show 3 more");
    fireEvent.click(one("#overview-criteria-toggle"));
    expect(document.activeElement?.id).toBe("overview-failing-AC-09");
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
      ["Review", "review.md", "2 evaluations · 2 findings"],
    ]);
  });

  it("gives a record the inspection could not read its state in place of a count", async () => {
    const spec = diagnosed();
    spec.records.execution.state = "invalid";
    openSpec(at(spec), spec);
    await drawn();
    expect(text('[data-overview-record="review"] [data-tone]')).toBe("Invalid");
    expect(document.querySelector('[data-overview-record="review"] [data-counted]')).toBeNull();
    // Nobody can say that a review without a reading has no evaluation.
    expect(document.querySelector("[data-standing]")).toBeNull();
    expect(text('[data-notice="locks"]')).toContain("review.md breaks its format.");
    expect(text('[data-overview-record="execution"] [data-tone]')).toBe("Invalid");
    expect(document.querySelector('[data-overview-record="execution"] [data-counted]')).toBeNull();
  });

  it("counts what is left by kind of work", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    expect(text("[data-purpose-line]")).toBe("requirements.md L17");
    expect(
      [...document.querySelectorAll("[data-remaining]")].map((row) => row.textContent),
    ).toEqual(["Plan items2 open", "Final checks2 open"]);
  });

  it("counts the points of a research, and those that no item answers", async () => {
    openSpec(at(goldens.rotate), goldens.rotate);
    await drawn();
    expect(text('[data-overview-record="research"] [data-counted]')).toBe(
      "5 recommendations · 2 open",
    );
    expect(text('[data-remaining="points"]')).toBe("Points of the research2 open");
    expect(one("#overview-remaining-points").getAttribute("href")).toBe(
      at(goldens.rotate, "/read/research?line=26"),
    );
  });

  it("has a part for what is left only while something is", async () => {
    const spec = copy(goldens.expire);
    spec.summary.milestones.forEach((m) => (m.marked = m.total));
    spec.summary.final.marked = spec.summary.final.total;
    openSpec(at(spec), spec);
    await drawn();
    expect(document.querySelector("#overview-remaining")).toBeNull();
    cleanup();
    spec.records.requirements.choices[0]!.state = "open";
    openSpec(at(spec), spec);
    await drawn();
    expect(text('[data-remaining="choices"]')).toBe("Questions and decisions1 open");
  });

  it("says what the verdict does not cover, with the evaluation that says so", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-limits] li")].map((row) => row.textContent.trim()),
    ).toEqual(["One region, with now fixed.", "The mobile client was read and not run. EVAL-001"]);
    expect(text("#overview-limits-line")).toBe("review.md L82");
    cleanup();
    const spec = copy(goldens.expire);
    spec.records.review.evaluations.forEach((evaluation) => (evaluation.limits = []));
    openSpec(at(spec), spec);
    await drawn();
    expect(text("p[data-limits]")).toBe("This evaluation states no limit.");
    cleanup();
    openSpec(at(goldens.rotate), goldens.rotate);
    await drawn();
    expect(one("#overview-purpose")).toBeDefined();
    expect(document.querySelector("#overview-limits")).toBeNull();
  });

  it("lists the evaluations from the latest, each with its verdict, its title and what it left open", async () => {
    openSpec(at(goldens.expire), goldens.expire);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-evaluation]")].map((part) =>
        [...part.children].map((child) => child.textContent),
      ),
    ).toEqual([
      [
        "EVAL-002",
        "Approved",
        "The sweep keeps a seat that a guest confirms",
        "1 open",
        "2026-12-16",
      ],
      [
        "EVAL-001",
        "Changes requested",
        "A confirmed seat can still be released",
        "2 open",
        "Not recorded",
      ],
    ]);
  });

  it("folds the first of many evaluations after the others and lists no single one", async () => {
    const spec = copy(goldens.expire);
    const { evaluations } = spec.records.review;
    const [first] = evaluations;
    evaluations.unshift(
      ...[1, 2, 3, 4, 5].map((n) => ({ ...first!, id: `EVAL-10${n}`, line: 100 + n })),
    );
    spec.summary.latest = 5;
    openSpec(at(spec), spec);
    await drawn();
    expect(text("[data-earlier]")).toBe("2 earlier evaluationsEVAL-101 to EVAL-102");
    expect(one("[data-earlier]").getAttribute("href")).toContain("/review?rv=EVAL-102");
    expect(ids("[data-evaluation]", "data-evaluation")).toEqual(["7", "6", "5", "4", "3"]);
    expect(before(one('[data-evaluation="3"]'), one("[data-earlier]"))).toBe(true);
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
