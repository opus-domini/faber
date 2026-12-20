import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../testing/test-goldens";
import { serve } from "../testing/test-serve";
import { at, drawn, english, one, openSpec, text } from "../testing/test-view";

afterEach(cleanup);

describe("structured acceptance criteria", () => {
  it("numbers only repeated When steps within the same scenario", async () => {
    const spec = copy(goldens.rotate);
    const scenarios = spec.records.requirements.criteria[0]!.scenarios;
    scenarios.unshift({
      line: 16,
      title: "Rotate twice",
      examples: null,
      steps: [
        { line: 17, keyword: "When", phase: "When", text: "the job runs" },
        { line: 18, keyword: "And", phase: "When", text: "a client requests a signature" },
        { line: 19, keyword: "Then", phase: "Then", text: "a new key signs" },
        { line: 20, keyword: "When", phase: "When", text: "the job runs again" },
        { line: 21, keyword: "Then", phase: "Then", text: "the same key signs" },
      ],
    });
    openSpec(at(spec, "/read/requirements"), spec);
    await drawn();
    const actions = document.querySelectorAll("[data-phase=When] > span:first-child");
    expect([...actions].map((label) => label.textContent)).toEqual([
      "When1",
      "And",
      "When2",
      "When",
    ]);
  });

  it("links to an example row and preserves the exact Markdown in Source", async () => {
    const spec = goldens.rotate;
    const record = spec.records.requirements;
    const examples = record.criteria[0]!.scenarios[0]!.examples!;
    const line = examples.header_line + 3;
    openSpec(at(spec, `/read/requirements?line=${line}`), spec);
    await drawn();
    const marked = "[data-rendered-of] tr[data-chosen]";
    await waitFor(() => expect(one(marked).dataset.line).toBe(String(line)));
    expect(text(marked)).toContain("90");
    expect(text("[data-acceptance]")).toContain("Keep the previous key for one day.");
    expect(document.querySelector("[id^=read-trace-AC-]")).toBeNull();
    expect(one("#read-trace-IMP-01").getAttribute("href")).toBe(at(spec, "/trace?impact=IMP-01"));
    fireEvent.click(one(`${marked} button`));
    expect(text("[data-phase=Given]")).toContain("aged 90 days");
    expect(text("[data-phase=Then]")).toContain("new key signs");
    expect(one(`${marked} button`).getAttribute("aria-pressed")).toBe("true");
    fireEvent.click(one("#read-source"));
    await waitFor(() => expect(text("[data-source-of]")).toEqual(record.source));
    expect(one("[data-source-of] [data-chosen]").dataset.line).toBe(String(line));
    fireEvent.click(one("#read-rendered"));
    await waitFor(() => expect(one(marked).dataset.line).toBe(String(line)));
    expect(text("[data-phase=Given]")).toContain("<days>");
    expect(document.querySelectorAll("[data-acceptance]")).toHaveLength(1);
  });

  it("keeps outlines independent and uses inert values without changing the AC result", async () => {
    const spec = copy(goldens.expire);
    const criterion = spec.records.requirements.criteria[0]!;
    const first = copy(goldens.rotate).records.requirements.criteria[0]!.scenarios[0]!;
    const second = structuredClone(first);
    second.line += 20;
    first.examples!.rows[1]![1] = "<img src=x> <days>";
    criterion.scenarios = [first, second];
    criterion.notes = [{ line: 90, text: "Note: Compare both cases." }];
    openSpec(at(spec, "/trace?ac=AC-01"), spec, {
      "/api/project": { name: "reservations", language: "pt-BR" },
    });
    await drawn();
    const a = `[data-scenario="${first.line}"]`;
    const b = `[data-scenario="${second.line}"]`;
    expect(text(a)).toContain("Esquema do cenário");
    expect(text("[data-acceptance]")).toContain("Note: Compare both cases.");
    const result = text("[data-steps]");
    fireEvent.click(one(`${a} tbody tr:last-child button`));
    fireEvent.click(one(`${b} tbody tr:first-child button`));
    expect(text(`${a} [data-phase=Then]`)).toContain("<img src=x> <days>");
    expect(document.querySelector(`${a} img`)).toBeNull();
    expect(text(`${b} [data-phase=Given]`)).toContain("aged 89 days");
    expect(text(`${a} [data-examples] > div button`)).toBe("Ver modelo");
    const reset = one(`${a} [data-examples] > div button`);
    reset.focus();
    fireEvent.click(reset);
    expect(document.activeElement).toBe(one(`${a} tbody tr:last-child button`));
    expect(text(`${a} [data-phase=Then]`)).toContain("<key>");
    expect(text(`${b} [data-phase=Then]`)).toContain("current key");
    fireEvent.click(one(`${b} tbody tr:first-child button`));
    expect(text(`${b} [data-phase=Then]`)).toContain("<key>");
    expect(text("[data-steps]")).toBe(result);
  });

  it("opens the corresponding trace from the rendered criterion", async () => {
    const spec = goldens.expire;
    const { app } = openSpec(at(spec, "/read/requirements"), spec);
    await drawn();
    fireEvent.click(one("#read-trace-AC-02"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ ac: "AC-02" }));
    expect(text("[data-chain]")).toContain("Keep confirmed seats");
    expect(text("[data-phase=Then]")).toContain("its seat stays taken");
  });

  it.each([
    ["/plan?m=M02&item=M02.VAL01", "[data-proves=AC-02]"],
    ["/review?rv=EVAL-001", "[data-criterion-result=AC-02]"],
  ])("expands the criterion in %s beside its result", async (route, row) => {
    const spec = goldens.expire;
    openSpec(at(spec, route), spec);
    await drawn();
    const detail = one(`${row} details`);
    expect(detail.hasAttribute("open")).toBe(false);
    fireEvent.click(one(`${row} summary`));
    expect(detail.hasAttribute("open")).toBe(true);
    expect(text(`${row} [data-phase=Then]`)).toContain("its seat stays taken");
    expect(one(`${row} #requirement-AC-02-FR-02`).getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=20"),
    );
    expect(one(`${row} #requirement-AC-02-NFR-01`).getAttribute("href")).toBe(
      at(spec, "/read/requirements?line=22"),
    );
  });

  it.each(["/plan?m=M02&item=M02.VAL01", "/review?rv=EVAL-001"])(
    "clears an example on a new requirements revision in %s",
    async (route) => {
      const spec = copy(goldens.expire);
      spec.records.requirements.criteria[1]!.scenarios = copy(
        goldens.rotate,
      ).records.requirements.criteria[0]!.scenarios;
      openSpec(at(spec, route), spec);
      await drawn();
      const detail = "[data-criterion-details=AC-02]";
      fireEvent.click(one(`${detail} summary`));
      fireEvent.click(one(`${detail} tbody tr:first-child button`));
      expect(text(`${detail} [data-phase=Given]`)).toContain("aged 89 days");
      const update = copy(spec);
      update.records.requirements.digest = "sha256:changed";
      update.records.requirements.criteria[1]!.scenarios[0]!.examples!.rows.reverse();
      serve({ "/api/project": english, [`/api/specs/${spec.id}`]: update });
      fireEvent.click(one("#read-again"));
      await waitFor(() => expect(text(`${detail} tbody tr:first-child`)).toContain("90"));
      expect(one(detail).hasAttribute("open")).toBe(true);
      expect(text(`${detail} [data-phase=Given]`)).toContain("aged <days> days");
      expect(document.querySelector(`${detail} [aria-pressed=true]`)).toBeNull();
    },
  );

  it.each(["tight", "loose"])(
    "preserves internal links in %s lists and keeps example values inert",
    async (list) => {
      const spec = copy(goldens.expire);
      const req = spec.records.requirements;
      const outline = copy(goldens.rotate).records.requirements.criteria[0]!.scenarios[0]!;
      req.criteria[0]!.scenarios = [outline];
      const step = outline.steps[0]!;
      step.text = "a key aged <days> days in [Plan](plan.md)";
      outline.examples!.rows[0]![0] = "[Fake](review.md)";
      const line = req.criteria[0]!.line;
      const title = 'AC-01 (FR-01): Inspect the <span data-record-link="plan.md">Plan</span>';
      const heading = list === "tight" ? title : `<p data-line="${line}">${title}</p>`;
      req.html = `<ul><li data-criterion="AC-01" data-line="${line}">${heading}<ul data-line="${step.line}"><li data-line="${step.line}">Given a key aged <code>&lt;days&gt;</code> days in <span data-record-link="plan.md">Plan</span></li></ul></li></ul>`;
      const { app } = openSpec(at(spec, "/read/requirements"), spec);
      await drawn();
      const name = "[data-criterion=AC-01] strong[data-written]";
      expect(text(name)).toBe("Inspect the Plan");
      expect(one(`${name} a`).getAttribute("href")).toBe(at(spec, "/read/plan"));
      const given = "[data-acceptance=AC-01] [data-phase=Given]";
      fireEvent.click(one("[data-examples] tbody tr:first-child button"));
      expect(text(given)).toBe("Givena key aged [Fake](review.md) days in Plan");
      expect(document.querySelectorAll(`${given} a`)).toHaveLength(1);
      const link = one(`${given} a`);
      expect(link.getAttribute("href")).toBe(at(spec, "/read/plan"));
      fireEvent.click(link);
      await waitFor(() => expect(app.router.state.location.pathname).toBe(at(spec, "/read/plan")));
    },
  );
});

describe("links from a criterion to its requirements", () => {
  it.each(["/trace?ac=AC-01", "/plan?m=M01&item=M01.VAL01", "/review?rv=EVAL-001"])(
    "shows the declaration in Read, then restores the criterion and focus in %s",
    async (route) => {
      const spec = goldens.expire;
      const { app } = openSpec(at(spec, route), spec);
      await drawn();
      if (route.startsWith("/review")) fireEvent.click(one("#review-passes"));
      const detail = "[data-criterion-details=AC-01]";
      if (document.querySelector(detail)) fireEvent.click(one(detail + " summary"));
      const link = "#requirement-AC-01-NFR-01";
      one(link).focus();
      fireEvent.click(one(link));
      await waitFor(() =>
        expect(one("[data-requirement][data-chosen]").dataset.requirement).toBe("NFR-01"),
      );
      expect(app.router.state.location.href).toBe(at(spec, "/read/requirements?line=22"));
      act(() => app.router.history.back());
      await waitFor(() => expect(document.activeElement).toBe(one(link)));
      if (!route.startsWith("/trace")) expect(one(detail).hasAttribute("open")).toBe(true);
    },
  );
});
