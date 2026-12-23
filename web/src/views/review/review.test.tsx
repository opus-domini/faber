import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, parsed, text } from "../../testing/test-view";

afterEach(cleanup);

describe("the Review", () => {
  it("restores an expanded pass and the proof link that opened the evidence", async () => {
    const spec = copy(goldens.expire);
    const result = spec.records.review.evaluations[0]!.results.find((r) => r.status === "PASS")!;
    result.text += " The example `[EV-003](wrong)` was corrected. [EV-003](execution.md#ev-003)";
    result.sources = ["EV-003"];
    const { app } = openSpec(at(spec, "/review?rv=EVAL-001"), spec);
    await drawn();
    fireEvent.click(one("#review-passes"));
    expect(document.querySelectorAll('[data-passes] a[href*="entry=EV-003"]')).toHaveLength(1);
    expect(
      Array.from(
        document.querySelectorAll("[data-passes] [data-written] code"),
        (code) => code.textContent,
      ),
    ).toContain("[EV-003](wrong)");
    expect(text("[data-passes]")).not.toContain("execution.md#ev-003");
    const link = one('[data-passes] a[href*="entry=EV-003"]');
    link.focus();
    fireEvent.click(link);
    await waitFor(() => expect(text("#evidence-entry")).toContain("One reading of the clock"));
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement?.id).toBe(link.id));
    expect(one("[data-passes]").contains(document.activeElement)).toBe(true);
  });

  const rows = (group: string) => ids(`[data-group=${group}] [data-finding]`, "data-finding");

  it("restores a proof across evaluations, even after toggling the earlier passes", async () => {
    const spec = copy(goldens.expire);
    const result = spec.records.review.evaluations[1]!.results[0]!;
    result.text = "Verified in the prior round. [EVAL-001](#eval-001)";
    result.sources = ["EVAL-001"];
    const { app } = openSpec(at(spec, "/review?rv=EVAL-002"), spec);
    await drawn();
    fireEvent.click(one("#review-passes"));
    const link = one('[data-passes] a[href*="rv=EVAL-001"]');
    link.focus();
    fireEvent.click(link);
    await waitFor(() => expect(app.router.state.location.search).toEqual({ rv: "EVAL-001" }));
    expect(document.querySelector("[data-passes]")).toBeNull();
    fireEvent.click(one("#review-passes"));
    fireEvent.click(one("#review-passes"));
    act(() => app.router.history.back());
    await waitFor(() =>
      expect(document.activeElement).toBe(one('[data-passes] a[href*="rv=EVAL-001"]')),
    );
  });

  it("leaves image syntax intact when a legitimate citation shares its target", async () => {
    const spec = copy(goldens.expire);
    const result = spec.records.review.evaluations[1]!.results[0]!;
    result.text = "Real source [EV-003](execution.md#ev-003). Image ![EV-003](execution.md#ev-003)";
    result.sources = ["EV-003"];
    openSpec(at(spec, "/review?rv=EVAL-002"), spec);
    await drawn();
    fireEvent.click(one("#review-passes"));
    expect(text("[data-passes]")).toContain("Image ![EV-003](execution.md#ev-003)");
    expect(document.querySelectorAll('[data-passes] a[href*="entry=EV-003"]')).toHaveLength(1);
  });

  it("reopens the passing criteria on return from a source line", async () => {
    const { app } = openSpec(at(goldens.expire, "/review?rv=EVAL-001"), goldens.expire);
    await drawn();
    fireEvent.click(one("#review-passes"));
    const link = one('[data-passes] a[href*="/read/review"]');
    link.focus();
    fireEvent.click(link);
    await waitFor(() => expect(app.router.state.location.pathname).toContain("/read/review"));
    act(() => app.router.history.back());
    await waitFor(() =>
      expect(document.activeElement).toBe(one('[data-passes] a[href*="/read/review"]')),
    );
  });

  it("links a finding decision to checked evidence and the earlier evaluation", async () => {
    const spec = copy(goldens.expire);
    const decision = spec.records.review.evaluations[1]!.decisions.find((d) => d.id === "REV-001")!;
    decision.text += " Refer to [EV-003](execution.md#ev-003) and [EVAL-001](#eval-001).";
    decision.sources = ["EV-003", "EVAL-001"];
    openSpec(at(spec, "/review?rv=EVAL-002&finding=REV-001"), spec);
    await drawn();
    const links = [...one('[data-decision="EVAL-002"] [data-written]').querySelectorAll("a")].map(
      (a) => a.href,
    );
    expect(links.some((h) => h.includes("/evidence?entry=EV-003"))).toBe(true);
    expect(links.some((h) => h.includes("/review?rv=EVAL-001"))).toBe(true);
  });

  it("opens on the latest completed evaluation, with the findings open at it and those it resolved", async () => {
    openSpec(at(goldens.expire, "/review"), goldens.expire);
    await drawn();
    expect(one('[data-evaluation-line="56"]').hasAttribute("data-chosen")).toBe(true);
    expect(
      [...document.querySelectorAll("[data-evaluation-line]")].map((row) => [
        row.querySelector("b")?.textContent,
        row.textContent.includes("Latest"),
      ]),
    ).toEqual([
      ["Evaluation 3", false],
      ["Evaluation 2", true],
      ["Evaluation 1", false],
    ]);
    expect(rows("review-open")).toEqual(["REV-002"]);
    expect(rows("review-resolved")).toEqual(["REV-001"]);
    expect(text('[data-group=review-open] [data-finding="REV-002"]')).toContain("No decision yet");
    expect(document.querySelector("[data-not-latest]")).toBeNull();
  });

  it("says of each finding an earlier evaluation left open what a later one decided of it", async () => {
    openSpec(at(goldens.expire, "/review?rv=EVAL-001"), goldens.expire);
    await drawn();
    expect(rows("review-open")).toEqual(["REV-001", "REV-002"]);
    expect(
      [...document.querySelectorAll("[data-group=review-open] [data-finding]")].map(
        (row) => row.lastElementChild?.textContent,
      ),
    ).toEqual(["Resolved in EVAL-002", "Partial in EVAL-002"]);
    // Only a verdict and a result have a color of their own.
    expect(ids("[data-fate] [data-tone]", "data-tone")).toEqual(["grey", "grey"]);
    expect(text("[data-group=review-resolved] p")).toBe("This evaluation resolved no finding.");
    expect(one("#review-latest").getAttribute("href")).toBe(
      `${at(goldens.expire, "/review")}?rv=EVAL-002`,
    );
  });

  it("lists the results that do not pass with their explanation, and the passes behind their count", async () => {
    openSpec(at(goldens.expire, "/review?rv=EVAL-001"), goldens.expire);
    await drawn();
    expect(ids("[data-tally]", "data-tally")).toEqual(["PASS", "FAIL"]);
    expect(ids("[data-not-passing] [data-criterion-result]", "data-criterion-result")).toEqual([
      "AC-02",
    ]);
    expect(document.querySelector("[data-passes]")).toBeNull();
    const toggle = one("#review-passes");
    expect(toggle.textContent).toBe("Show 1 passing criterion");
    fireEvent.click(toggle);
    expect(ids("[data-passes] [data-criterion-result]", "data-criterion-result")).toEqual([
      "AC-01",
    ]);
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    // A pass the reader asked to see is whole, as the others are.
    expect(document.querySelector("[data-criterion-result] .truncate")).toBeNull();
  });

  it("uses the project language for severity, decisions and results without losing the original codes", async () => {
    const pt = { "/api/project": { name: "reservas", language: "pt-BR" } };
    openSpec(at(goldens.expire, "/review?rv=EVAL-001"), goldens.expire, pt);
    await drawn();
    const group = '[data-group="review-open"]';
    expect(text(`${group} [data-token="MAJOR"]`)).toBe("Alta");
    expect(text(`${group} [data-token="MINOR"]`)).toBe("Baixa");
    expect(text(`${group} [data-token="RESOLVED"]`)).toBe("Resolvido");
    expect(text(`${group} [data-token="PARTIAL"]`)).toBe("Parcial");
    expect(text('[data-not-passing] [data-token="FAIL"]')).toBe("Não atendido");
    expect(one('[data-not-passing] [data-token="FAIL"]').title).toBe("Valor registrado · FAIL");
    expect(text('[data-tally="PASS"]')).toContain("Atendido");
    expect(text("#review-passes")).toBe("Mostrar 1 critério atendido");
    cleanup();
    openSpec(at(goldens.expire, "/review?rv=EVAL-002"), goldens.expire, pt);
    await drawn();
    expect(text('[data-tally="PASS"]')).toContain("Atendidos");
    expect(text("#review-passes")).toBe("Mostrar 2 critérios atendidos");
  });

  it("opens a finding with its passage as written and the decision of the evaluation", async () => {
    openSpec(at(goldens.expire, "/review?rv=EVAL-002&finding=REV-001"), goldens.expire);
    await drawn();
    const detail = one('[data-finding-detail="REV-001"]');
    expect(detail.querySelector("[data-passage]")!.innerHTML).toBe(
      parsed(goldens.expire.records.review.findings[0]!.passage.html),
    );
    expect(text('[data-decision="EVAL-002"]')).toContain("Outcome in EVAL-002Resolved");
    expect(one('[data-group=review-resolved] [data-finding="REV-001"]').dataset.chosen).toBe("");
    expect(one('[data-review-finding="REV-001"]').dataset.chosen).toBe("");
  });

  it("quotes the summary and the next steps of the evaluation, each with its line", async () => {
    openSpec(at(goldens.expire, "/review?rv=EVAL-002"), goldens.expire);
    await drawn();
    expect(text("[data-written-part=summary]")).toContain("Criteria · 2 pass.");
    expect(text("#review-summary-line")).toBe("review.md L65");
    expect(text("[data-written-part=next]")).toContain("Open at this revision · REV-002.");
    cleanup();
    openSpec(at(goldens.expire, "/review?rv=EVAL-003"), goldens.expire);
    await drawn();
    expect(document.querySelector("[data-written-part]")).toBeNull();
  });
});

