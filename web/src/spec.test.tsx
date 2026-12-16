import { createMemoryHistory } from "@tanstack/react-router";
import { act, cleanup, fireEvent, render, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import type { Spec } from "./api.gen";
import { Interface, createApp } from "./app/interface";
import { copy, goldens } from "./testing/test-goldens";
import { down, failing, serve } from "./testing/test-serve";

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
      "2 milestones · 6 items · 5 evidence entries",
    );
    expect(text('[data-overview-record="review"] [data-counted]')).toBe(
      "3 evaluations · 2 findings",
    );
    expect(
      [...document.querySelectorAll('[data-panel="overview-evidence"] [data-entry]')].map((e) =>
        e.getAttribute("data-entry"),
      ),
    ).toEqual(["51", "50", "48", "46"]);
    expect(text('[data-entry="51"] [data-no-action]')).toBe("No action");
    expect(text("#overview-all-entries")).toBe("All 5 entries");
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

  it("keep the notice of an address that names no view when the Overview is locked", async () => {
    const { app } = open(at(goldens.legacy, "/nowhere"), goldens.legacy);
    await drawn();
    expect(app.router.state.location.pathname).toBe(at(goldens.legacy, "/read/requirements"));
    expect(text('[data-notice="missing"]')).toBe(
      `No view at ${at(goldens.legacy, "/nowhere")} in this spec.`,
    );
    expect(document.querySelector('[data-notice="locks"]')).not.toBeNull();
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
    // A line past the end chooses no block and no section: the notice alone
    // speaks of it.
    expect(
      document.querySelectorAll("[data-rendered-of] [data-chosen], [data-outline] [data-chosen]"),
    ).toHaveLength(0);
  });
});

