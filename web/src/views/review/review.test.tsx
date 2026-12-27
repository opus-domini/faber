import { act, cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import type { Evaluation, Spec } from "../../api.gen";
import { copy, goldens } from "../../testing/test-goldens";
import {
  asking,
  at,
  before,
  drawn,
  ids,
  one,
  openSpec,
  parsed,
  text,
} from "../../testing/test-view";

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

const href = (selector: string) => one(selector).getAttribute("href");
const review = (search = "") => at(goldens.expire, `/review${search}`);

// texts gives the texts of the children of each element.
const texts = (selector: string) =>
  [...document.querySelectorAll(selector)].map((each) =>
    [...each.children].map((part) => part.textContent),
  );

const step = (name: string) => `[data-step="${name}"]`;
const rows = (name: string) => ids(`${step(name)} [data-finding]`, "data-finding");

// many is the fixture with as many findings of the first evaluation as asked,
// all resolved in the second.
function many(n: number): Spec {
  const spec = copy(goldens.expire);
  const { review } = spec.records;
  const [finding] = review.findings;
  review.findings = Array.from({ length: n }, (_, i) => ({
    ...finding!,
    id: `REV-${String(i + 1).padStart(3, "0")}`,
  }));
  const all = review.findings.map(({ id }) => id);
  review.evaluations[0]!.raised = all;
  review.evaluations[0]!.open = all;
  review.evaluations[1]!.open = [];
  const [decision] = review.evaluations[1]!.decisions;
  review.evaluations[1]!.decisions = n > 0 ? [{ ...decision!, ids: all }] : [];
  return spec;
}

describe("the list of the evaluations", () => {
  it("has the newest first, by day, with its verdict and what it leaves today", async () => {
    await open("/review");
    expect(ids("[data-evaluation-row]", "data-evaluation-row")).toEqual(["EVAL-002", "EVAL-001"]);
    expect(texts("[data-evaluations] h4").length).toBe(2);
    expect([...document.querySelectorAll("[data-day]")].map((day) => day.textContent)).toEqual([
      "2026-12-16",
      "Date not recorded",
    ]);
    expect(texts("[data-evaluation-row]")).toEqual([
      ["EVAL-002", "The sweep keeps a seat that a guest confirms", "Approved1 open"],
      ["EVAL-001", "A confirmed seat can still be released", "Changes requested2 findings, 1 open"],
    ]);
    expect(one('[data-evaluation-row="EVAL-002"]').dataset.chosen).toBe("first");
    // Every verdict has the color of its icon, and only the latest of its word too.
    const verdicts = ["EVAL-002", "EVAL-001"].map((id) =>
      one(`[data-evaluation-row="${id}"] [data-verdict]`),
    );
    expect(verdicts.map((verdict) => /text-(success|warning)/.test(verdict.className))).toEqual([
      true,
      false,
    ]);
    expect(
      verdicts.map((verdict) => verdict.querySelector("svg")!.parentElement!.className),
    ).toEqual([expect.stringContaining("text-success"), expect.stringContaining("text-warning")]);
  });

  it("says where what an earlier one found was resolved, and steps back when all of it was", async () => {
    await open("/review", many(2));
    expect(text('[data-evaluation-row="EVAL-001"] [data-left]')).toBe("2 resolved in EVAL-002");
    expect(one('[data-evaluation-row="EVAL-001"]').dataset.past).toBe("");
    expect(text('[data-evaluation-row="EVAL-002"] [data-left]')).toBe("Nothing open");
    cleanup();
    // Two evaluations resolved them, and the last one is named as the last.
    const spec = many(2);
    const { evaluations, findings } = spec.records.review;
    evaluations.push({ ...evaluations[1]!, id: "EVAL-003" });
    findings[1]!.evaluation = "EVAL-003";
    await open("/review", spec);
    expect(text('[data-evaluation-row="EVAL-001"] [data-left]')).toBe(
      "2 resolved, last in EVAL-003",
    );
    expect(text('[data-evaluation-row="EVAL-002"] [data-left]')).toBe("No new finding");
  });

  it("gives its place to the only evaluation, beside what that one judged", async () => {
    await open("/review", asking());
    expect(document.querySelector("[data-evaluation-row]")).toBeNull();
    const account = one('[data-panel="review-list"] [data-evaluation="EVAL-001"]');
    expect(account.querySelector("a[id$=-next], [aria-disabled]")).toBeNull();
    expect(one('[data-panel="review-judged"] [data-judged="EVAL-001"]')).toBeDefined();
    expect(ids("[data-segments=review] a", "id")).toEqual([
      "review-show-evaluations",
      "review-show-findings",
    ]);
  });

  it("keeps the focus on the choice of a list, with one evaluation too", async () => {
    // The tests lay nothing out, and only what is drawn keeps the focus. The way
    // back is not, as on a desk.
    vi.spyOn(Element.prototype, "getClientRects").mockImplementation(function (this: Element) {
      const rects = this.id.startsWith("review-show-") ? [new DOMRect(0, 0, 100, 40)] : [];
      return rects as unknown as DOMRectList;
    });
    for (const spec of [goldens.expire, asking()]) {
      const app = await open("/review", spec);
      for (const [list, search] of [
        ["findings", { group: "findings" }],
        ["evaluations", {}],
      ] as const) {
        const choice = one(`#review-show-${list}`);
        choice.focus();
        fireEvent.click(choice);
        await waitFor(() => expect(app.router.state.location.search).toEqual(search));
        await waitFor(() => expect(one(`#review-show-${list}`).ariaCurrent).not.toBeNull());
        expect(document.activeElement?.id).toBe(`review-show-${list}`);
      }
      cleanup();
    }
    vi.restoreAllMocks();
  });

  it("offers no other list when nothing was found", async () => {
    await open("/review", many(0));
    expect(document.querySelector("#review-show-findings")).toBeNull();
    expect(ids("[data-evaluation-row]", "data-evaluation-row")).toHaveLength(2);
    expect(text(step("findings"))).toContain("no finding");
  });
});

describe("the account of an evaluation", () => {
  it("opens the latest: its verdict, its title and what it does not cover", async () => {
    await open("/review");
    expect(text("#review-evaluation")).toBe("The sweep keeps a seat that a guest confirms");
    expect(text("[data-standing]")).toBe("Approved");
    expect(text("[data-evaluation]")).toContain("2026-12-16 · d4e5f6a");
    expect(
      [...document.querySelectorAll("[data-limits] li")].map((row) => row.textContent.trim()),
    ).toEqual(["One region, with now fixed.", "The mobile client was read and not run. EVAL-001"]);
    // It says nothing in short, so nothing stands for it.
    expect(ids("[data-account]", "data-account")).toEqual(["limits"]);
  });

  it("names the latest one beside the verdict of an earlier one", async () => {
    await open("/review?rv=EVAL-001");
    expect(text("[data-standing]")).toBe("Changes requestedThe latest is EVAL-002");
    expect(href("#review-latest")).toBe(review("?rv=EVAL-002"));
    expect(text('[data-account="summary"]')).toContain(
      "The sweep works, and a confirmed seat can still be released.",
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

  it("gives the first passages of a long text, and the others on request", async () => {
    const passage = (n: number) => `<p>Passage ${n}. ${"It goes on. ".repeat(12)}</p>`;
    await open(
      "/review?rv=EVAL-001",
      changed(0, (evaluation) => {
        evaluation.text.html = [1, 2, 3].map(passage).join("\n");
      }),
    );
    const summary = '[data-account="summary"]';
    expect(text(summary)).toContain("Passage 1.");
    expect(text(summary)).not.toContain("Passage 2.");
    const toggle = one("#review-summary");
    expect([toggle.textContent, toggle.getAttribute("aria-expanded")]).toEqual([
      "Read it all",
      "false",
    ]);
    fireEvent.click(toggle);
    expect(text(summary)).toContain("Passage 3.");
    expect(toggle.textContent).toBe("Show less");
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

  it("leads to the ones beside it, in the order of the list", async () => {
    await open("/review?rv=EVAL-001");
    expect(href("#review-previous")).toBe(review("?rv=EVAL-002"));
    expect(href("#review-next")).toBeNull();
    cleanup();
    await open("/review?rv=EVAL-002");
    expect(href("#review-next")).toBe(review("?rv=EVAL-001"));
    expect(href("#review-previous")).toBeNull();
  });
});

describe("the findings of an evaluation", () => {
  it("are the new ones apart from the earlier ones, by where each stands now", async () => {
    await open("/review?rv=EVAL-001");
    expect(ids("[data-judged] [data-step]", "data-step")).toEqual(["raised", "criteria", "checks"]);
    expect(ids(`${step("raised")} [data-group]`, "data-group")).toEqual(["open", "EVAL-002"]);
    expect(rows("raised")).toEqual(["REV-002", "REV-001"]);
    expect(
      [...document.querySelectorAll(`${step("raised")} h5`)].map((label) => label.textContent),
    ).toEqual(["1 open", "1 resolved in EVAL-002"]);
    expect(href("#review-to-REV-001")).toBe(review("?finding=REV-001"));
    cleanup();
    await open("/review?rv=EVAL-002");
    expect(ids("[data-judged] [data-step]", "data-step")).toEqual([
      "decided",
      "criteria",
      "checks",
    ]);
    expect(
      [...document.querySelectorAll(`${step("decided")} h5`)].map((label) => label.textContent),
    ).toEqual(["1 open", "1 resolved here"]);
    expect(rows("decided")).toEqual(["REV-002", "REV-001"]);
  });

  it("say what they share beside the title, once, and fold a long list", async () => {
    await open("/review?rv=EVAL-001", many(12));
    expect(text("#part-raised")).toBe("New findings");
    expect(text(step("raised"))).toContain("12 resolved in EVAL-002");
    expect(document.querySelector(`${step("raised")} h5`)).toBeNull();
    expect(rows("raised")).toHaveLength(8);
    fireEvent.click(one("#review-EVAL-001-EVAL-002-toggle"));
    expect(rows("raised")).toHaveLength(12);
    expect(document.activeElement?.id).toBe("review-to-REV-009");
  });

  it("name the evaluation that resolved one left open", async () => {
    const spec = copy(goldens.expire);
    const { evaluations, findings } = spec.records.review;
    evaluations.push({ ...evaluations[1]!, id: "EVAL-003", open: [], decisions: [] });
    Object.assign(findings[1]!, { word: "Resolved", evaluation: "EVAL-003" });
    await open("/review?rv=EVAL-002", spec);
    expect(text(`${step("decided")} h5`)).toBe("1 left open here, resolved in EVAL-003");
  });

  it("have one that stays open without a word about it", async () => {
    await open(
      "/review",
      changed(1, (evaluation) => {
        evaluation.decisions = [];
      }),
    );
    expect(text('[data-evaluation-row="EVAL-002"] [data-left]')).toBe("1 open");
    expect(rows("decided")).toEqual(["REV-002"]);
    expect(document.querySelector(step("findings"))).toBeNull();
  });
});

describe("the criteria of an evaluation", () => {
  it("have the ones that did not pass first, with what became of them", async () => {
    await open("/review?rv=EVAL-001");
    expect(ids("[data-results]", "data-results")).toEqual(["Failed", "Passed"]);
    expect(text("[data-results=Failed] h5")).toBe("1 failedpassed in EVAL-002");
    expect(text('[data-criterion="AC-02"] [data-result-text]')).toContain(
      "A confirmed reservation lost its seat",
    );
    expect(href("#review-result-AC-02-REV-001")).toBe(review("?finding=REV-001"));
    expect(href("#review-result-AC-02-trace")).toBe(at(goldens.expire, "/trace?ac=AC-02"));
    cleanup();
    // Nothing passed it since, so the color of the result stays.
    await open("/review", asking());
    expect(text("[data-results=Failed] h5")).toBe("1 failed");
    expect(one("[data-results=Failed] [data-tone]").className).toContain("text-danger");
  });

  it("lead a carried result to the evaluation that checked it", async () => {
    await open("/review?rv=EVAL-002");
    expect(ids("[data-result]", "data-result")).toEqual(["Passed", "Carried"]);
    expect(text("#part-criteria")).toBe("Criteria");
    expect(text(step("criteria"))).toContain("2 passed, 1 carried");
    expect([...document.querySelectorAll("[data-from] h6")].map((of) => of.textContent)).toEqual([
      "1 checked here",
      "1 carried from EVAL-001",
    ]);
    expect(ids('[data-from="EVAL-001"] [data-criterion]', "data-criterion")).toEqual(["AC-01"]);
    expect(href("#review-carried-EVAL-001")).toBe(review("?rv=EVAL-001"));
  });

  it("have a row each when one result covers several", async () => {
    await open(
      "/review",
      changed(1, ({ results }) => {
        results.splice(0, 2, { ...results[0]!, word: "Deferred", ids: ["AC-01", "AC-02"] });
      }),
    );
    expect(text("[data-results=Deferred] h5")).toBe("2 deferred");
    expect(ids("[data-criterion]", "data-criterion")).toEqual(["AC-01", "AC-02"]);
    expect(text("[data-limits]")).not.toContain("TestSweepKeepsConfirmed");
  });

  it("fold a long list of passed ones to its count", async () => {
    const spec = changed(1, ({ results }) => {
      results[0]!.ids = Array.from({ length: 9 }, (_, i) => `AC-0${i + 1}`);
      results.splice(1);
    });
    await open("/review", spec);
    expect(document.querySelector("[data-criterion]")).toBeNull();
    const toggle = screen.getByRole("button", { name: "All 9 passed" });
    expect(toggle.closest("h5")).not.toBeNull();
    fireEvent.click(toggle);
    expect(ids("[data-criterion]", "data-criterion")).toHaveLength(9);
    expect(text('[data-criterion="AC-09"]')).toContain("The requirements do not declare");
    expect(document.querySelector("[data-result-text]")).toBeNull();
    fireEvent.click(one("#review-result-AC-01"));
    expect(text('[data-criterion="AC-01"] [data-result-text]')).toContain("TestSweepKeeps");
  });

  it("open again on return from the evidence or the source they led to", async () => {
    const spec = changed(0, ({ results }) => {
      results[1]!.ids = Array.from({ length: 9 }, (_, i) => `AC-0${i + 1}`);
      results[1]!.text += " It was corrected in [EV-003](execution.md#ev-003).";
      results[1]!.sources = ["EV-003"];
    });
    const { router: app } = await open("/review?rv=EVAL-001", spec);
    fireEvent.click(one("#review-passed-toggle"));
    fireEvent.click(one("[data-results=Passed] #review-result-AC-01"));
    const passed = '[data-results=Passed] [data-criterion="AC-01"]';
    expect(text(passed)).not.toContain("execution.md#ev-003");
    for (const [selector, view] of [
      ['a[href*="entry=EV-003"]', "/evidence"],
      ['a[href*="/read/review"]', "/read/review"],
    ]) {
      const link = one(`${passed} ${selector}`);
      link.focus();
      fireEvent.click(link);
      await waitFor(() => expect(app.state.location.pathname).toContain(view));
      act(() => app.history.back());
      await waitFor(() => expect(document.activeElement?.id).toBe(link.id));
      expect(one(passed).contains(document.activeElement)).toBe(true);
    }
  });

  it("show how all of it was checked, up to a table", async () => {
    await open("/review");
    expect(text(step("checks"))).toContain("I ran the sweep twice.");
    expect(document.querySelector(`${step("checks")} table`)).not.toBeNull();
    cleanup();
    const spec = changed(1, ({ checks }) => {
      checks.html = checks.html.replace("first", `first ${"and again ".repeat(20)}`);
    });
    await open("/review", spec);
    expect(document.querySelector(`${step("checks")} table`)).toBeNull();
    const more = one("#review-checks");
    fireEvent.click(more);
    const table = one(`${step("checks")} table`);
    // The focus goes to the start of the rest, which stands before the button.
    expect(document.activeElement?.contains(table)).toBe(true);
    const scroll = vi.spyOn(Element.prototype, "scrollIntoView");
    fireEvent.click(more);
    expect(document.querySelector(`${step("checks")} table`)).toBeNull();
    expect(scroll.mock.contexts).toEqual([more]);
    scroll.mockRestore();
  });

  it("find on return the text that the reader opened", async () => {
    const spec = changed(1, ({ checks }) => {
      checks.html = checks.html.replace("first", `first ${"and again ".repeat(20)}`);
    });
    const { router: app } = await open("/review?rv=EVAL-002", spec);
    fireEvent.click(one("#review-checks"));
    fireEvent.click(one("#review-to-REV-001"));
    await waitFor(() => expect(app.state.location.search).toEqual({ finding: "REV-001" }));
    act(() => app.history.back());
    await waitFor(() => expect(one("#review-checks").ariaExpanded).toBe("true"));
    act(() => app.history.forward());
    await waitFor(() => expect(app.state.location.search).toEqual({ finding: "REV-001" }));
    // The same evaluation opened anew starts from its beginning.
    fireEvent.click(one("#review-decided-EVAL-002"));
    await waitFor(() => expect(one("#review-checks").ariaExpanded).toBe("false"));
  });
});

describe("a finding in the Review", () => {
  it("stands among all of them, by where each stands now", async () => {
    await open("/review?group=findings");
    expect(ids("[data-fate]", "data-fate")).toEqual(["open", "EVAL-002"]);
    expect(
      [...document.querySelectorAll("[data-findings] h4")].map((label) => label.textContent),
    ).toEqual(["1 open", "1 resolved in EVAL-002"]);
    expect(ids("[data-findings] [data-finding]", "data-finding")).toEqual(["REV-002", "REV-001"]);
    expect(one('[data-findings] [data-finding="REV-002"]').dataset.chosen).toBe("first");
    expect(one('[data-finding-detail="REV-002"]')).toBeDefined();
    expect(ids("[data-segments=review] [aria-current]", "id")).toEqual(["review-show-findings"]);
  });

  it("tells its path in a line, and then what was found and decided, in order", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[2]!.outcomes[0]!.findings = ["REV-001"];
    await open("/review?finding=REV-001", spec);
    expect(
      [...document.querySelectorAll("[data-story] > li")].map((each) => each.textContent),
    ).toEqual(["RaisedEVAL-001", "RepairEV-003", "ResolvedEVAL-002"]);
    expect(ids("[data-finding-detail] [data-step]", "data-step")).toEqual([
      "found",
      "repair-EV-003",
      "decision-94",
    ]);
    expect(href("#review-repair-EV-003")).toBe(at(spec, "/evidence?entry=EV-003"));
    expect(text('[data-decision="EVAL-002"]')).toContain("The sweep locks the row");
    expect(one('[data-decision="EVAL-002"] a[href*="entry=EV-003"]').textContent).toBe("EV-003");
    const [finding] = spec.records.review.findings;
    expect(one("[data-passage]").innerHTML).toContain(parsed(finding!.text.html));
    expect(texts("[data-field]")).toEqual([
      ["Where", "internal/sweep/sweep.go:41"],
      ["Fix", "Hold the row while the sweep decides."],
    ]);
    const [where, fix] = document.querySelectorAll("[data-field]");
    const written = one("[data-passage] ul");
    expect([before(where!, written), before(written, fix!)]).toEqual([true, true]);
  });

  it("ends its path with its word when nobody decided about it", async () => {
    await open("/review?finding=REV-002", asking());
    expect(
      [...document.querySelectorAll("[data-story] > li")].map((each) => each.textContent),
    ).toEqual(["RaisedEVAL-001", "Open"]);
    expect(document.querySelector("[data-field], [data-decision]")).toBeNull();
  });

  it("puts together the evaluations that repeat a decision word for word", async () => {
    const spec = copy(goldens.expire);
    const { evaluations } = spec.records.review;
    const [, second] = evaluations;
    const decided = (id: string, word: string, line: number, said: string) => ({
      ...second!,
      id,
      decisions: [{ word, ids: ["REV-002"], text: said, line, sources: [] }],
    });
    evaluations.splice(
      1,
      1,
      decided("EVAL-002", "Open", 95, "It stands."),
      decided("EVAL-003", "Open", 120, "It stands."),
      decided("EVAL-004", "Open", 140, "Nobody renamed it."),
      decided("EVAL-005", "Resolved", 160, "Renamed."),
    );
    await open("/review?finding=REV-002", spec);
    expect(ids("[data-decision]", "data-decision")).toEqual([
      "EVAL-002 EVAL-003",
      "EVAL-004",
      "EVAL-005",
    ]);
    expect(
      [...document.querySelectorAll("[data-story] > li")].map((each) => each.textContent),
    ).toEqual(["RaisedEVAL-001", "OpenEVAL-002 to EVAL-004", "ResolvedEVAL-005"]);
  });

  it("stands between the list of all of them and the one of the evaluations", async () => {
    await open("/review?finding=REV-001");
    expect(document.querySelector("[data-notice]")).toBeNull();
    expect(ids("[data-segments=review] [aria-current]", "id")).toEqual(["review-show-findings"]);
    expect(href("#review-show-evaluations")).toBe(review());
    expect(href("#review-previous")).toBe(review("?finding=REV-002"));
    expect(one("#review-raised-EVAL-001").ariaCurrent).toBeNull();
    expect(href("#review-next")).toBeNull();
  });

  it("uses the language of the project, and keeps the word of the record at hand", async () => {
    const project = { "/api/project": { name: "reservas", language: "pt-BR" } };
    await open("/review?rv=EVAL-001", goldens.expire, project);
    expect(text(`${step("raised")} [data-severity=major]`)).toBe("Maior");
    expect(text("[data-results=Failed] h5")).toBe("1 falhoupassou na EVAL-002");
    expect(text("[data-standing] [data-verdict]")).toBe("Mudanças pedidas");
    cleanup();
    await open("/review?finding=REV-002", goldens.expire, project);
    expect(text("[data-story] > li:last-child")).toBe("ParcialEVAL-002");
  });
});

describe("the place of a row in the Review", () => {
  // The rows of the list stand under the window; the detail stands on it.
  const revealed = async (path: string) => {
    vi.spyOn(Element.prototype, "getBoundingClientRect").mockImplementation(function (
      this: Element,
    ) {
      return new DOMRect(0, /^review-(finding|rv)-/.test(this.id) ? 4000 : 10, 100, 40);
    });
    const scroll = vi.spyOn(Element.prototype, "scrollIntoView");
    await open(path);
    await act(() => new Promise((done) => requestAnimationFrame(done)));
    return scroll.mock.contexts.map((element) => (element as Element).id);
  };

  afterEach(() => vi.restoreAllMocks());

  it("comes into sight when the address chooses it", async () => {
    expect(await revealed("/review?finding=REV-001")).toEqual(["review-finding-REV-001"]);
    cleanup();
    vi.restoreAllMocks();
    expect(await revealed("/review?rv=EVAL-001")).toEqual(["review-rv-EVAL-001"]);
  });

  it("stays where it is when the view chooses by itself", async () => {
    expect(await revealed("/review?group=findings")).toEqual([]);
    expect(one("[data-chosen=first]")).toBeDefined();
    cleanup();
    vi.restoreAllMocks();
    expect(await revealed("/review")).toEqual([]);
  });
});