describe("what changed since the evaluation before", () => {
  it("counts the findings and the criteria, and gives both results of each that changed", async () => {
    openSpec(at(goldens.expire, "/review?rv=EVAL-002"), goldens.expire);
    await drawn();
    expect(text("[data-since-counts]")).toBe(
      "Findings · 1 resolved, 0 new · Criteria · 1 changed, 1 unchanged",
    );
    expect(ids("[data-changed]", "data-changed")).toEqual(["AC-02"]);
    expect(one("[data-changed]").dataset.change).toBe("FAIL PASS");
    expect(ids("[data-changed] summary [data-tone]", "data-tone")).toEqual(["red", "green"]);
    const written = [...document.querySelectorAll("[data-changed] dd")].map((d) => d.textContent);
    expect(written[0]).toContain("A confirmed reservation lost its seat");
    expect(written[1]).toContain("TestSweepKeepsConfirmed holds the row.");
  });

  it("is absent for the first evaluation and for one that is pending", async () => {
    for (const rv of ["EVAL-001", "EVAL-003"]) {
      openSpec(at(goldens.expire, `/review?rv=${rv}`), goldens.expire);
      await drawn();
      expect(document.querySelector("[data-since]")).toBeNull();
      cleanup();
    }
  });

  it("opens the criterion again on return from its trace", async () => {
    const { app } = openSpec(at(goldens.expire, "/review?rv=EVAL-002"), goldens.expire);
    await drawn();
    fireEvent.click(one("[data-changed] summary"));
    const link = one("#review-trace-since-AC-02");
    link.focus();
    fireEvent.click(link);
    await waitFor(() => expect(app.router.state.location.search).toEqual({ ac: "AC-02" }));
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement?.id).toBe("review-trace-since-AC-02"));
    expect(one("[data-changed]").hasAttribute("open")).toBe(true);
  });
});