describe("Read, at a line and in a mode", () => {
  it("marks the row of a table at its line, never one of its cells", async () => {
    open(at(goldens.expire, "/read/requirements?line=14"), goldens.expire);
    await drawn();
    const chosen = [...document.querySelectorAll("[data-rendered-of] [data-chosen]")];
    expect(chosen.map((e) => [e.tagName, e.getAttribute("data-line")])).toEqual([["TR", "14"]]);
    expect(chosen[0]?.textContent?.trim().split(/\s+/).join(" ")).toBe("fifteen minutes released");
  });

  it("marks the mode it shows, and that one alone", async () => {
    const chosen = () =>
      ["#read-rendered", "#read-source"].filter((id) => one(id).hasAttribute("data-chosen"));
    open(at(goldens.expire, "/read/plan?line=27"), goldens.expire);
    await drawn();
    expect(chosen()).toEqual(["#read-rendered"]);
    fireEvent.click(one("#read-source"));
    await waitFor(() => expect(chosen()).toEqual(["#read-source"]));
    expect(one("#read-rendered").getAttribute("aria-current")).toBeNull();
    expect(one("#read-source").getAttribute("aria-current")).toBe("page");
  });

  describe("a switch with no line chosen", () => {
    // The page scrolled down, the head of the record stuck under the tabs with
    // its bottom at 100 px, and the blocks of the rendered record laid out as
    // each case gives them, by their index in it.
    async function switched(scrolled: number, boxes: (i: number) => [number, number]) {
      Object.defineProperty(window, "scrollY", { configurable: true, value: scrolled });
      open(at(goldens.expire, "/read/plan"), goldens.expire);
      await drawn();
      one("[data-record-head]").getBoundingClientRect = () => new DOMRect(0, 56, 800, 44);
      const blocks = [
        ...document.querySelectorAll<HTMLElement>(
          "[data-rendered-of] [data-line]:not(thead, tbody, th, td)",
        ),
      ];
      blocks.forEach((block, i) => {
        const [top, bottom] = boxes(i);
        block.getBoundingClientRect = () => new DOMRect(0, top, 600, bottom - top);
      });
      const revealed = vi.spyOn(Element.prototype, "scrollIntoView");
      fireEvent.click(one("#read-source"));
      await waitFor(() => expect(one("#read-source").hasAttribute("data-chosen")).toBe(true));
      return { blocks, revealed };
    }

    afterEach(() => {
      Object.defineProperty(window, "scrollY", { configurable: true, value: 0 });
      vi.restoreAllMocks();
    });

    it("opens the source at the line of the innermost block across the head, and chooses none", async () => {
      // The first three blocks lie above the head, the fourth crosses it and
      // the fifth, inside the fourth, crosses it too; the rest lie under it.
      const above: [number, number] = [-60, -20];
      const { blocks, revealed } = await switched(400, (i) =>
        i < 3 ? above : i === 3 ? [80, 160] : i === 4 ? [90, 120] : [140 + 30 * i, 168 + 30 * i],
      );
      const line = blocks[4]!.dataset.line;
      await waitFor(() => expect(revealed).toHaveBeenCalled());
      const at = revealed.mock.contexts.at(-1) as HTMLElement;
      expect(at.closest("[data-source-of]")).not.toBeNull();
      expect(at.dataset.line).toBe(line);
      expect(document.querySelector("[data-source-of] [data-chosen]")).toBeNull();
      expect(revealed).toHaveBeenLastCalledWith({ block: "start" });
    });

    it("opens the source at the first block under the head when none crosses it", async () => {
      // The first two blocks end above the bottom of the head; the third starts under it.
      const { blocks, revealed } = await switched(400, (i) =>
        i < 2 ? [0, 90] : [44 + 30 * i, 70 + 30 * i],
      );
      await waitFor(() => expect(revealed).toHaveBeenCalled());
      expect((revealed.mock.contexts.at(-1) as HTMLElement).dataset.line).toBe(
        blocks[2]!.dataset.line,
      );
    });

    it("leaves the next record alone when Source is opened in another tab", async () => {
      Object.defineProperty(window, "scrollY", { configurable: true, value: 300 });
      open(at(goldens.expire, "/read/plan"), goldens.expire);
      await drawn();
      one("[data-rendered-of] [data-line]").getBoundingClientRect = () =>
        new DOMRect(0, 50, 800, 100);
      const revealed = vi.spyOn(Element.prototype, "scrollIntoView");
      const source = one("#read-source");
      source.addEventListener("click", (event) => event.preventDefault(), { once: true });
      fireEvent.click(source, { ctrlKey: true });
      fireEvent.click(one("#read-record-requirements"));
      await waitFor(() => expect(one("[data-body]").dataset.body).toBe("requirements"));
      await act(() => new Promise((resolve) => requestAnimationFrame(resolve)));
      expect(revealed).not.toHaveBeenCalled();
    });

    it("opens the source at its top when the page is at its top", async () => {
      const { revealed } = await switched(0, (i) => [30 * i, 30 * i + 28]);
      await act(() => new Promise((resolve) => requestAnimationFrame(resolve)));
      expect(revealed).not.toHaveBeenCalled();
      expect(document.querySelector("[data-source-of] [data-chosen]")).toBeNull();
    });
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

describe("the Plan", () => {
  it("splits the checklist by kind with their counts, and the filter says how many each choice holds", async () => {
    open(at(goldens.expire, "/plan?m=M02"), goldens.expire);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-group]")].map(
        (g) =>
          `${g.getAttribute("data-group")} ${g.querySelector("[data-group-count]")?.textContent}`,
      ),
    ).toEqual(["TASK 1 of 1", "VAL 0 of 1", "CLOSE 0 of 1"]);
    expect(
      [...document.querySelectorAll("[data-filter]")].map(
        (f) =>
          `${f.getAttribute("data-filter")} ${f.querySelector("[data-filter-count]")?.textContent}`,
      ),
    ).toEqual(["all 3", "open 2", "reopened 0"]);
    expect(one('[data-plan-item="M02.CLOSE01"] [data-state]').dataset.state).toBe("waiting");
    expect(one('[data-plan-item="M02.VAL01"] [data-state]').dataset.state).toBe("open");
    expect(text("[data-plan-milestone=M01]")).toContain("reopened once");
  });

  it("keeps the open items with their counts, and says when a filter leaves none", async () => {
    open(at(goldens.expire, "/plan?m=M02&filter=open"), goldens.expire);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-plan-item]")].map((r) =>
        r.getAttribute("data-plan-item"),
      ),
    ).toEqual(["M02.VAL01", "M02.CLOSE01"]);
    expect(
      [...document.querySelectorAll("[data-group]")].map((g) => g.getAttribute("data-group")),
    ).toEqual(["VAL", "CLOSE"]);
    // Under a filter a group says how many rows it shows apart from how many are marked.
    expect([...document.querySelectorAll("[data-group-count]")].map((c) => c.textContent)).toEqual([
      "1 shown · 0 of 1 marked",
      "1 shown · 0 of 1 marked",
    ]);
    expect(one("[data-filter=open]").hasAttribute("data-chosen")).toBe(true);
    cleanup();
    open(at(goldens.expire, "/plan?m=M02&filter=reopened"), goldens.expire);
    await drawn();
    expect(text("[data-none]")).toBe("No item of this milestone was reopened.");
  });

  it("shows an item with its mark, its criterion with the latest result and its revision, and its entries in record order", async () => {
    open(at(goldens.expire, "/plan?item=M01.VAL01"), goldens.expire);
    await drawn();
    expect(one("[data-item-state]").dataset.itemState).toBe("marked");
    expect(text("#plan-detail")).toBe("M01.VAL01 · Validation of M01");
    const proves = one('[data-proves="AC-01"]');
    expect(proves.querySelector("[data-result]")?.getAttribute("data-result")).toBe("PASS");
    expect(proves.textContent).toContain("at d4e5f6a");
    expect(proves.querySelector("#plan-trace-AC-01")?.getAttribute("href")).toBe(
      `${at(goldens.expire, "/trace")}?ac=AC-01`,
    );
    expect(
      [...document.querySelectorAll("[data-item-entry]")].map((e) =>
        e.getAttribute("data-item-entry"),
      ),
    ).toEqual(["44", "46", "48"]);
    const reopening = one('[data-item-entry="46"] [data-entry-text]');
    expect(reopening.className).not.toContain("line-clamp");
    expect(reopening.textContent).toBe(
      goldens.expire.records.plan.events.find((e) => e.line === 46)!.text,
    );
  });

  it("offers the whole of an entry only when its three lines do not hold it, and never clamps a reopening", async () => {
    // jsdom draws nothing: the text of every entry here needs more than the
    // three lines it is given.
    const height = vi.spyOn(Element.prototype, "scrollHeight", "get").mockReturnValue(120);
    open(at(goldens.expire, "/plan?item=M01.VAL01"), goldens.expire);
    await drawn();
    const completed = one('[data-item-entry="44"]');
    const toggle = completed.querySelector("button")!;
    expect(completed.querySelector("[data-entry-text]")!.className).toContain("line-clamp-3");
    expect(toggle.textContent).toBe("Show the whole entry");
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(toggle);
    expect(completed.querySelector("[data-entry-text]")!.className).not.toContain("line-clamp");
    expect(toggle.textContent).toBe("Show less");
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    expect(one('[data-item-entry="46"]').querySelector("button")).toBeNull();
    height.mockRestore();
    cleanup();
    open(at(goldens.expire, "/plan?item=M01.VAL01"), goldens.expire);
    await drawn();
    expect(one('[data-item-entry="44"]').querySelector("button")).toBeNull();
  });

  it("says when an item declares no criterion and no entry names it", async () => {
    open(at(goldens.expire, "/plan?item=M02.CLOSE01"), goldens.expire);
    await drawn();
    expect(one("[data-item-state]").dataset.itemState).toBe("waiting");
    expect(text("[data-no-criterion]")).toBe("This item declares no criterion.");
    expect(text("[data-no-entry]")).toBe("No evidence entry names this item.");
  });

  it("draws the code spans of an item as code and the rest as text", async () => {
    const spec = copy(goldens.expire);
    spec.records.plan.items[0] = {
      ...spec.records.plan.items[0]!,
      text: "Run `make ci-fast` <b>now</b>.",
    };
    open(at(spec, "/plan?item=M01.TASK01"), spec);
    await drawn();
    const shown = one("[data-detail] p[data-written]");
    expect([...shown.querySelectorAll("code")].map((c) => c.textContent)).toEqual(["make ci-fast"]);
    expect(shown.textContent).toBe("Run make ci-fast <b>now</b>.");
    expect(shown.querySelector("b")).toBeNull();
  });

  it("moves to the item before and after in place of the current one, so Back leads to the list", async () => {
    const { app } = open(at(goldens.expire, "/plan?m=M01"), goldens.expire);
    await drawn();
    const row = one('[id="plan-item-M01.TASK01"]');
    row.focus();
    fireEvent.click(row);
    await waitFor(() =>
      expect(app.router.state.location.search).toEqual({ m: "M01", item: "M01.TASK01" }),
    );
    expect(text("[data-place]")).toBe("Item 1 of 3");
    fireEvent.click(one("#plan-next"));
    await waitFor(() =>
      expect(app.router.state.location.search).toEqual({ m: "M01", item: "M01.VAL01" }),
    );
    expect(text("[data-place]")).toBe("Item 2 of 3");
    fireEvent.click(one("#plan-previous"));
    await waitFor(() =>
      expect(app.router.state.location.search).toEqual({ m: "M01", item: "M01.TASK01" }),
    );
    fireEvent.click(one("#plan-back"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ m: "M01" }));
    expect(document.querySelector("#plan-previous")).toBeNull();
  });
});

