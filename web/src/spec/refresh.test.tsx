import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../testing/test-goldens";
import { down, failing, serve } from "../testing/test-serve";
import { asking, at, drawn, english, one, openSpec, text } from "../testing/test-view";

afterEach(cleanup);

describe("reading again", () => {
  it("keeps the view and its address when the new facts lock it, and says so in place, as the attention of the window does", async () => {
    const spec = goldens.expire;
    const { app } = openSpec(at(spec, "/plan?item=M01.VAL01"), spec);
    await drawn();
    const locked = copy(spec);
    // The plan of a spec with requirements alone: plan.md does not exist.
    locked.records.plan = copy(goldens.rotate).records.plan;
    locked.summary.plan = copy(goldens.rotate).summary.plan;
    serve({ "/api/project": english, [`/api/specs/${spec.id}`]: locked });
    fireEvent.click(one("#read-again"));
    await waitFor(() => expect(text('[data-notice="locks"]')).toContain("plan.md does not exist."));
    expect(document.querySelector("[data-plan-item]")).toBeNull();
    expect(app.router.state.location.pathname).toBe(at(spec, "/plan"));
    expect(app.router.state.location.search).toEqual({ item: "M01.VAL01" });
    serve({ "/api/project": english, [`/api/specs/${spec.id}`]: spec });
    fireEvent.click(one("#read-again"));
    await waitFor(() =>
      expect(document.querySelector('[data-plan-item="M01.VAL01"]')).not.toBeNull(),
    );
    expect(document.querySelector('[data-notice="locks"]')).toBeNull();
    // The window that gets the attention back reads the same way.
    serve({ "/api/project": english, [`/api/specs/${spec.id}`]: locked });
    await act(() => app.queryClient.invalidateQueries({ refetchType: "none" }));
    act(() => {
      window.dispatchEvent(new Event("focus"));
    });
    await waitFor(() => expect(text('[data-notice="locks"]')).toContain("plan.md does not exist."));
    // The attention comes back again, with these facts read: the view stays.
    act(() => {
      window.dispatchEvent(new Event("focus"));
    });
    await act(() => new Promise((settled) => setTimeout(settled, 100)));
    expect(app.router.state.location.pathname).toBe(at(spec, "/plan"));
    expect(app.router.state.location.search).toEqual({ item: "M01.VAL01" });
  });
});

describe("a reading that fails", () => {
  it("keeps the focus on the control to read again of a spec whose first reading failed", async () => {
    const spec = goldens.expire;
    openSpec(at(spec), spec, { [`/api/specs/${spec.id}`]: down });
    await waitFor(() => expect(document.querySelector('[data-notice="failure"]')).not.toBeNull());
    const pressed = one("#read-again");
    pressed.focus();
    fireEvent.click(pressed);
    // The page draws again, failing again: the focus is on its new control.
    await waitFor(() => expect(document.activeElement?.id).toBe("read-again"));
    serve({ "/api/project": english, [`/api/specs/${spec.id}`]: spec });
    fireEvent.click(one("#read-again"));
    await drawn();
    await waitFor(() => expect(document.activeElement?.id).toBe("read-again"));
    expect(document.querySelector('[data-notice="failure"]')).toBeNull();
  });

  it("reads a spec whose first reading failed again when the window gets the attention back", async () => {
    const spec = goldens.expire;
    const { app } = openSpec(at(spec), spec, { [`/api/specs/${spec.id}`]: down });
    await waitFor(() =>
      expect(text('[data-notice="failure"]')).toBe(
        "The server does not answer. Run faber ui again, then read again.",
      ),
    );
    expect(one("#read-again").getAttribute("aria-label")).toBe("Read again");
    serve({ "/api/project": english, [`/api/specs/${spec.id}`]: spec });
    act(() => {
      window.dispatchEvent(new Event("focus"));
    });
    await drawn();
    expect(document.querySelector('[data-notice="failure"]')).toBeNull();
    expect(app.router.state.location.pathname).toBe(at(spec));
  });

  it("keeps the view, the facts and the time, says that the server does not answer, and goes when a reading succeeds", async () => {
    const spec = goldens.expire;
    const { app } = openSpec(at(spec), spec);
    await drawn();
    const time = one("[data-read-at]").dataset.readAt;
    serve({ "/api/project": english, [`/api/specs/${spec.id}`]: down });
    // A suspense query stays fresh for a second after a reading, so the
    // reading is made stale before the window gets the focus back.
    await act(() => app.queryClient.invalidateQueries({ refetchType: "none" }));
    act(() => {
      window.dispatchEvent(new Event("focus"));
    });
    await waitFor(() =>
      expect(text('[data-notice="failure"]')).toBe(
        "The server does not answer. Run faber ui again, then read again.",
      ),
    );
    expect(app.router.state.location.pathname).toBe(at(spec));
    expect(one("[data-read-at]").dataset.readAt).toBe(time);
    expect(one('[data-standing="latest"]')).toBeDefined();
    serve({
      "/api/project": english,
      [`/api/specs/${spec.id}`]: failing(500, "specs/2026-12: is a symbolic link"),
    });
    fireEvent.click(one("#read-again"));
    await waitFor(() =>
      expect(text('[data-notice="failure"]')).toBe(
        "The spec could not be read: specs/2026-12: is a symbolic link",
      ),
    );
    expect(app.router.state.location.pathname).toBe(at(spec));
    serve({ "/api/project": english, [`/api/specs/${spec.id}`]: spec });
    fireEvent.click(one("#read-again"));
    await waitFor(() => expect(document.querySelector('[data-notice="failure"]')).toBeNull());
    expect(Number(one("[data-read-at]").dataset.readAt)).toBeGreaterThan(Number(time));
  });
});