describe("the open findings of the Review", () => {
  it("keep the decision that left a finding open, shown when the row opens", async () => {
    openSpec(at(goldens.expire, "/review?rv=EVAL-002&finding=REV-002"), goldens.expire);
    await drawn();
    const detail = one('[data-finding-detail="REV-002"]');
    expect(one('[data-group=review-open] [data-finding="REV-002"]').dataset.chosen).toBe("");
    expect(detail.querySelector("[data-decision] [data-tone]")?.textContent).toBe("Partial");
  });

  it("give at the last evaluation the decision that kept each one open", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations.pop();
    openSpec(at(spec, "/review"), spec);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-group=review-open] [data-finding]")].map(
        (row) => row.lastElementChild?.textContent,
      ),
    ).toEqual(["Partial"]);
  });

  it("say at the last evaluation which one it raised, and nothing of one an earlier one left open", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations.at(-1)!.open.push("REV-003");
    openSpec(at(spec, "/review?rv=EVAL-003"), spec);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-group=review-open] [data-finding]")].map(
        (row) => row.lastElementChild?.textContent,
      ),
    ).toEqual(["", "New at this evaluation"]);
  });

  it("follow a finding over the whole review: where it was raised, what named it and each decision", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[2]!.outcomes[0]!.findings = ["REV-001"];
    openSpec(at(spec, "/review?rv=EVAL-001&finding=REV-001"), spec);
    await drawn();
    expect(text("[data-raised]")).toBe("Raised in EVAL-001");
    expect(one("#entry-REV-001-EV-003").getAttribute("href")).toBe(
      at(spec, "/evidence?entry=EV-003"),
    );
    expect(ids("[data-finding-detail] [data-decision]", "data-decision")).toEqual(["EVAL-002"]);
    expect(one('[data-decision="EVAL-002"] h4 a').getAttribute("href")).toBe(
      at(spec, "/review?rv=EVAL-002&finding=REV-001"),
    );
    cleanup();
    openSpec(at(spec, "/review?rv=EVAL-001&finding=REV-002"), spec);
    await drawn();
    expect(text("[data-answered]")).toContain("No evidence entry names this finding.");
  });

  it("opens beside an evaluation that neither leaves it open nor resolves it", async () => {
    openSpec(at(goldens.expire, "/review?rv=EVAL-003&finding=REV-001"), goldens.expire);
    await drawn();
    expect(document.querySelector("[data-notice]")).toBeNull();
    expect(text("#review-evaluation")).toBe("Evaluation 3 of 3");
    expect(one('[data-finding-detail="REV-001"]')).toBeDefined();
    expect(document.querySelector("[data-place]")).toBeNull();
  });
});