// parsed is markup as the page holds it once drawn, which writes some
// characters another way than the server sent them.
function parsed(html: string): string {
  const holder = document.createElement("div");
  holder.innerHTML = html;
  return holder.innerHTML;
}

const ids = (selector: string, attribute: string) =>
  [...document.querySelectorAll(selector)].map((e) => e.getAttribute(attribute));

describe("a view whose address chooses no row", () => {
  const first = () => [...document.querySelectorAll('[data-chosen="first"]')].map((row) => row.id);

  it("opens the first open item of the milestone in the Plan, and leaves the address as it is", async () => {
    const { app } = open(at(goldens.expire, "/plan?m=M02"), goldens.expire);
    await drawn();
    expect(first()).toEqual(["plan-item-M02.VAL01"]);
    expect(text("[data-detail-column] #plan-detail-read")).toBe("plan.md L34");
    expect(app.router.state.location.search).toEqual({ m: "M02" });
    cleanup();
    open(at(goldens.expire, "/plan?m=M01"), goldens.expire);
    await drawn();
    // Every item of M01 is marked, so the first item opens.
    expect(first()).toEqual(["plan-item-M01.TASK01"]);
  });

  it("opens the first criterion that does not pass in the Trace, else the first", async () => {
    const earlier = copy(goldens.expire);
    earlier.summary.latest = 0;
    open(at(earlier, "/trace"), earlier);
    await drawn();
    expect(first()).toEqual(["trace-ac-AC-02"]);
    cleanup();
    open(at(goldens.expire, "/trace"), goldens.expire);
    await drawn();
    expect(first()).toEqual(["trace-ac-AC-01"]);
    expect(document.querySelector("[data-detail-column] [data-steps]")).not.toBeNull();
  });

  it("opens the latest entry the filters keep in the Evidence", async () => {
    open(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    expect(first()).toEqual(["evidence-entry-51"]);
    cleanup();
    open(at(goldens.expire, "/evidence?phase=local"), goldens.expire);
    await drawn();
    expect(first()).toEqual(["evidence-entry-50"]);
    expect(text("[data-detail-column] [data-entry-whole]")).toBe("Confirmed reservations skipped");
  });

  it("marks a row the reader chose as a choice of the reader's", async () => {
    open(at(goldens.expire, "/plan?m=M02&item=M02.TASK01"), goldens.expire);
    await drawn();
    expect(first()).toEqual([]);
    expect(one("#plan-item-M02\\.TASK01").getAttribute("data-chosen")).toBe("");
  });
});

describe("the lists under an item of the plan", () => {
  // nesting gives the plan lists under two items, as a record that writes
  // them would: three under M02.VAL01, one holding a list of its own, and two
  // under the first final check.
  function nesting(): Spec {
    const spec = copy(goldens.expire);
    const plan = spec.records.plan;
    const under = (item: string, lists: string) => {
      const at = plan.html.indexOf(`${item}</li>`);
      expect(at).toBeGreaterThan(0);
      plan.html = `${plan.html.slice(0, at)}${item}${lists}</li>${plan.html.slice(at + item.length + 5)}`;
    };
    under(
      '<input disabled="" type="checkbox"> M02.VAL01 (AC-02): Run <code><span>TestSweepKeepsConfirmed</span></code>.',
      "<ul><li>a confirmed seat</li><li>a paid seat<ul><li>by card</li></ul></li><li>a held seat</li></ul>",
    );
    under(
      '<input disabled="" type="checkbox"> Verify all criteria against the final revision.',
      "<ol><li>at the tag</li><li>on CI</li></ol>",
    );
    return spec;
  }

  it("count in the row and show whole in the detail", async () => {
    open(at(nesting(), "/plan?m=M02&item=M02.VAL01"), nesting());
    await drawn();
    expect(text("#plan-item-M02\\.VAL01 [data-nested-count]")).toBe("+3 in its lists");
    const lists = one("[data-detail-column] [data-nested]");
    expect(
      [...lists.querySelectorAll(":scope > ul > li")].map((li) => li.firstChild?.textContent),
    ).toEqual(["a confirmed seat", "a paid seat", "a held seat"]);
    expect(lists.querySelector("ul ul li")?.textContent).toBe("by card");
  });

  it("show whole under a final check, which has no detail", async () => {
    open(at(nesting(), "/plan?m=final"), nesting());
    await drawn();
    expect(document.querySelectorAll("[data-nested-count]")).toHaveLength(0);
    expect([...document.querySelectorAll("[data-nested] li")].map((li) => li.textContent)).toEqual([
      "at the tag",
      "on CI",
    ]);
  });

  it("show whole in the card of the Trace that checks the criterion", async () => {
    open(at(nesting(), "/trace?ac=AC-02"), nesting());
    await drawn();
    const card = one('[data-check="M02.VAL01"]');
    expect(
      [...card.querySelectorAll("[data-nested] > ul > li")].map((li) => li.firstChild?.textContent),
    ).toEqual(["a confirmed seat", "a paid seat", "a held seat"]);
  });
});

describe("the Trace", () => {
  it("draws the chain of a criterion: its items with their entries, then each result apart", async () => {
    open(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    expect(ids("[data-check]", "data-check")).toEqual(["M01.VAL01"]);
    expect(ids('[data-check="M01.VAL01"] [data-item-entry]', "data-item-entry")).toEqual([
      "44",
      "46",
      "48",
    ]);
    expect(ids("[data-judgement]", "data-result")).toEqual(["PASS", "PASS"]);
    expect(ids("[data-judgement] [data-verdict]", "data-verdict")).toEqual([
      "CHANGES_REQUESTED",
      "APPROVED",
    ]);
    expect(one('[data-judgement="2"]').querySelector("[data-latest]")).not.toBeNull();
    // The latest judgement is whole; an earlier one starts at three lines.
    expect(one('[data-judgement="1"] .line-clamp-3 [data-written]')).toBeDefined();
    expect(one('[data-judgement="2"]').querySelector(".line-clamp-3")).toBeNull();
    expect(document.querySelectorAll("[data-step=reviews] [data-item-entry]")).toHaveLength(0);
    expect(document.querySelectorAll("[data-step=plan] [data-judgement]")).toHaveLength(0);
    expect([...document.querySelectorAll("[data-steps] li")].map((s) => s.textContent)).toEqual([
      "CriterionAC-01requirements.md L25",
      "Checked by the plan1 itemM01.VAL01",
      "Evidence3 evidence entries1 reopening",
      "Judged by the reviewPASSin 2 of 3 evaluations",
    ]);
  });

  it("lets the keyboard reach the criterion, each item and its entries, then each result, each leading to its line", async () => {
    open(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    const links = [...document.querySelectorAll<HTMLAnchorElement>("[data-chain] a[href]")];
    const stops = links
      .map((a) =>
        a.id === "trace-criterion"
          ? "criterion"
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
      "item",
      "entry 44",
      "entry 46",
      "entry 48",
      "result",
      "result",
    ]);
    expect(one("#trace-criterion").getAttribute("href")).toBe(
      `${at(goldens.expire, "/read/requirements")}?line=${goldens.expire.records.requirements.criteria[0]!.line}`,
    );
    expect(one("#trace-result-1").getAttribute("href")).toContain("/read/review?line=");
  });

  it("keeps the criteria that do not pass, and says when every one passes", async () => {
    const earlier = copy(goldens.expire);
    earlier.summary.latest = 0;
    open(at(earlier, "/trace?filter=failing"), earlier);
    await drawn();
    expect(ids("[data-criterion]", "data-criterion")).toEqual(["AC-02"]);
    expect(ids("[data-filter] [data-filter-count]", "data-filter-count")).toHaveLength(2);
    expect([...document.querySelectorAll("[data-filter]")].map((f) => f.textContent)).toEqual([
      "All2",
      "Not passing1",
    ]);
    cleanup();
    open(at(goldens.expire, "/trace?filter=failing"), goldens.expire);
    await drawn();
    expect(text("[data-none]")).toBe("Every criterion passes at the latest completed evaluation.");
  });

  it("says when no item declares a criterion and no evaluation judged it", async () => {
    const spec = copy(goldens.expire);
    spec.records.requirements.criteria.push({
      id: "AC-03",
      text: "Given more, then more.",
      line: 30,
    });
    open(at(spec, "/trace?ac=AC-03"), spec);
    await drawn();
    expect(text("[data-no-check]")).toBe("No item of the plan declares it.");
    expect(text("[data-no-judgement]")).toBe("No evaluation judged it.");
  });
});

describe("the Evidence", () => {
  const counts = (by: string) =>
    [...document.querySelectorAll(`[data-segments=${by}] a`)].map((a) => a.textContent);

  it("counts every entry in each filter, the one outside the form under no phase and no action", async () => {
    open(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    expect(counts("phase")).toEqual(["All5", "local3", "ci1", "No phase1"]);
    expect(counts("action")).toEqual(["All5", "Completed3", "Reopened1", "No action1"]);
    expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["44", "46", "48", "50", "51"]);
  });

  it("keeps the intersection of two choices, and clearing both restores the record order", async () => {
    const { app } = open(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    fireEvent.click(one('[data-action="Reopened"]'));
    await waitFor(() => expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["46"]));
    expect(counts("phase")).toEqual(["All1", "local1", "ci0", "No phase0"]);
    fireEvent.click(one('[data-phase="ci"]'));
    await waitFor(() => expect(text("[data-none] p")).toBe("No entry holds both choices."));
    fireEvent.click(one("[data-none] a"));
    await waitFor(() =>
      expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["44", "46", "48", "50", "51"]),
    );
    expect(app.router.state.location.search).toEqual({});
  });

  it("keeps the chosen entry under a filter that keeps it, and opens the latest one kept otherwise", async () => {
    const { app } = open(at(goldens.expire, "/evidence?entry=46"), goldens.expire);
    await drawn();
    // L46 is a local reopening: the local phase keeps it, ci leaves it out.
    expect(one('[data-phase="local"]').getAttribute("href")).toContain("entry=46");
    expect(one('[data-phase="ci"]').getAttribute("href")).not.toContain("entry=");
    fireEvent.click(one('[data-phase="ci"]'));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ phase: "ci" }));
    expect(one("[data-entry-detail]").getAttribute("data-entry-detail")).toBe("48");
    // An earlier entry the filter leaves out leads to the whole log.
    expect(one('[data-earlier-entry="46"]').getAttribute("href")).not.toContain("phase=");
  });

  it("shows a filter only where the entries differ, or where the address chose", async () => {
    const plain = copy(goldens.expire);
    plain.records.plan.events = plain.records.plan.events.map((event) => ({
      ...event,
      phase: "local",
      action: "Completed",
    }));
    open(at(plain, "/evidence"), plain);
    await drawn();
    expect(document.querySelector("[data-log-filters]")).toBeNull();
    cleanup();
    open(at(plain, "/evidence?phase=local"), plain);
    await drawn();
    expect(counts("phase")).toEqual(["All5", "local5"]);
    expect(document.querySelector("[data-segments=action]")).toBeNull();
  });

  it("chooses the entries with no phase by the empty value of the address", async () => {
    const { app } = open(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    fireEvent.click(one('[data-phase=""]'));
    await waitFor(() => expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["51"]));
    expect(app.router.state.location.search).toEqual({ phase: "" });
    expect(app.router.state.location.href).toContain("phase=");
  });

  it("opens an entry whole beside the table, with each item it names leading to the Plan", async () => {
    open(at(goldens.expire, "/evidence?entry=48"), goldens.expire);
    await drawn();
    expect(one('[data-entry="48"]').hasAttribute("data-chosen")).toBe(true);
    expect(
      [...document.querySelectorAll("[data-entry-items] a")].map((a) => a.getAttribute("href")),
    ).toEqual([
      `${at(goldens.expire, "/plan")}?m=M01&item=M01.VAL01`,
      `${at(goldens.expire, "/plan")}?m=M01&item=M01.CLOSE01`,
    ]);
    expect(text("[data-entry-whole]")).toBe("TestSweepReleases passed on CI");
    expect(ids("[data-earlier] [data-earlier-entry]", "data-earlier-entry")).toEqual(["46", "44"]);
  });

  it("shows an entry outside the form as written, naming no item", async () => {
    open(at(goldens.expire, "/evidence?entry=51"), goldens.expire);
    await drawn();
    expect(text("[data-entry-detail] [data-no-action]")).toBe("No action");
    expect(text("[data-no-items]")).toBe("This entry names no item.");
    expect(text("#evidence-text")).toBe("As written");
    expect(text("[data-entry-whole]")).toBe(
      "2026-12-15 · A note written by hand, outside the form",
    );
  });
});

