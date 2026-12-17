import { cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../testing/test-goldens";
import { at, drawn, one, openSpec, text } from "../testing/test-view";

afterEach(cleanup);

describe("structured acceptance criteria", () => {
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
    expect(document.querySelector("[id^=read-trace-]")).toBeNull();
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
    fireEvent.click(one(`${a} [data-examples] > div button`));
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
    expect(text(`${row} details`)).toContain("FR-02 · NFR-01");
  });
});