describe("the place of a finding in the Review", () => {
  // The rows of the list stand under the window; the detail stands on it.
  const revealed = async (path: string) => {
    vi.spyOn(Element.prototype, "getBoundingClientRect").mockImplementation(function (
      this: Element,
    ) {
      return new DOMRect(0, this.id.startsWith("review-finding-") ? 4000 : 10, 100, 40);
    });
    const scroll = vi.spyOn(Element.prototype, "scrollIntoView");
    openSpec(at(goldens.expire, path), goldens.expire);
    await drawn();
    await act(() => new Promise((done) => requestAnimationFrame(done)));
    return scroll.mock.contexts.map((element) => (element as Element).id);
  };

  afterEach(() => vi.restoreAllMocks());

  it("brings the row of one the address chooses into sight", async () => {
    expect(await revealed("/review?rv=EVAL-002&finding=REV-002")).toEqual([
      "review-finding-REV-002",
    ]);
  });

  it("stays at the verdict when the view opens the first finding by itself", async () => {
    expect(await revealed("/review?rv=EVAL-002")).toEqual([]);
    expect(one("[data-chosen=first]")).toBeDefined();
  });
});

describe("the evaluations of the Review", () => {
  it("lead from the head of one to the one before and after, and the last has no next", async () => {
    openSpec(at(goldens.expire, "/review?rv=EVAL-002"), goldens.expire);
    await drawn();
    const base = at(goldens.expire, "/review");
    expect(one("#review-head-previous").getAttribute("href")).toBe(`${base}?rv=EVAL-001`);
    expect(one("#review-head-next").getAttribute("href")).toBe(`${base}?rv=EVAL-003`);
    cleanup();
    openSpec(at(goldens.expire, "/review?rv=EVAL-003"), goldens.expire);
    await drawn();
    expect(document.querySelector("#review-head-next")).toBeNull();
    expect(one("[data-head-arrows] > :last-child").getAttribute("aria-disabled")).toBe("true");
  });

  it("have no arrows when the review holds one", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations = spec.records.review.evaluations.slice(0, 1);
    spec.summary.latest = 0;
    openSpec(at(spec, "/review"), spec);
    await drawn();
    expect(document.querySelector("[data-head-arrows]")).toBeNull();
    expect(one("[data-selector]").querySelectorAll("a, [aria-disabled]")).toHaveLength(0);
  });

  it("write the commit of a revision as code and the words after it as the review writes them", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations[1]!.revision = "d4e5f6a0b1 on the branch `fix/expire`";
    openSpec(at(spec, "/review?rv=EVAL-002"), spec);
    await drawn();
    const revision = one("[data-evaluation] dd[data-written]");
    expect([...revision.querySelectorAll("code")].map((code) => code.textContent)).toEqual([
      "d4e5f6a0b1",
      "fix/expire",
    ]);
    expect(revision.textContent).toBe("d4e5f6a0b1 on the branch fix/expire");
  });
});
