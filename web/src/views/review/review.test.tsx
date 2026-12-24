import { act, cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import type { Evaluation, Spec } from "../../api.gen";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, parsed, text } from "../../testing/test-view";

afterEach(cleanup);

async function open(rest: string, spec: Spec = goldens.expire, answers = {}) {
  const { app } = openSpec(at(spec, rest), spec, answers);
  await drawn();
  return app;
}

// changed is the fixture with one of its evaluations changed.
function changed(index: number, change: (evaluation: Evaluation) => void): Spec {
  const spec = copy(goldens.expire);
  change(spec.records.review.evaluations[index]!);
  return spec;
}

const rows = (group: string) => ids(`[data-group=${group}] [data-finding]`, "data-finding");

describe("an evaluation in the Review", () => {
  it("opens the latest one: its verdict, its title and what it does not cover come first", async () => {
    await open("/review");
    expect(one('[data-evaluation-line="82"]').dataset.chosen).toBe("");
    expect(text("#review-evaluation")).toBe("Evaluation 2 of 2");
    expect(text("[data-evaluation] .verdict-line")).toBe("Approved2026-12-16 · d4e5f6a");
    expect(text("[data-evaluation-title]")).toBe("The sweep keeps a seat that a guest confirms");
    expect(
      [...document.querySelectorAll("[data-not-covered] li")].map((row) => row.textContent.trim()),
    ).toEqual(["One region, with now fixed.", "The mobile client was read and not run. EVAL-001"]);
    expect(document.querySelector("[data-not-latest]")).toBeNull();
  });

  it("lists each evaluation with its verdict, its title and what it left open", async () => {
    await open("/review?rv=EVAL-001");
    expect(
      [...document.querySelectorAll("[data-evaluation-line]")].map((row) =>
        [...row.children].map((part) => part.textContent),
      ),
    ).toEqual([
      ["EVAL-0022026-12-16", "The sweep keeps a seat that a guest confirms", "Approved1 open"],
      ["EVAL-001Not recorded", "A confirmed seat can still be released", "Changes requested2 open"],
    ]);
    expect(text("[data-not-latest]")).toContain("This is not the latest evaluation.");
    expect(one("#review-latest").getAttribute("href")).toBe(
      `${at(goldens.expire, "/review")}?rv=EVAL-002`,
    );
  });

  it("says when it states no limit", async () => {
    await open(
      "/review?rv=EVAL-001",
      changed(0, (evaluation) => (evaluation.limits = [])),
    );
    expect(document.querySelector("[data-limits] li")).toBeNull();
    expect(text("p[data-limits]")).toBe("This evaluation states no limit.");
  });

  it("lists a criterion it puts off once, among the criteria", async () => {
    await open(
      "/review",
      changed(1, ({ results }) => {
        results[0] = { ...results[0]!, word: "Deferred", text: "After the release." };
      }),
    );
    expect(text("[data-limits]")).not.toContain("After the release.");
    expect(text("[data-result=Deferred]")).toContain("AC-02");
  });

  it("tells whether the project still is what it read, without judging it", async () => {
    const held = (known: boolean, now: boolean, commit = "") =>
      changed(1, (evaluation) => (evaluation.held = { known, now, commit }));
    const cases: [Spec, string][] = [
      [held(true, true), "The project has not changed since this evaluation."],
      [
        held(true, false, "0123456789abcdef"),
        "The project changed since this evaluation. Commit 0123456 holds what was read.",
      ],
      [
        held(true, false),
        "The project changed since this evaluation. No commit of this branch holds what was read.",
      ],
    ];
    for (const [spec, sentence] of cases) {
      await open("/review", spec);
      expect(text("[data-held]")).toBe(sentence);
      expect(one("[data-held]").querySelector("[data-tone]")).toBeNull();
      cleanup();
    }
    await open("/review");
    expect(document.querySelector("[data-held]")).toBeNull();
  });

  it("keeps what it says and how it was checked whole, on request", async () => {
    await open("/review?rv=EVAL-001");
    expect(ids("[data-written-part]", "data-written-part")).toEqual([
      "review-summary",
      "review-checks",
    ]);
    expect(text('[data-written-part="review-summary"] [data-written]').trim()).toBe(
      "The sweep works, and a confirmed seat can still be released.",
    );
    cleanup();
    await open("/review?rv=EVAL-002");
    expect(ids("[data-written-part]", "data-written-part")).toEqual(["review-checks"]);
    expect(text('[data-written-part="review-checks"] td')).toBe("first");
  });

  it("leads to the one before and after, and the last has no next", async () => {
    const base = at(goldens.expire, "/review");
    await open("/review?rv=EVAL-001");
    expect(one("#review-head-next").getAttribute("href")).toBe(`${base}?rv=EVAL-002`);
    cleanup();
    await open("/review?rv=EVAL-002");
    expect(one("#review-head-previous").getAttribute("href")).toBe(`${base}?rv=EVAL-001`);
    expect(document.querySelector("#review-head-next")).toBeNull();
    expect(one("[data-head-arrows] > :last-child").getAttribute("aria-disabled")).toBe("true");
    cleanup();
    const single = copy(goldens.expire);
    single.records.review.evaluations.splice(1);
    single.summary.latest = 0;
    await open("/review", single);
    expect(document.querySelector("[data-head-arrows]")).toBeNull();
    expect(one("[data-selector]").querySelectorAll("a, [aria-disabled]")).toHaveLength(0);
  });
});