describe("the Review", () => {
  const rows = (group: string) => ids(`[data-group=${group}] [data-finding]`, "data-finding");

  it("opens on the latest completed evaluation, with the findings open at it and those it resolved", async () => {
    open(at(goldens.expire, "/review"), goldens.expire);
    await drawn();
    expect(one('[data-evaluation-line="43"]').hasAttribute("data-chosen")).toBe(true);
    expect(rows("review-open")).toEqual(["REV-002"]);
    expect(rows("review-resolved")).toEqual(["REV-001"]);
    expect(text('[data-group=review-open] [data-finding="REV-002"]')).toContain(
      "No later decision",
    );
    expect(document.querySelector("[data-not-latest]")).toBeNull();
  });

  it("says of each finding an earlier evaluation left open what a later one decided of it", async () => {
    open(at(goldens.expire, "/review?rv=2"), goldens.expire);
    await drawn();
    expect(rows("review-open")).toEqual(["REV-001", "REV-002"]);
    expect(
      [...document.querySelectorAll("[data-group=review-open] [data-finding]")].map(
        (row) => row.lastElementChild?.textContent,
      ),
    ).toEqual(["RESOLVED in evaluation 2", "PARTIAL in evaluation 2"]);
    // The decision a later evaluation wrote is the same mark as everywhere.
    expect(
      ids("[data-group=review-open] [data-finding] > :last-child [data-tone]", "data-tone"),
    ).toEqual(["green", "amber"]);
    expect(text("[data-group=review-resolved] p")).toBe("This evaluation resolved no finding.");
    expect(one("#review-latest").getAttribute("href")).toBe(
      `${at(goldens.expire, "/review")}?rv=43`,
    );
  });

  it("lists the results that do not pass with their explanation, and the passes behind their count", async () => {
    open(at(goldens.expire, "/review?rv=2"), goldens.expire);
    await drawn();
    expect(ids("[data-tally]", "data-tally")).toEqual(["PASS", "FAIL"]);
    expect(ids("[data-not-passing] [data-criterion-result]", "data-criterion-result")).toEqual([
      "AC-02",
    ]);
    expect(document.querySelector("[data-passes]")).toBeNull();
    const toggle = one("#review-passes");
    expect(toggle.textContent).toBe("Show the 1 that pass");
    fireEvent.click(toggle);
    expect(ids("[data-passes] [data-criterion-result]", "data-criterion-result")).toEqual([
      "AC-01",
    ]);
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    // A pass the reader asked to see is whole, as the others are.
    expect(document.querySelector("[data-criterion-result] .truncate")).toBeNull();
  });

  it("opens a finding with its passage as written and the decision of the evaluation", async () => {
    open(at(goldens.expire, "/review?rv=43&finding=REV-001"), goldens.expire);
    await drawn();
    const detail = one('[data-finding-detail="REV-001"]');
    expect(detail.querySelector("[data-passage]")!.innerHTML).toBe(
      parsed(goldens.expire.records.review.findings[0]!.passage.html),
    );
    expect(detail.querySelector("[data-decision]")?.textContent).toContain("RESOLVED");
    expect(
      one('[data-group=review-resolved] [data-finding="REV-001"]').getAttribute("aria-expanded"),
    ).toBe("true");
  });
});

