import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { scoped } from "../../testing/test-scope";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("the Trace", () => {
  it("follows a criterion through the four records, each with its own part", async () => {
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    expect(ids("[data-chain] [data-step]", "data-step")).toEqual([
      "criterion",
      "plan",
      "evidence",
      "reviews",
    ]);
    expect(ids("[data-relation=covers] [data-declaration]", "data-declaration")).toEqual([
      "FR-01",
      "NFR-01",
    ]);
    expect(ids("[data-step=plan] [data-check]", "data-check")).toEqual(["M01.VAL01"]);
    expect(ids("[data-step=evidence] [data-item-entry]", "data-item-entry")).toEqual(["55"]);
    fireEvent.click(one('[id="history-M01.VAL01-toggle"]'));
    expect(ids("[data-step=evidence] [data-item-entry]", "data-item-entry")).toEqual([
      "55",
      "48",
      "40",
    ]);
    expect(ids("[data-judgement]", "data-result")).toEqual(["PASS", "PASS"]);
    expect(ids("[data-judgement] [data-verdict]", "data-verdict")).toEqual([
      "CHANGES_REQUESTED",
      "APPROVED",
    ]);
    expect(one('[data-judgement="2"]').querySelector("[data-latest]")).not.toBeNull();
    // A result never stands beside an entry, nor an entry beside a result.
    expect(document.querySelectorAll("[data-step=reviews] [data-item-entry]")).toHaveLength(0);
    expect(
      document.querySelectorAll(
        "[data-step=plan] [data-result], [data-step=evidence] [data-result]",
      ),
    ).toHaveLength(0);
    expect(
      [...document.querySelectorAll("[data-steps] [data-glance]")].map((s) => s.textContent),
    ).toEqual([
      "requirements.mdCovers FR-01 NFR-01",
      "plan.md1 itemM01.VAL01",
      "execution.md1 of 1 marked3 evidence entries2 Passed · 1 Reopened · 1 Limit",
      "review.mdEVAL-001PassedEVAL-002Passedin 2 of 3 evaluations",
    ]);
  });

  it("lets the keyboard reach the criterion, each item and its entry, then each result, each leading to its line", async () => {
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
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
      "entry 55",
      "entry 55",
      "result",
      "result",
    ]);
    expect(one("#trace-criterion").getAttribute("href")).toBe(
      `${at(goldens.expire, "/read/requirements")}?line=${goldens.expire.records.requirements.criteria[0]!.line}`,
    );
    expect(one('[id="trace-mark-M01.VAL01"]').getAttribute("href")).toBe(
      at(goldens.expire, "/read/execution?line=24"),
    );
    expect(one("#trace-result-1").getAttribute("href")).toContain("/read/review?line=");
    expect(one("#trace-review-1").getAttribute("href")).toContain("/review?rv=EVAL-001");
  });

  it("offers the whole of an entry only when its three lines do not hold it, and never clamps a reopening", async () => {
    // jsdom draws nothing: the text of every entry here needs more than the
    // three lines it is given.
    const height = vi.spyOn(Element.prototype, "scrollHeight", "get").mockReturnValue(120);
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    const completed = one('[data-item-entry="55"]');
    const toggle = completed.querySelector("button")!;
    expect(completed.querySelector(".line-clamp-3 [data-entry-text]")).not.toBeNull();
    expect(toggle.textContent).toBe("Show the whole entry");
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(toggle);
    expect(completed.querySelector(".line-clamp-3")).toBeNull();
    expect(toggle.textContent).toBe("Show less");
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    fireEvent.click(one('[id="history-M01.VAL01-toggle"]'));
    expect(one('[data-item-entry="48"]').querySelector("button, .line-clamp-3")).toBeNull();
    height.mockRestore();
    cleanup();
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    expect(one('[data-item-entry="55"]').querySelector("button")).toBeNull();
  });

  it("shows beside the entry behind the mark every one that names a finding", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[1]!.outcomes[0]!.findings = ["REV-001"];
    openSpec(at(spec, "/trace?ac=AC-01"), spec);
    await drawn();
    expect(ids("[data-item-entry]", "data-item-entry")).toEqual(["48", "55"]);
    expect(one('[id="history-M01.VAL01-EV-002-53-REV-001"]').getAttribute("href")).toBe(
      at(spec, "/review?rv=EVAL-001&finding=REV-001"),
    );
  });

  it("keeps the criteria that do not pass, and says when every one passes", async () => {
    const earlier = copy(goldens.expire);
    earlier.summary.latest = 0;
    openSpec(at(earlier, "/trace?filter=failing"), earlier);
    await drawn();
    expect(ids("[data-criterion]", "data-criterion")).toEqual(["AC-02"]);
    expect([...document.querySelectorAll("[data-filter]")].map((f) => f.textContent)).toEqual([
      "All2",
      "Not passing1",
      "Changed1",
    ]);
    cleanup();
    openSpec(at(goldens.expire, "/trace?filter=failing"), goldens.expire);
    await drawn();
    expect(text("[data-none]")).toBe("Every criterion passes at the latest completed evaluation.");
  });

  it("marks the result of each completed evaluation in the list, and keeps the criteria whose result changed", async () => {
    openSpec(at(goldens.expire, "/trace?filter=changed"), goldens.expire);
    await drawn();
    expect(ids("[data-criterion]", "data-criterion")).toEqual(["AC-02"]);
    expect(ids("[data-criterion] [data-result]", "data-result")).toEqual(["FAIL", "PASS"]);
    expect(
      [...document.querySelectorAll("[data-criterion] [data-result]")].map((m) => m.textContent),
    ).toEqual(["EVAL-001 · Failed", "EVAL-002 · Passed"]);
    cleanup();
    // One completed evaluation has nothing to compare with.
    const once = copy(goldens.expire);
    once.records.review.evaluations.splice(1);
    once.summary.latest = 0;
    openSpec(at(once, "/trace"), once);
    await drawn();
    expect(ids("[data-filter]", "data-filter")).toEqual(["all", "failing"]);
    expect(document.querySelector("[data-marks-note]")).toBeNull();
  });

  it("follows a goal to its rules, and each rule to the criteria that cover it", async () => {
    const spec = scoped();
    const { app } = openSpec(at(spec, "/trace"), spec);
    await drawn();
    fireEvent.click(one("#trace-show-goals"));
    await waitFor(() => expect(ids("[data-scope]", "data-scope")).toEqual(["G-01", "G-02"]));
    expect(app.router.state.location.search).toEqual({ group: "goals" });
    expect(text("[data-scope=G-01] [data-linked]")).toBe("2 rules · 2 criteria");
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
    expect(text("[data-relation=checks]")).toContain("Check: Pay during a sweep. L44");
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

  it("counts the links between the records apart from the results", async () => {
    openSpec(at(scoped(), "/trace"), scoped());
    await drawn();
    expect(ids("[data-links=judged] [data-link]", "data-link")).toEqual([
      "rulesCovered",
      "criteriaPlanned",
      "criteriaPassed",
      "criteriaPassing",
    ]);
    expect(text("[data-link=criteriaPassing]")).toBe("Criteria passing at EVAL-002 2 of 2");
    expect(text("[data-link=risksAnswered]")).toBe("Risks with a mitigation and a check 1 of 2");
    // A count is a fact, not a judgement: it has no color of its own.
    expect(document.querySelector("[data-link-counts] [data-tone]")).toBeNull();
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

  it("shows a result written over several lines once", async () => {
    const spec = copy(goldens.expire);
    const { review } = spec.records;
    const result = review.evaluations[0]!.results.find(({ id }) => id === "AC-01")!;
    result.text = "The check passes only without a cache.";
    review.html = `<ul><li data-line="${result.line}">AC-01: PASS — The check passes\nonly without a cache.</li></ul>`;
    openSpec(at(spec, "/trace?ac=AC-01"), spec);
    await drawn();
    expect(text('[data-judgement="1"]').match(/without a cache/g)).toHaveLength(1);
  });
});
