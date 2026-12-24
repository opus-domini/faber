import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { scoped } from "../../testing/test-scope";
import { asking, at, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("the Trace", () => {
  it("follows a criterion from what it requires to its validations and its results", async () => {
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    expect(ids("[data-chain] [data-step]", "data-step")).toEqual([
      "criterion",
      "checks",
      "reviews",
    ]);
    expect(ids("[data-relation=covers] [data-declaration]", "data-declaration")).toEqual([
      "FR-01",
      "NFR-01",
    ]);
    // Each validation comes with the entries that name it.
    expect(ids("[data-step=checks] [data-check]", "data-check")).toEqual(["M01.VAL01"]);
    expect(one('[data-check="M01.VAL01"] [data-state]').dataset.state).toBe("marked");
    expect(ids("[data-check] [data-item-entry]", "data-item-entry")).toEqual(["58"]);
    // The newest result comes first, and one that was carried names its source.
    expect(ids("[data-judgement]", "data-result")).toEqual(["Carried", "Passed"]);
    expect(one("#trace-review-2-from").getAttribute("href")).toBe(
      at(goldens.expire, "/review?rv=EVAL-001"),
    );
    // A result never stands beside an entry, nor an entry beside a result.
    expect(document.querySelectorAll("[data-step=reviews] [data-item-entry]")).toHaveLength(0);
    expect(document.querySelectorAll("[data-step=checks] [data-result]")).toHaveLength(0);
  });

  it("says under the title where the criterion stands and what it changed from", async () => {
    openSpec(at(goldens.expire, "/trace?ac=AC-02"), goldens.expire);
    await drawn();
    expect(text("[data-standing-result]")).toBe("FailedEVAL-001PassedEVAL-002");
    cleanup();
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    expect(text("[data-standing-result]")).toBe("PassedEVAL-001 to EVAL-002");
    cleanup();
    openSpec(at(goldens.rotate, "/trace?ac=AC-01"), goldens.rotate);
    await drawn();
    expect(document.querySelector("[data-standing-result]")).toBeNull();
  });

  it("lets the keyboard reach the criterion, each item and its entry, then each result, each leading to its line", async () => {
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    fireEvent.click(one('[id="history-M01.VAL01-EV-003-toggle"]'));
    const links = [...document.querySelectorAll<HTMLAnchorElement>("[data-chain] a[href]")];
    const stops = links
      .map((a) =>
        a.id === "trace-criterion"
          ? "criterion"
          : a.id.startsWith("trace-rule-")
            ? "rule"
            : a.id.startsWith("trace-check-")
              ? "item"
              : a.closest("[data-item-entry]")
                ? `entry ${a.closest("[data-item-entry]")!.getAttribute("data-item-entry")}`
                : a.id.startsWith("trace-result-")
                  ? "result"
                  : "",
      )
      .filter(Boolean);
    expect(stops).toEqual([
      "criterion",
      "rule",
      "rule",
      "item",
      "entry 58",
      "entry 58",
      "result",
      "result",
    ]);
    expect(one("#trace-criterion").getAttribute("href")).toBe(
      `${at(goldens.expire, "/read/requirements")}?line=${goldens.expire.records.requirements.criteria[0]!.line}`,
    );
    expect(one('[id="trace-declaration-M01.VAL01"]').getAttribute("href")).toContain(
      "/read/plan?line=",
    );
    expect(one("#trace-result-1").getAttribute("href")).toContain("/read/review?line=");
    expect(one("#trace-review-1").getAttribute("href")).toContain("/review?rv=EVAL-001");
  });

  it("keeps the earlier entries of a validation behind their count", async () => {
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    const toggle = one('[id="history-M01.VAL01-toggle"]');
    expect(toggle.textContent).toBe("Show 2 earlier entries");
    expect(toggle.parentElement!.textContent).toContain("reopened once");
    fireEvent.click(toggle);
    expect(ids("[data-item-entry]", "data-item-entry")).toEqual(["58", "51", "43"]);
    // Each one opens in its place, and none is open before it is asked for.
    expect(ids("[data-item-entry]:has([aria-expanded=true])", "data-item-entry")).toEqual([]);
    fireEvent.click(one('[id="history-M01.VAL01-EV-002-toggle"]'));
    expect(ids("[data-item-entry]:has([aria-expanded=true])", "data-item-entry")).toEqual(["51"]);
    fireEvent.click(toggle);
    expect(ids("[data-item-entry]", "data-item-entry")).toEqual(["58"]);
  });

  it("opens each validation of a long list in its place, and shows a short list whole", async () => {
    const spec = copy(goldens.expire);
    const { items } = spec.records.plan;
    const check = items.find(({ id }) => id === "M01.VAL01")!;
    openSpec(at(spec, "/trace?ac=AC-01"), spec);
    await drawn();
    expect(document.querySelector("[id='trace-M01.VAL01-toggle']")).toBeNull();
    expect(document.querySelector("[data-check] [data-evidence]")).not.toBeNull();
    cleanup();
    for (const n of [2, 3, 4]) items.push({ ...check, id: `M01.VAL0${n}`, line: 200 + n });
    openSpec(at(spec, "/trace?ac=AC-01"), spec);
    await drawn();
    expect(ids("[data-check]", "data-check")).toHaveLength(4);
    expect(document.querySelector("[data-check] [data-evidence]")).toBeNull();
    fireEvent.click(one("[id='trace-M01.VAL01-toggle']"));
    expect(ids("[data-check]:has([data-evidence])", "data-check")).toEqual(["M01.VAL01"]);
  });

  it("shows the explanation of the newest result, and an earlier one on request", async () => {
    openSpec(at(goldens.expire, "/trace?ac=AC-02"), goldens.expire);
    await drawn();
    const open = () => ids("[data-judgement]:has([data-written])", "data-judgement");
    expect(ids("[data-judgement]", "data-judgement")).toEqual(["2", "1"]);
    expect(open()).toEqual(["2"]);
    const toggle = one('[data-judgement="1"] button');
    expect(toggle.getAttribute("aria-label")).toBe("EVAL-001 · Explanation");
    fireEvent.click(toggle);
    expect(open()).toEqual(["2", "1"]);
  });

  it("walks the list with the arrows, which stay in place", async () => {
    const { app } = openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    fireEvent.click(one('[data-judgement="1"] button'));
    expect(one("#trace-previous").hasAttribute("href")).toBe(false);
    expect(one("#trace-previous").getAttribute("aria-disabled")).toBe("true");
    const next = one("#trace-next");
    expect(next.getAttribute("aria-label")).toBe("Next: AC-02");
    fireEvent.click(next);
    await waitFor(() => expect(one("[data-chain]").dataset.chain).toBe("AC-02"));
    expect(one("#trace-next")).toBe(next);
    expect(app.router.state.location.search).toEqual({ ac: "AC-02" });
    // What was open belongs to the criterion that was left.
    expect(ids("[data-judgement]:has([data-written])", "data-judgement")).toEqual(["2"]);
    fireEvent.click(one("#trace-previous"));
    await waitFor(() => expect(one("[data-chain]").dataset.chain).toBe("AC-01"));
  });

  it("keeps the criteria that do not pass, and says when every one passes", async () => {
    openSpec(at(goldens.expire, "/trace?filter=failing"), asking());
    await drawn();
    expect(ids("[data-criterion]", "data-criterion")).toEqual(["AC-02"]);
    expect([...document.querySelectorAll("[data-filter]")].map((f) => f.textContent)).toEqual([
      "All2",
      "Not passing1",
    ]);
    cleanup();
    openSpec(at(goldens.expire, "/trace?filter=failing"), goldens.expire);
    await drawn();
    expect(text("[data-none]")).toBe("Every criterion passes at the latest evaluation.");
  });

  it("shows in the list where each criterion stands, with the result it changed from", async () => {
    openSpec(at(goldens.expire, "/trace"), goldens.expire);
    await drawn();
    const marks = () =>
      [...document.querySelectorAll("[data-criterion]")].map((row) =>
        [...row.querySelectorAll("[data-result]")].map((mark) => mark.textContent),
      );
    expect(marks()).toEqual([
      ["EVAL-001 to EVAL-002 · Passed"],
      ["EVAL-001 · Failed", "EVAL-002 · Passed"],
    ]);
    // Only the filter that would keep some of the criteria is offered.
    expect(ids("[data-filter]", "data-filter")).toEqual(["all", "changed"]);
    fireEvent.click(one("#trace-filter-changed"));
    await waitFor(() => expect(ids("[data-criterion]", "data-criterion")).toEqual(["AC-02"]));
    cleanup();
    // Until an evaluation, a criterion stands on the marks of its validations.
    const planned = copy(goldens.expire);
    planned.records.review.evaluations = [];
    planned.records.review.judgements = [];
    planned.summary.latest = -1;
    openSpec(at(planned, "/trace"), planned);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-criterion] [data-checks]")].map(
        (mark) => mark.lastElementChild!.textContent,
      ),
    ).toEqual(["1 of 1", "0 of 1"]);
    // Every criterion is yet to pass, so a filter would keep them all.
    expect(document.querySelector("[data-filter]")).toBeNull();
    expect(document.querySelector("[data-criterion] [data-result]")).toBeNull();
  });

  it("keeps the filter the address chose, even when it leaves nothing", async () => {
    openSpec(at(goldens.expire, "/trace?filter=failing"), goldens.expire);
    await drawn();
    expect(ids("[data-filter]", "data-filter")).toEqual(["all", "failing", "changed"]);
    expect(ids("[data-filter][aria-current]", "data-filter")).toEqual(["failing"]);
    expect(text("[data-none]")).toBe("Every criterion passes at the latest evaluation.");
  });

  it("names the rules that no criterion covers, each leading to its line", async () => {
    const spec = copy(goldens.expire);
    openSpec(at(spec, "/trace"), spec);
    await drawn();
    expect(document.querySelector("[data-uncovered]")).toBeNull();
    cleanup();
    for (const criterion of spec.records.requirements.criteria) {
      criterion.requirements = criterion.requirements.filter((id) => id !== "FR-02");
    }
    openSpec(at(spec, "/trace"), spec);
    await drawn();
    expect(text("[data-uncovered]")).toBe("No criterion coversFR-02");
    expect(one("#trace-uncovered-FR-02").getAttribute("href")).toBe(
      at(spec, `/read/requirements?line=${spec.records.requirements.rules["FR-02"]!.line}`),
    );
  });

  it("counts the criteria of a goal alone until an evaluation judges them", async () => {
    const spec = scoped();
    spec.records.review.evaluations = [];
    spec.records.review.judgements = [];
    spec.summary.latest = -1;
    openSpec(at(spec, "/trace?group=goals"), spec);
    await drawn();
    expect(text("[data-scope=G-01] [data-linked]")).toBe("2 rules · 2 criteria");
  });

  it("follows a goal to its rules, and each rule to the criteria that cover it", async () => {
    const spec = scoped();
    const { app } = openSpec(at(spec, "/trace"), spec);
    await drawn();
    fireEvent.click(one("#trace-show-goals"));
    await waitFor(() => expect(ids("[data-scope]", "data-scope")).toEqual(["G-01", "G-02"]));
    expect(app.router.state.location.search).toEqual({ group: "goals" });
    expect(text("[data-scope=G-01] [data-linked]")).toBe("2 rules · 2 of 2 criteria passing");
    expect(text("[data-scope=G-02] [data-linked]")).toBe("0 rules · 0 criteria");
    expect(ids("[data-scope-detail] [data-declaration]", "data-declaration")).toEqual([
      "FR-01",
      "NFR-01",
    ]);
    expect(ids("[data-declaration=NFR-01] [data-criterion-link]", "data-criterion-link")).toEqual([
      "AC-01",
      "AC-02",
    ]);
    fireEvent.click(one("#trace-scope-G-02"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ goal: "G-02" }));
    expect(text("[data-step=goals]")).toContain("No rule supports it");
    act(() => app.router.history.back());
    await waitFor(() => expect(one("[data-scope-detail]").dataset.scopeDetail).toBe("G-01"));
    fireEvent.click(one("#trace-FR-01-to-AC-01"));
    await waitFor(() => expect(one("[data-chain]").dataset.chain).toBe("AC-01"));
  });

  it("follows a risk to its mitigation and its check, and the check back to the risk", async () => {
    const spec = scoped();
    const { app } = openSpec(at(spec, "/trace?risk=RISK-01"), spec);
    await drawn();
    expect(ids("[data-response]", "data-response")).toEqual(["Mitigation", "Check"]);
    expect(ids("[data-response=Mitigation] [data-declaration]", "data-declaration")).toEqual([
      "FR-02",
    ]);
    fireEvent.click(one("#trace-RISK-01-to-AC-02"));
    await waitFor(() => expect(one("[data-chain]").dataset.chain).toBe("AC-02"));
    expect(text("[data-relation=checks]")).toContain("Check: Pay during a sweep.L44");
    fireEvent.click(one("#trace-to-RISK-01"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ risk: "RISK-01" }));
  });

  it("leaves out a kind the requirements do not declare, and says when the address names one they do not have", async () => {
    openSpec(at(goldens.expire, "/trace"), goldens.expire);
    await drawn();
    expect(ids("[data-segments=kind] a", "id")).toEqual([
      "trace-show-criteria",
      "trace-show-impacts",
    ]);
    cleanup();
    openSpec(at(goldens.expire, "/trace?goal=G-09"), goldens.expire);
    await drawn();
    expect(text("[data-notice=missing]")).toBe("No goal G-09 in these requirements.");
    expect(document.querySelector("[data-scope-detail]")).toBeNull();
  });

  it("says which answer a risk lacks, in the list and in its thread", async () => {
    const spec = scoped();
    // A mitigation that names no rule is a mitigation all the same.
    spec.records.requirements.scope[3]!.responses.push({
      kind: "Mitigation",
      line: 46,
      text: "Read the clock once.",
      targets: [],
    });
    openSpec(at(spec, "/trace?risk=RISK-02"), spec);
    await drawn();
    expect(text("[data-scope=RISK-01] [data-linked]")).toBe(
      "Mitigated by FR-02 · Checked by AC-02",
    );
    expect(text("[data-scope=RISK-02] [data-linked]")).toBe("Mitigation · No check");
    expect(ids("[data-scope-detail] [data-step]", "data-step")).toEqual(["mitigation", "check"]);
    expect(text("[data-step=check] [data-no-response]")).toBe(
      "The requirements declare no check for this risk.",
    );
    expect(document.querySelector("[data-step=mitigation] [data-no-response]")).toBeNull();
  });

  it("chooses a kind by its name and its count, and says how many of its declarations are linked", async () => {
    openSpec(at(scoped(), "/trace"), scoped());
    await drawn();
    const choices = () => [...document.querySelectorAll<HTMLElement>("[data-segments=kind] a")];
    expect(choices().map((choice) => [choice.textContent, choice.title])).toEqual([
      ["Goals 2", "1 of 2 with a rule"],
      ["Criteria 2", "All passing"],
      ["Risks 2", "1 of 2 with a mitigation and a check"],
      ["Impacts 2", "1 of 2 named in the plan"],
    ]);
    expect(text("[data-link]")).toBe("All passing");
    // The choice stays drawn from kind to kind, so it can keep the focus.
    const risks = one("#trace-show-risks");
    fireEvent.click(risks);
    await waitFor(() => expect(text("[data-link]")).toBe("1 of 2 with a mitigation and a check"));
    expect(one("#trace-show-risks")).toBe(risks);
    expect(ids("[data-segments=kind] [aria-current]", "id")).toEqual(["trace-show-risks"]);
    expect(text("#trace-list")).toBe("Risks");
    cleanup();
    // One is a number, not a whole.
    const spec = scoped();
    spec.records.requirements.scope.splice(1, 1);
    openSpec(at(spec, "/trace?group=goals"), spec);
    await drawn();
    expect(text("[data-link]")).toBe("1 of 1 with a rule");
  });

  it("counts nothing for a kind that declares none, and keeps the list in its column", async () => {
    const spec = scoped();
    spec.records.requirements.impacts = [];
    openSpec(at(spec, "/trace?group=impacts"), spec);
    await drawn();
    expect(text("#trace-show-impacts")).toBe("Impacts 0");
    expect(one("[data-segments=kind]").nextElementSibling!.matches("[data-none]")).toBe(true);
    expect(one("[data-list-column]").className).not.toContain("col-span");
  });

  it("says when no item declares a criterion and no evaluation judged it", async () => {
    const spec = copy(goldens.expire);
    spec.records.requirements.criteria.push({
      ...spec.records.requirements.criteria[0]!,
      id: "AC-03",
      text: "Given more, then more.",
      line: 30,
    });
    openSpec(at(spec, "/trace?ac=AC-03"), spec);
    await drawn();
    expect(text("[data-no-check]")).toBe("No item of the plan declares it.");
    expect(text("[data-no-judgement]")).toBe("No evaluation judged it.");
  });
});