describe("the tabs", () => {
  it.each(["", "/read/requirements", "/plan", "/trace", "/evidence", "/review"])(
    "make the tab of %s alone the current page",
    async (rest) => {
      open(at(goldens.expire, rest), goldens.expire);
      await drawn();
      const tabs = one("#tab-overview").closest("nav")!;
      const current = [...tabs.querySelectorAll("[aria-current=page]")].map((tab) => tab.id);
      expect(current).toEqual([`tab-${rest.split("/")[1] || "overview"}`]);
    },
  );

  it("lead an address that names no view to the Overview of its spec, with one notice", async () => {
    const { app } = open(at(goldens.expire, "/nowhere"), goldens.expire);
    await drawn();
    expect(app.router.state.location.pathname).toBe(at(goldens.expire));
    expect(text("[data-notice]")).toBe(
      `No view at ${at(goldens.expire, "/nowhere")} in this spec.`,
    );
    expect(document.querySelectorAll("[data-notice]")).toHaveLength(1);
    expect(
      [...one("#tab-overview").closest("nav")!.querySelectorAll("[aria-current=page]")].map(
        (tab) => tab.id,
      ),
    ).toEqual(["tab-overview"]);
  });
});

describe("the open findings of the Review", () => {
  it("keep the decision that left a finding open, shown when the row opens", async () => {
    open(at(goldens.expire, "/review?rv=43&finding=REV-002"), goldens.expire);
    await drawn();
    const detail = one('[data-finding-detail="REV-002"]');
    expect(detail.closest("[data-group]")?.getAttribute("data-group")).toBe("review-open");
    expect(detail.querySelector("[data-decision] [data-tone]")?.textContent).toBe("PARTIAL");
  });

  it("give at the last evaluation the decision that kept each one open", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations.pop();
    open(at(spec, "/review"), spec);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-group=review-open] [data-finding]")].map(
        (row) => row.lastElementChild?.textContent,
      ),
    ).toEqual(["PARTIAL"]);
  });

  it("say at the last evaluation which one it raised, and nothing of one an earlier one left open", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations.at(-1)!.open.push("REV-003");
    open(at(spec, "/review?rv=57"), spec);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-group=review-open] [data-finding]")].map(
        (row) => row.lastElementChild?.textContent,
      ),
    ).toEqual(["", "New at this evaluation"]);
  });

  it("show in an earlier evaluation what a later one decided of the finding, beside its own decision", async () => {
    open(at(goldens.expire, "/review?rv=2&finding=REV-002"), goldens.expire);
    await drawn();
    const detail = one('[data-finding-detail="REV-002"]');
    // The first evaluation wrote no decision of REV-002; the second kept it open.
    expect(detail.querySelector('[data-decision="here"]')).toBeNull();
    const after = one('[data-finding-detail="REV-002"] [data-decision="after"]');
    expect(after.querySelector("h5")?.textContent).toBe("Decision in evaluation 2");
    expect(after.querySelector("[data-tone]")?.textContent).toBe("PARTIAL");
  });
});