describe("the criteria of an evaluation", () => {
  it("open what does not pass, and fold what does", async () => {
    await open("/review?rv=EVAL-001");
    expect(ids("[data-result]", "data-result")).toEqual(["Failed", "Passed"]);
    expect(text('[data-result="Failed"] [data-result-text] [data-written]')).toContain(
      "A confirmed reservation lost its seat",
    );
    expect(one("#review-result-75-REV-001").getAttribute("href")).toBe(
      at(goldens.expire, "/review?rv=EVAL-001&finding=REV-001"),
    );
    // Only what does not pass has a color of its own.
    expect(ids("[data-result] > div > [data-tone]", "data-tone")).toEqual(["red", "grey"]);
    const passed = one('[data-result="Passed"]');
    expect(passed.querySelector("[data-result-text]")).toBeNull();
    const toggle = one("#review-result-76-toggle");
    expect(screen.getByRole("button", { name: "Passed AC-01" })).toBe(toggle);
    fireEvent.click(toggle);
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    expect(passed.querySelector("[data-result-text]")?.textContent).toContain("TestSweepReleases");
  });

  it("lead a carried result to the evaluation that checked it", async () => {
    await open("/review?rv=EVAL-002");
    expect(ids("[data-result]", "data-result")).toEqual(["Passed", "Carried"]);
    expect(one("#review-result-100-EVAL-001").getAttribute("href")).toBe(
      at(goldens.expire, "/review?rv=EVAL-001"),
    );
  });

  it("write several in a row as one run", async () => {
    await open(
      "/review",
      changed(1, ({ results }) => {
        results[0]!.ids = ["AC-02", "AC-03", "AC-04", "AC-06"];
      }),
    );
    expect(
      [...one("#review-result-99-ids").querySelectorAll("code")].map((run) => run.textContent),
    ).toEqual(["AC-02 to AC-04", "AC-06"]);
  });

  it("open again on return from the evidence or the source they led to", async () => {
    const spec = changed(0, ({ results }) => {
      results[1]!.text +=
        " The example `[EV-003](wrong)` was corrected. [EV-003](execution.md#ev-003)";
      results[1]!.sources = ["EV-003"];
    });
    const { router: app } = await open("/review?rv=EVAL-001", spec);
    fireEvent.click(one("#review-result-76-toggle"));
    const written = '[data-result="Passed"] [data-written]';
    expect(text(`${written} code:last-of-type`)).toBe("[EV-003](wrong)");
    expect(text(written)).not.toContain("execution.md#ev-003");
    for (const [selector, view] of [
      ['a[href*="entry=EV-003"]', "/evidence"],
      ['a[href*="/read/review"]', "/read/review"],
    ]) {
      const link = one(`[data-result="Passed"] ${selector}`);
      link.focus();
      fireEvent.click(link);
      await waitFor(() => expect(app.state.location.pathname).toContain(view));
      act(() => app.history.back());
      await waitFor(() => expect(document.activeElement?.id).toBe(link.id));
      expect(one('[data-result="Passed"]').contains(document.activeElement)).toBe(true);
    }
  });
});

