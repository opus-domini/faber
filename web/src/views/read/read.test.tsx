import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("Read", () => {
  it("navigates from the generated index to the evaluation in this snapshot", async () => {
    const { app } = openSpec(at(goldens.expire, "/read/review"), goldens.expire);
    await drawn();
    const link = one('table [data-record-link="#eval-002"] a');
    expect(link.getAttribute("href")).toContain("/read/review?line=56");
    link.focus();
    fireEvent.click(link);
    await waitFor(() => expect(app.router.state.location.search).toEqual({ line: 56 }));
    await waitFor(() =>
      expect(one('[data-rendered-of="review"] [data-chosen]').dataset.evaluation).toBe("EVAL-002"),
    );
    act(() => app.router.history.back());
    await waitFor(() => expect(app.router.state.location.search).toEqual({}));
    await waitFor(() =>
      expect(document.activeElement).toBe(one('table [data-record-link="#eval-002"] a')),
    );
  });

  it("follows exact citations across records without adding choice relationships", async () => {
    const spec = copy(goldens.expire);
    spec.records.plan.html += `<p>
      <span data-record-link="#dec-01">DEC-01</span>
      <span data-record-link="requirements.md#dec-01">DEC-01</span>
      <span data-record-link="review.md#eval-002">EVAL-002</span>
      <span data-record-link="requirements.md#dec-02">DEC-01</span>
      <span data-record-link="plan.md#dec-01">DEC-01</span>
      <span data-record-link="requirements.md#amd-01">AMD-01</span>
    </p>`;
    const { app } = openSpec(at(spec, "/read/plan"), spec);
    await drawn();
    const citations = document.querySelectorAll("[data-record-link] a");
    // The first one is the link to the requirements under the title.
    expect(citations).toHaveLength(3);
    expect(citations[2]!.getAttribute("href")).toBe(at(spec, "/read/review?line=56"));
    one('[data-record-link="review.md#eval-002"] a').focus();
    fireEvent.click(citations[2]!);
    await waitFor(() =>
      expect(document.activeElement).toBe(one('[data-rendered-of="review"] [data-chosen]')),
    );
    act(() => app.router.history.back());
    await waitFor(() =>
      expect(document.activeElement).toBe(one('[data-record-link="review.md#eval-002"] a')),
    );
    fireEvent.click(one('[data-record-link="requirements.md#dec-01"] a'));
    await waitFor(() => expect(app.router.state.location.pathname).toContain("/read/requirements"));
    expect(one("[data-choice][data-chosen]").dataset.choice).toBe("DEC-01");
    expect(document.querySelectorAll("[data-choice]")).toHaveLength(2);
    const source = one("#read-source-DEC-01");
    source.focus();
    fireEvent.click(source);
    await waitFor(() => expect(document.activeElement).toBe(one("[data-source-of] [data-chosen]")));
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement).toBe(one("#read-source-DEC-01")));
  });

  it("keeps local prose citations in their own record and rejects contradictory IDs", async () => {
    const spec = copy(goldens.expire);
    spec.records.requirements.html =
      `<p>
      <span data-record-link="#dec-01">accepted layout</span>
      <span data-record-link="#q-01">Q-01</span>
      <span data-record-link="#dec-01">Q-01</span>
      <span data-record-link="#dec-01">DEC-02</span>
      <span data-record-link="#dec-01">M01</span>
      <span data-record-link="#dec-01">M01.VAL01</span>
      <span data-record-link="#dec-01">FINAL01</span>
      <span data-record-link="#dec-03">unknown decision</span>
    </p>` + spec.records.requirements.html;
    const { app } = openSpec(at(spec, "/read/requirements"), spec);
    await drawn();
    const links = document.querySelectorAll<HTMLAnchorElement>("[data-record-link] a");
    expect([...links].map((link) => link.textContent)).toEqual(["accepted layout", "Q-01"]);
    links[0]!.focus();
    fireEvent.click(links[0]!);
    const selected = one('[data-choice="DEC-01"]');
    await waitFor(() => expect(document.activeElement).toBe(selected));
    const citation = one('[data-record-link="#dec-01"] a');
    citation.focus();
    fireEvent.click(citation);
    await waitFor(() => expect(document.activeElement).toBe(selected));
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement).toBe(one('[data-record-link="#dec-01"] a')));
  });

  it("takes a checked item back to its exact declaration in the plan", async () => {
    const { app } = openSpec(at(goldens.expire, "/read/execution"), goldens.expire);
    await drawn();
    const link = one("#read-item-M01\\.VAL01");
    expect(link.textContent).toBe("M01.VAL01");
    link.focus();
    fireEvent.click(link);
    await waitFor(() => expect(app.router.state.location.pathname).toContain("/read/plan"));
    expect(app.router.state.location.search).toEqual({
      line: goldens.expire.records.plan.items.find((i) => i.id === "M01.VAL01")!.line,
    });
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement).toBe(one("#read-item-M01\\.VAL01")));
  });

  it("outlines the sections of a record, each leading to its heading", async () => {
    const { app } = openSpec(at(goldens.expire, "/read/requirements"), goldens.expire);
    await drawn();
    const sections = [
      ...document.querySelectorAll('[data-outline="desk"] [data-outline-level="2"]'),
    ];
    expect(sections.map((link) => link.getAttribute("data-outline-line"))).toEqual([
      "14",
      "23",
      "30",
      "41",
    ]);
    fireEvent.click(sections[1]!);
    await waitFor(() => expect(app.router.state.location.search).toEqual({ line: 23 }));
    await waitFor(() =>
      expect(one('[data-rendered-of="requirements"] [data-chosen]').tagName).toBe("H2"),
    );
    expect(text('[data-rendered-of="requirements"] [data-chosen]')).toBe(
      "2. Requirements (FR / NFR)",
    );
  });

  it("shows the source as the file, byte for byte, and a diagnostic leads to its line", async () => {
    const { app } = openSpec(at(goldens.expire, "/read/review?source=1"), goldens.expire);
    await drawn();
    expect(text('[data-source-of="review"]')).toBe(goldens.expire.records.review.source);
    fireEvent.click(one("#read-diagnostic-1"));
    await waitFor(() =>
      expect(app.router.state.location.search).toEqual({ source: true, line: 89 }),
    );
    await waitFor(() =>
      expect(one('[data-source-of="review"] [data-chosen]').getAttribute("data-line")).toBe("89"),
    );
  });

  it("says that a record is absent, that a record does not exist, and that a line is beyond the file", async () => {
    openSpec(at(goldens.expire, "/read/research"), goldens.expire);
    await drawn();
    expect(text("#read-record-research")).toContain("Absent");
    expect(ids("#read-record-research [data-icon]", "data-icon")).toEqual(["file-text"]);
    expect(text("[data-absent]")).toBe("research.md does not exist in this spec.");
    cleanup();
    openSpec(at(goldens.expire, "/read/notes"), goldens.expire);
    await drawn();
    expect(text('[data-notice="missing"]')).toBe(
      "No record notes in a spec. Here are its requirements.",
    );
    cleanup();
    openSpec(at(goldens.expire, "/read/plan?line=999"), goldens.expire);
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
    openSpec(at(goldens.expire, "/read/requirements?line=21"), goldens.expire);
    await drawn();
    const chosen = [...document.querySelectorAll("[data-rendered-of] [data-chosen]")];
    expect(chosen.map((e) => [e.tagName, e.getAttribute("data-line")])).toEqual([["TR", "21"]]);
    expect(chosen[0]?.textContent?.trim().split(/\s+/).join(" ")).toBe("fifteen minutes released");
  });

  it("marks the mode it shows, and that one alone", async () => {
    const chosen = () =>
      ["#read-rendered", "#read-source"].filter((id) => one(id).hasAttribute("data-chosen"));
    openSpec(at(goldens.expire, "/read/plan?line=35"), goldens.expire);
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
      openSpec(at(goldens.expire, "/read/plan"), goldens.expire);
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
      openSpec(at(goldens.expire, "/read/plan"), goldens.expire);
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