describe("a finding the address names", () => {
  it("outside its evaluation says so, and leads to the evaluation that raised it", async () => {
    const { app } = open(at(goldens.expire, "/review?rv=57&finding=REV-001"), goldens.expire);
    await drawn();
    expect(text('[data-notice="elsewhere"]')).toBe(
      "REV-001 is neither open nor resolved at evaluation 3.Open it at evaluation 1",
    );
    fireEvent.click(one("#review-raised"));
    await waitFor(() =>
      expect(app.router.state.location.search).toEqual({ rv: 2, finding: "REV-001" }),
    );
    expect(document.querySelector('[data-notice="elsewhere"]')).toBeNull();
    expect(one('[data-finding-detail="REV-001"]')).toBeDefined();
  });

  it("at the evaluation that resolved it opens with no notice", async () => {
    open(at(goldens.expire, "/review?rv=43&finding=REV-001"), goldens.expire);
    await drawn();
    expect(document.querySelector('[data-notice="elsewhere"]')).toBeNull();
  });
});

describe("the evaluations of the Review", () => {
  it("lead from the head of one to the one before and after, and the last has no next", async () => {
    open(at(goldens.expire, "/review?rv=43"), goldens.expire);
    await drawn();
    const base = at(goldens.expire, "/review");
    expect(one("#review-head-previous").getAttribute("href")).toBe(`${base}?rv=2`);
    expect(one("#review-head-next").getAttribute("href")).toBe(`${base}?rv=57`);
    cleanup();
    open(at(goldens.expire, "/review?rv=57"), goldens.expire);
    await drawn();
    expect(document.querySelector("#review-head-next")).toBeNull();
    expect(one("[data-head-arrows] > :last-child").getAttribute("aria-disabled")).toBe("true");
  });

  it("have no arrows when the review holds one", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations = spec.records.review.evaluations.slice(0, 1);
    spec.summary.latest = 0;
    open(at(spec, "/review"), spec);
    await drawn();
    expect(document.querySelector("[data-head-arrows]")).toBeNull();
    expect(one("[data-selector]").querySelectorAll("a, [aria-disabled]")).toHaveLength(0);
  });

  it("write the commit of a revision as code and the words after it as the review writes them", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.evaluations[1]!.revision = "d4e5f6a0b1 on the branch `fix/expire`";
    open(at(spec, "/review?rv=43"), spec);
    await drawn();
    const revision = one("[data-evaluation] dd[data-written]");
    expect([...revision.querySelectorAll("code")].map((code) => code.textContent)).toEqual([
      "d4e5f6a0b1",
      "fix/expire",
    ]);
    expect(revision.textContent).toBe("d4e5f6a0b1 on the branch fix/expire");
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
      one('[data-group="review-open"] [data-finding="REV-002"]').hasAttribute("data-chosen"),
    ).toBe(true);
    expect(one('[data-finding-detail="REV-002"] [data-passage]').innerHTML).toBe(
      parsed(goldens.expire.records.review.findings[1]!.passage.html),
    );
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

describe("reading again", () => {
  it("keeps the view and its address when the new facts lock it, and says so in place, as the attention of the window does", async () => {
    const spec = goldens.expire;
    const { app } = open(at(spec, "/plan?item=M01.VAL01"), spec);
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
    open(at(spec), spec, { [`/api/specs/${spec.id}`]: down });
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
    const { app } = open(at(spec), spec, { [`/api/specs/${spec.id}`]: down });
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

  it("writes a count of one in the singular in Portuguese", async () => {
    const pt = { "/api/project": { name: "reservas", language: "pt-BR" } };
    open(at(goldens.expire, "/plan?m=M02&filter=open"), goldens.expire, pt);
    await drawn();
    expect([...document.querySelectorAll("[data-group-count]")].map((c) => c.textContent)).toEqual([
      "1 exibido · 0 de 1 marcado",
      "1 exibido · 0 de 1 marcado",
    ]);
    cleanup();
    open(at(goldens.expire), goldens.expire, pt);
    await drawn();
    expect(text('[data-evaluation="1"] b')).toBe("2 em aberto · 0 resolvidos");
    expect(text('[data-evaluation="2"] b')).toBe("1 em aberto · 1 resolvido");
  });

  it("writes the state of each record in Portuguese, which no record writes", async () => {
    const spec = copy(goldens.expire);
    spec.records.research = { ...spec.records.research, state: "absent" };
    spec.records.plan = { ...spec.records.plan, state: "partial" };
    open(at(spec, "/read/research"), spec, {
      "/api/project": { name: "reservas", language: "pt-BR" },
    });
    await drawn();
    expect(text('[data-read-record="research"] [data-tone]')).toBe("ausente");
    expect(text("[data-record-head] [data-tone]")).toBe("ausente");
    fireEvent.click(one("#sources-button"));
    expect(
      [...document.querySelectorAll("[data-source] h3 [data-tone]")].map(
        (mark) => mark.textContent,
      ),
    ).toEqual(["reconhecido", "ausente", "parcial", "parcial"]);
  });
});