describe("the findings of an evaluation", () => {
  it("stand by what it did with them: raised, still open or resolved", async () => {
    await open("/review?rv=EVAL-001");
    expect(ids("[data-group]", "data-group")).toEqual(["raised"]);
    expect(rows("raised")).toEqual(["REV-001", "REV-002"]);
    expect(text("#review-raised")).toBe("New in this evaluation 2");
    cleanup();
    await open("/review?rv=EVAL-002");
    expect(ids("[data-group]", "data-group")).toEqual(["kept", "resolved"]);
    expect([rows("kept"), rows("resolved")]).toEqual([["REV-002"], ["REV-001"]]);
  });

  it("say so when there is none", async () => {
    await open(
      "/review",
      changed(1, (evaluation) => {
        evaluation.open = [];
        evaluation.decisions = [];
      }),
    );
    expect(text("[data-findings] p")).toBe("Nothing open");
    expect(document.querySelector("[data-finding-detail]")).toBeNull();
  });

  it("show one with its story, the last decision and its text as written", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[2]!.outcomes[0]!.findings = ["REV-001"];
    await open("/review?rv=EVAL-002&finding=REV-001", spec);
    expect(one('[data-group=resolved] [data-finding="REV-001"]').dataset.chosen).toBe("");
    expect(
      [...document.querySelectorAll("[data-story] > div")].map((step) =>
        [...step.children].map((part) => part.textContent),
      ),
    ).toEqual([
      ["Raised", "EVAL-001"],
      ["Repair", "EV-003"],
      ["Resolved", "EVAL-002"],
    ]);
    expect(one("#review-repair-EV-003").getAttribute("href")).toBe(
      at(spec, "/evidence?entry=EV-003"),
    );
    expect(text('[data-decision="EVAL-002"]')).toContain("The sweep locks the row");
    expect(
      one('[data-decision="EVAL-002"] [data-written] a[href*="entry=EV-003"]').textContent,
    ).toBe("EV-003");
    const [finding] = spec.records.review.findings;
    expect(document.querySelector("[data-passage]")!.innerHTML).toContain(
      parsed(finding!.text.html),
    );
    expect(text("[data-passage]")).toContain("Whereinternal/sweep/sweep.go:41");
    expect(text("[data-passage]")).toContain("FixHold the row while the sweep decides.");
  });

  it("show no field that a finding does not have, nor a decision before there is one", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations.splice(1);
    await open("/review?finding=REV-002", spec);
    expect(document.querySelectorAll("[data-passage] b")).toHaveLength(0);
    expect(document.querySelector("[data-decision]")).toBeNull();
    expect(text("[data-story]")).toBe("RaisedEVAL-001");
  });

  it("open beside an evaluation that says nothing of them", async () => {
    const spec = changed(1, (evaluation) => (evaluation.decisions = []));
    await open("/review?rv=EVAL-002&finding=REV-001", spec);
    expect(document.querySelector("[data-notice]")).toBeNull();
    expect(text("#review-evaluation")).toBe("Evaluation 2 of 2");
    expect(one('[data-finding-detail="REV-001"]')).toBeDefined();
    expect(document.querySelector("[data-place]")).toBeNull();
  });

  it("use the language of the project, and keep the word of the record at hand", async () => {
    await open("/review?rv=EVAL-001", goldens.expire, {
      "/api/project": { name: "reservas", language: "pt-BR" },
    });
    expect(text('[data-group=raised] [data-severity="major"]')).toBe("Maior");
    expect(text('[data-group=raised] [data-severity="minor"]')).toBe("Menor");
    expect(text('[data-result="Failed"] [data-tone]')).toBe("Falhou");
    expect(text("[data-evaluation] [data-verdict]")).toBe("Mudanças pedidas");
    expect(text("#review-limits")).toBe("Limites");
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
    await open(path);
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
