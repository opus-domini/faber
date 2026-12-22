import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("choices in Read", () => {
  it("keeps the suggestion, the effective response and the rule reachable in both directions", async () => {
    const spec = goldens.expire;
    const { app } = openSpec(at(spec, "/read/requirements?line=45"), spec);
    await drawn();
    expect(text("[data-choice=Q-01] header")).toContain("Answered");
    expect(text("[data-choice-field=Suggested]")).toContain("Check every minute.");
    expect(document.querySelector("[data-outstanding]")).toBeNull();
    const link = one("#read-Q-01-to-DEC-01");
    expect(text("#read-Q-01-to-DEC-01-title [data-written]")).toBe("Sweep every minute");
    expect(text("#read-Q-01-to-DEC-01-title")).toContain("Effective");
    expect(text("#read-source-Q-01")).toBe("Q-01");
    expect(one("#read-source-Q-01").closest(".declaration-links")).toBeNull();
    link.focus();
    fireEvent.click(link);
    await waitFor(() => expect(one("[data-choice][data-chosen]").dataset.choice).toBe("DEC-01"));
    expect(text("#read-DEC-01-to-FR-01-title")).toContain("fifteen minutes");
    expect(one("#read-DEC-01-to-Q-01").getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=45"),
    );
    expect(one("#read-FR-01-to-DEC-01").getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=56"),
    );
    expect(one("#read-AC-01-to-DEC-01").getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=56"),
    );
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement).toBe(link));
    fireEvent.click(one("#read-source-Q-01"));
    await waitFor(() => expect(text("[data-source-of] [data-chosen]").trim()).toBe("#### Q-01"));
    expect(document.querySelector("[data-choice]")).toBeNull();
    fireEvent.click(one("#read-rendered"));
    await waitFor(() => expect(document.querySelectorAll("[data-choice]")).toHaveLength(2));
    expect(text("[data-choice-field=Suggested]")).toContain("Suggested");
  });

  it("links a superseded decision to its successor and to the current decision", async () => {
    const spec = copy(goldens.expire);
    const { requirements } = spec.records;
    const first = requirements.choices[1]!;
    requirements.choices[0]!.effective = "DEC-03";
    first.state = "superseded";
    first.effective = "DEC-03";
    requirements.choices.push(
      {
        ...first,
        id: "DEC-02",
        line: 61,
        links: [
          { relation: "Supersedes", id: "DEC-01", line: 65 },
          { relation: "Defers", id: "Q-01", line: 66 },
        ],
      },
      {
        ...first,
        id: "DEC-03",
        line: 72,
        state: "recorded",
        effective: "",
        links: [
          { relation: "Supersedes", id: "DEC-02", line: 76 },
          { relation: "Answers", id: "Q-01", line: 77 },
        ],
      },
      {
        ...first,
        id: "AMD-01",
        line: 85,
        state: "pending",
        effective: "",
        links: [{ relation: "Changes", id: "DEC-01", line: 90 }],
      },
    );
    openSpec(at(spec, "/read/requirements"), spec);
    await drawn();
    const ids = (id: string, group: string) =>
      [...one(`[data-choice=${id}] [role=group][aria-label="${group}"]`).querySelectorAll("a")].map(
        (link) => link.id,
      );
    expect(ids("Q-01", "Effective")).toEqual(["read-Q-01-to-DEC-03"]);
    expect(text("#read-Q-01-to-DEC-03-title")).toContain("Effective");
    expect(text("#read-Q-01-to-DEC-01-title")).toContain("Prior decisions");
    expect(text("#read-DEC-01-to-AMD-01-title")).toContain("Amended by");
    expect(ids("Q-01", "Prior decisions")).toEqual(["read-Q-01-to-DEC-01", "read-Q-01-to-DEC-02"]);
    expect(ids("DEC-01", "Affects")).toEqual([
      "read-DEC-01-to-FR-01",
      "read-DEC-01-to-AC-01",
      "read-DEC-01-to-IMP-01",
    ]);
    expect(ids("DEC-01", "Amended by")).toEqual(["read-DEC-01-to-AMD-01"]);
    expect(ids("DEC-01", "Superseded by")).toEqual(["read-DEC-01-to-DEC-02"]);
    expect(ids("DEC-01", "Effective")).toEqual(["read-DEC-01-to-DEC-03"]);
    expect(one("#read-DEC-01-to-DEC-03").getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=72"),
    );
    expect(one("#read-DEC-01-to-DEC-02").getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=61"),
    );
  });

  it("follows a delegated question across files and reports the deferral in Portuguese", async () => {
    const spec = copy(goldens.expire);
    const { plan, requirements } = spec.records;
    const decision = requirements.choices.pop()!;
    const question = requirements.choices[0]!;
    question.state = "deferred";
    question.condition = "The first pilot ends.";
    question.fields = {
      "Delegated to": "Plan",
      Impact: "Long delays hold seats.",
      Suggested: "Check every minute.",
    };
    decision.links[0]!.relation = "Defers";
    plan.choices.push(decision);
    const split = requirements.html.indexOf('<h4 data-line="56">');
    plan.html = requirements.html.slice(split);
    plan.lines = 66;
    requirements.html = requirements.html.slice(0, split);
    openSpec(at(spec, "/read/requirements"), spec, {
      "/api/project": { name: "teste", language: "pt-BR" },
    });
    await drawn();
    expect(text("[data-outstanding]")).toContain("Requer atenção");
    expect(text("[data-outstanding]")).toContain("The first pilot ends.");
    expect(text("[data-choice=Q-01] header")).toContain("Adiada");
    expect(text("[data-choice=Q-01] header")).toContain("Delegada a Plano");
    expect(one("#read-Q-01-to-DEC-01").closest("[role=group]")?.getAttribute("aria-label")).toBe(
      "Em vigor",
    );
    expect(text("[data-choice-field=Suggested]")).toContain("Sugestão");
    fireEvent.click(one("#read-Q-01-to-DEC-01"));
    await waitFor(() =>
      expect(one("[data-rendered-of=plan] [data-chosen]").dataset.choice).toBe("DEC-01"),
    );
    expect(one("#read-DEC-01-to-Q-01").getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=45"),
    );
    fireEvent.click(one("#read-DEC-01-to-Q-01"));
    await waitFor(() =>
      expect(one("[data-rendered-of=requirements] [data-chosen]").dataset.choice).toBe("Q-01"),
    );
  });

  it("translates metadata tokens without translating identities, scopes or citations", async () => {
    const spec = copy(goldens.expire);
    const { choices } = spec.records.requirements;
    choices[0]!.fields.For = "Plan";
    choices[1]!.fields = {
      "Decided by": "Plan",
      Scope: "Before release",
      Date: "Before release",
      Source: "Unrecorded",
    };
    openSpec(at(spec, "/read/requirements"), spec, {
      "/api/project": { name: "teste", language: "pt-BR" },
    });
    await drawn();
    expect(text("[data-choice=Q-01] header")).toContain("Para Plan");
    expect(text("[data-choice=Q-01] header")).not.toContain("Para Plano");
    const values = [...one("[data-choice=DEC-01] header").querySelectorAll("b")].map(
      (b) => b.textContent,
    );
    expect(values).toEqual(["Before release", "Plan", "Antes da publicação", "Unrecorded"]);
  });

  it("moves keyboard focus to the whole criterion when the line marks its title", async () => {
    const spec = goldens.expire;
    openSpec(at(spec, "/read/requirements"), spec);
    await drawn();
    const link = one("#read-DEC-01-to-AC-01");
    link.focus();
    fireEvent.click(link);
    await waitFor(() => expect(document.activeElement).toBe(one("li[data-criterion=AC-01]")));
    expect(one("li[data-criterion=AC-01] [data-chosen]").textContent).toContain(
      spec.records.requirements.criteria[0]!.text,
    );
  });

  it("keeps an invalid declaration as original Markdown without interactive conclusions", async () => {
    const spec = copy(goldens.expire);
    const { requirements } = spec.records;
    requirements.choices = [];
    requirements.state = "invalid";
    requirements.diagnostics = [{ line: 60, code: "choice", message: "Mismatched answer" }];
    openSpec(at(spec, "/read/requirements"), spec);
    await drawn();
    expect(document.querySelector("[data-choice]")).toBeNull();
    expect(text('h4[data-line="56"]')).toBe("DEC-01");
    expect(text("[data-diagnostic]")).toContain("Mismatched answer");
  });
});
