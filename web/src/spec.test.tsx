import { createMemoryHistory } from "@tanstack/react-router";
import { act, cleanup, fireEvent, render, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import type { Spec } from "./api.gen";
import { Interface, createApp } from "./app";
import { copy, goldens } from "./test-goldens";
import { down, failing, serve } from "./test-serve";

afterEach(cleanup);

const english = { name: "reservations", language: "en" };

// open draws the address of a spec served with the answers given.
function open(path: string, spec: Spec, answers: Record<string, unknown> = {}) {
  const asked = serve({ "/api/project": english, [`/api/specs/${spec.id}`]: spec, ...answers });
  const app = createApp(createMemoryHistory({ initialEntries: [path] }));
  render(<Interface app={app} />);
  return { app, asked };
}

const at = (spec: Spec, rest = "") => `/specs/${spec.id}${rest}`;

async function drawn(): Promise<HTMLElement> {
  return waitFor(() => {
    const title = document.getElementById("view-title");
    expect(title).not.toBeNull();
    return title!;
  });
}

function one(selector: string): HTMLElement {
  const found = document.querySelector<HTMLElement>(selector);
  expect(found, selector).not.toBeNull();
  return found!;
}

function text(selector: string): string {
  return one(selector).textContent ?? "";
}

// before tells whether a comes before b in the order of the page.
function before(a: Element, b: Element): boolean {
  return Boolean(a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING);
}

// asking is the fixture spec as AC-14 sets it: the first evaluation approves,
// the second asks for changes with two findings open and one criterion that
// fails, and the third is pending.
function asking(): Spec {
  const spec = copy(goldens.expire);
  const [first, second, third] = spec.records.review.evaluations;
  spec.records.review.evaluations = [
    { ...second!, line: first!.line, revision: "a1b2c3d" },
    { ...first!, line: second!.line, revision: "f0254f2" },
    third!,
  ];
  spec.summary = { ...spec.summary, latest: 1, verdict: "CHANGES_REQUESTED", revision: "f0254f2" };
  return spec;
}

describe("the Overview", () => {
  it("says first where the latest completed evaluation stands, in its tone, and the pending one apart in grey", async () => {
    open(at(goldens.expire), goldens.expire);
    await drawn();
    const latest = one('[data-standing="latest"]');
    expect(latest.dataset.tone).toBe("green");
    expect(latest.textContent).toContain("The latest review approves.");
    expect(latest.textContent).toContain(
      "Evaluation 2 read d4e5f6a and left 1 finding open. No criterion fails.",
    );
    const pending = one('[data-standing="pending"]');
    expect(pending.dataset.tone).toBe("grey");
    expect(pending.textContent).toContain("Evaluation 3 at e5f6a7b is pending.");
    expect(pending.textContent).not.toContain("d4e5f6a");
  });

  it("names the evaluation that asks for changes, its revision, its open findings and the criterion that fails, before the purpose", async () => {
    open(at(goldens.expire), asking());
    await drawn();
    const latest = one('[data-standing="latest"]');
    expect(latest.dataset.tone).toBe("amber");
    expect(latest.textContent).toContain("The latest review asks for changes.");
    expect(latest.textContent).toContain("Evaluation 2 read f0254f2 and left 2 findings open.");
    expect(text('[data-failing="AC-02"]')).toBe("AC-02FAIL");
    const findings = [...document.querySelectorAll("[data-open-findings] [data-finding]")];
    expect(findings.map((row) => row.getAttribute("data-finding"))).toEqual(["REV-001", "REV-002"]);
    expect(before(findings[0]!, one("#overview-purpose-line"))).toBe(true);
    // The approval of the first evaluation colors its own row alone.
    const rows = [...document.querySelectorAll("[data-evaluation]")];
    expect(rows.map((row) => row.querySelector("[data-tone]")?.getAttribute("data-tone"))).toEqual([
      "green",
      "amber",
      "grey",
    ]);
  });

  it("shows the purpose with its line, the milestones, the final checks apart, the records and the latest four entries", async () => {
    open(at(goldens.expire), goldens.expire);
    await drawn();
    expect(text("[data-purpose-line]")).toBe("requirements.md L9");
    expect(text('[data-milestone="M01"]')).toContain("Release stale seats");
    expect(text('[data-milestone="M01"]')).toContain("reopened once");
    expect(text('[data-milestone="M01"]')).toContain("3 of 3");
    expect(text('[data-milestone="M02"]')).toContain("1 of 3");
    expect(text('[data-milestone="M02"]')).toContain("2 open");
    expect(text("[data-final]")).toContain("Final checks0 of 2");
    expect(
      [...document.querySelectorAll("[data-overview-record]")].map((row) =>
        row.getAttribute("data-overview-record"),
      ),
    ).toEqual(["requirements", "plan", "review"]);
    expect(text('[data-overview-record="requirements"] [data-counted]')).toBe("2 criteria");
    expect(text('[data-overview-record="plan"] [data-counted]')).toBe(
      "2 milestones · 6 items · 4 evidence entries",
    );
    expect(text('[data-overview-record="review"] [data-counted]')).toBe(
      "3 evaluations · 2 findings",
    );
    expect(
      [...document.querySelectorAll('[data-panel="overview-evidence"] [data-entry]')].map((e) =>
        e.getAttribute("data-entry"),
      ),
    ).toEqual(["50", "48", "46", "44"]);
    expect(text("#overview-all-entries")).toBe("All 4 entries");
  });

  it("leads each part to the view that holds it, and Back gives the focus back where it was", async () => {
    const { app } = open(at(goldens.expire), goldens.expire);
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
});

describe("the locks", () => {
  it("lock Plan, Trace, Evidence and Review of requirements alone, say why, and open the Overview", async () => {
    open(at(goldens.rotate), goldens.rotate);
    await drawn();
    const locked = [...document.querySelectorAll("nav [data-locked]")].map((tab) =>
      tab.getAttribute("data-view"),
    );
    expect(locked).toEqual(["plan", "trace", "evidence", "review"]);
    for (const tab of document.querySelectorAll("nav [data-locked]")) {
      expect(tab.tagName).toBe("SPAN");
      expect(tab.getAttribute("aria-disabled")).toBe("true");
    }
    expect(text('[data-locked][data-view="plan"]')).toContain("locked: plan.md does not exist.");
    const notice = text('[data-notice="locks"]');
    expect(notice).toContain("Locked: Plan, Trace, Evidence, Review.");
    expect(notice).toContain("plan.md does not exist.");
    expect(notice).toContain("review.md does not exist.");
    expect(document.querySelector("[data-milestone], [data-final], [data-count]")).toBeNull();
  });

  it("send the address of a locked view to the Overview, with the notice", async () => {
    const { app } = open(at(goldens.rotate, "/plan?item=M01.TASK01"), goldens.rotate);
    await drawn();
    expect(app.router.state.location.pathname).toBe(at(goldens.rotate));
    expect(text('[data-notice="locks"]')).toContain("plan.md does not exist.");
  });

  it("open a spec with no recognized record in Read, every other view locked, with one notice", async () => {
    const { app } = open(at(goldens.legacy), goldens.legacy);
    await drawn();
    expect(app.router.state.location.pathname).toBe(at(goldens.legacy, "/read/requirements"));
    const locked = [...document.querySelectorAll("nav [data-locked]")].map((tab) =>
      tab.getAttribute("data-view"),
    );
    expect(locked).toEqual(["overview", "plan", "trace", "evidence", "review"]);
    expect(document.querySelectorAll("[data-notice]")).toHaveLength(1);
    expect(text('[data-notice="locks"]')).toContain(
      "Faber does not recognize the format of these records",
    );
  });
});

describe("Read", () => {
  it("outlines the sections of a record, each leading to its heading", async () => {
    const { app } = open(at(goldens.expire, "/read/requirements"), goldens.expire);
    await drawn();
    const sections = [
      ...document.querySelectorAll('[data-outline="desk"] [data-outline-level="2"]'),
    ];
    expect(sections.map((link) => link.getAttribute("data-outline-line"))).toEqual([
      "7",
      "16",
      "23",
      "28",
    ]);
    fireEvent.click(sections[1]!);
    await waitFor(() => expect(app.router.state.location.search).toEqual({ line: 16 }));
    await waitFor(() =>
      expect(one('[data-rendered-of="requirements"] [data-chosen]').tagName).toBe("H2"),
    );
    expect(text('[data-rendered-of="requirements"] [data-chosen]')).toBe(
      "2. Requirements (FR / NFR)",
    );
  });

  it("shows the source as the file, byte for byte, and a diagnostic leads to its line", async () => {
    const { app } = open(at(goldens.expire, "/read/review?source=1"), goldens.expire);
    await drawn();
    expect(text('[data-source-of="review"]')).toBe(goldens.expire.records.review.source);
    fireEvent.click(one("#read-diagnostic-1"));
    await waitFor(() =>
      expect(app.router.state.location.search).toEqual({ source: true, line: 61 }),
    );
    await waitFor(() =>
      expect(one('[data-source-of="review"] [data-chosen]').getAttribute("data-line")).toBe("61"),
    );
  });

  it("says that a record is absent, that a record does not exist, and that a line is beyond the file", async () => {
    open(at(goldens.expire, "/read/research"), goldens.expire);
    await drawn();
    expect(text("[data-absent]")).toBe("research.md does not exist in this spec.");
    cleanup();
    open(at(goldens.expire, "/read/notes"), goldens.expire);
    await drawn();
    expect(text('[data-notice="missing"]')).toBe(
      "No record notes in a spec. Here are its requirements.",
    );
    cleanup();
    open(at(goldens.expire, "/read/plan?line=999"), goldens.expire);
    await drawn();
    expect(text('[data-notice="missing"]')).toBe("plan.md has no line 999.");
  });
});

describe("Sources", () => {
  it("gives each record its path, state, digest and lines, and its diagnostics lead to their lines", async () => {
    const { app } = open(at(goldens.expire), goldens.expire);
    await drawn();
    fireEvent.click(one("#sources-button"));
    expect(one("#sources").hasAttribute("open")).toBe(true);
    const review = one('[data-source="review"]');
    expect(review.textContent).toContain("specs/2026-12/15-expire-stale-reservations/review.md");
    expect(review.querySelector("[data-tone]")?.textContent).toBe("partial");
    expect(review.querySelector("[data-digest]")?.textContent).toBe(
      goldens.expire.records.review.digest,
    );
    expect(review.querySelector("[data-lines]")?.textContent).toBe("67");
    expect(one('[data-source="research"]').querySelector("[data-digest]")).toBeNull();
    fireEvent.click(one('[data-source="review"] [data-diagnostic="61"]'));
    await waitFor(() =>
      expect(app.router.state.location.pathname).toBe(at(goldens.expire, "/read/review")),
    );
    expect(app.router.state.location.search).toEqual({ line: 61 });
    expect(one("#sources").hasAttribute("open")).toBe(false);
  });
});

describe("the addresses", () => {
  it("name an item that does not exist in a notice, and keep the Plan", async () => {
    open(at(goldens.expire, "/plan?item=M99.TASK01"), goldens.expire);
    await drawn();
    expect(text('[data-notice="missing"]')).toBe("No item M99.TASK01 in this plan.");
    expect(one("[data-checklist]").dataset.checklist).toBe("M01");
  });

  it("name a criterion, an entry, an evaluation and a finding that do not exist, each in its view", async () => {
    const cases: [string, string][] = [
      ["/trace?ac=AC-99", "No criterion AC-99 in these requirements."],
      ["/evidence?entry=7", "No evidence entry at line 7 of the plan."],
      ["/review?rv=3", "No evaluation at line 3 of the review."],
      ["/review?rv=43&finding=REV-099", "No finding REV-099 in this review."],
    ];
    for (const [rest, notice] of cases) {
      const { app } = open(at(goldens.expire, rest), goldens.expire);
      await drawn();
      expect(text('[data-notice="missing"]')).toBe(notice);
      expect(app.router.state.location.pathname).toBe(at(goldens.expire, rest.split("?")[0]));
      cleanup();
    }
  });

  it("open the passage of a finding the address names, at its evaluation", async () => {
    open(at(goldens.expire, "/review?rv=43&finding=REV-002"), goldens.expire);
    await drawn();
    expect(one('[data-evaluation-line="43"]').hasAttribute("data-chosen")).toBe(true);
    expect(
      one('[data-panel="review-findings"] [data-finding="REV-002"]').hasAttribute("data-chosen"),
    ).toBe(true);
    expect(document.querySelector('[data-notice="missing"]')).toBeNull();
  });

  it("make each choice an entry of the history, undone by Back and redone by Forward", async () => {
    const { app } = open(at(goldens.expire, "/plan"), goldens.expire);
    await drawn();
    const choose = async (selector: string, search: object) => {
      const link = one(selector);
      link.focus();
      fireEvent.click(link);
      await waitFor(() => expect(app.router.state.location.search).toEqual(search));
    };
    await choose("#plan-m-M02", { m: "M02" });
    await choose("#plan-item-M02\\.VAL01", { m: "M02", item: "M02.VAL01" });
    await choose("#plan-item-M02\\.CLOSE01", { m: "M02", item: "M02.CLOSE01" });
    act(() => app.router.history.back());
    await waitFor(() =>
      expect(app.router.state.location.search).toEqual({ m: "M02", item: "M02.VAL01" }),
    );
    await waitFor(() => expect(document.activeElement?.id).toBe("plan-item-M02.CLOSE01"));
    act(() => app.router.history.back());
    await waitFor(() => expect(app.router.state.location.search).toEqual({ m: "M02" }));
    await waitFor(() => expect(document.activeElement?.id).toBe("plan-item-M02.VAL01"));
    act(() => app.router.history.back());
    await waitFor(() => expect(app.router.state.location.search).toEqual({}));
    await waitFor(() => expect(document.activeElement?.id).toBe("plan-m-M02"));
    act(() => app.router.history.forward());
    await waitFor(() => expect(app.router.state.location.search).toEqual({ m: "M02" }));
  });
});

describe("a reading that fails", () => {
  it("keeps the view, the facts and the time, says that the server does not answer, and goes when a reading succeeds", async () => {
    const spec = goldens.expire;
    const { app } = open(at(spec), spec);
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
  it("writes the frame and the Overview in Portuguese for a project in pt-BR, and every token as written", async () => {
    open(at(goldens.expire), asking(), { "/api/project": { name: "reservas", language: "pt-BR" } });
    await drawn();
    expect(text("#tab-overview")).toBe("Resumo");
    expect(text("#tab-evidence")).toBe("Evidências");
    expect(one("#read-again").getAttribute("aria-label")).toBe("Ler de novo");
    const latest = text('[data-standing="latest"]');
    expect(latest).toContain("A última revisão pede mudanças.");
    expect(latest).toContain("A avaliação 2 leu f0254f2 e deixou 2 achados em aberto.");
    expect(text('[data-evaluation="2"] [data-tone]')).toBe("CHANGES_REQUESTED");
    expect(document.title).toBe("Resumo · expire stale reservations · Faber");
  });
});