describe("the language", () => {
  it("labels verdicts in Portuguese for a project in pt-BR and keeps the recorded value", async () => {
    openSpec(at(goldens.expire), asking(), {
      "/api/project": { name: "reservas", language: "pt-BR" },
    });
    await drawn();
    expect(text("#tab-overview")).toBe("Resumo");
    expect(text("#tab-evidence")).toBe("Evidências");
    expect(one("#read-again").getAttribute("aria-label")).toBe("Ler de novo");
    const latest = text('[data-standing="latest"]');
    expect(latest).toContain("Alterações solicitadas");
    expect(latest).toContain("2 achados em aberto. 1 de 2 critérios não passa.");
    expect(latest).toContain("Revisãof0254f2");
    expect(text('[data-evaluation="2"] [data-tone]')).toBe("Alterações solicitadas");
    expect(text("#line-indicator-review [data-tone]")).toBe("Alterações solicitadas");
    expect(one('[data-evaluation="2"] [data-verdict]').title).toBe(
      "Veredito registrado · CHANGES_REQUESTED",
    );
    expect(document.title).toBe("Resumo · expire stale reservations · Faber");
  });

  it("writes a count of one in the singular in Portuguese", async () => {
    const pt = { "/api/project": { name: "reservas", language: "pt-BR" } };
    openSpec(at(goldens.expire, "/plan?m=M02&filter=open"), goldens.expire, pt);
    await drawn();
    expect([...document.querySelectorAll("[data-group-count]")].map((c) => c.textContent)).toEqual([
      "1 de 1",
      "1 de 1",
    ]);
    expect(text("[data-plan-milestone=M01] [data-reopened]")).toBe("reaberto em 1 entrada");
    cleanup();
    openSpec(at(goldens.expire, "/review"), goldens.expire, pt);
    await drawn();
    const [, second, first] = document.querySelectorAll("[data-evaluation-line]");
    expect(first?.textContent).toContain("2 em aberto · 0 resolvidos");
    expect(second?.textContent).toMatch(/1 em aberto · 1 resolvido(?!s)/);
  });

  it("writes the state of each record in Portuguese, which no record writes", async () => {
    const spec = copy(goldens.expire);
    spec.records.research = { ...spec.records.research, state: "absent" };
    spec.records.plan = { ...spec.records.plan, state: "partial" };
    openSpec(at(spec, "/read/research"), spec, {
      "/api/project": { name: "reservas", language: "pt-BR" },
    });
    await drawn();
    expect(text('[data-read-record="research"] > span')).toBe("Ausente");
    expect(text("[data-record-head] [data-tone]")).toBe("Ausente");
    fireEvent.click(one("#sources-button"));
    expect(
      [...document.querySelectorAll("[data-source] h3 [data-tone]")].map(
        (mark) => mark.textContent,
      ),
    ).toEqual(["Reconhecido", "Ausente", "Parcial", "Reconhecido", "Parcial"]);
  });
});
