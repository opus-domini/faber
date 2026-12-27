import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import type { Spec } from "../../api.gen";
import { copy, goldens } from "../../testing/test-goldens";
import { serve } from "../../testing/test-serve";
import { at, drawn, english, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("the Plan", () => {
  it("shows the planned phase and returns to final checks from a direct item link", async () => {
    const spec = copy(goldens.expire);
    spec.records.plan.final[0]!.phase = "Release";
    const { app } = openSpec(at(spec, "/plan?item=FINAL01"), spec);
    await drawn();
    expect(text("#plan-item-FINAL01")).toContain("Release");
    expect(text("[data-detail] header")).toContain("Release");
    expect(one("#plan-next").getAttribute("href")).toContain("m=final");
    fireEvent.click(one("#plan-back"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ m: "final" }));
  });

  it("splits the checklist by kind with their counts, and offers the filters that keep some of its items apart", async () => {
    openSpec(at(goldens.expire, "/plan?m=M02"), goldens.expire);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-group]")].map(
        (g) =>
          `${g.getAttribute("data-group")} ${g.querySelector("[data-group-count]")?.textContent}`,
      ),
    ).toEqual(["TASK 1", "VAL 1", "CLOSE 1"]);
    expect(
      [...document.querySelectorAll("[data-filter]")].map(
        (f) =>
          `${f.getAttribute("data-filter")} ${f.querySelector("[data-filter-count]")?.textContent}`,
      ),
    ).toEqual(["all 3", "open 2"]);
    expect(one('[data-plan-item="M02.CLOSE01"] [data-state]').dataset.state).toBe("waiting");
    expect(one('[data-plan-item="M02.VAL01"] [data-state]').dataset.state).toBe("open");
    // While work is left, the marked items step back and the open ones do not.
    expect(one('[data-plan-item="M02.TASK01"]').className).toContain("text-muted");
    expect(one('[data-plan-item="M02.VAL01"]').className).not.toContain("text-muted");
  });

  it("heads the milestone with what it delivers, its place and its count, and shows each ID whole to a screen reader", async () => {
    const spec = copy(goldens.expire);
    spec.records.plan.milestones[1]!.delivers = { line: 60, text: "Only `held` seats go." };
    openSpec(at(spec, "/plan?m=M02"), spec);
    await drawn();
    expect(text("#plan-m-current")).toContain(spec.records.plan.milestones[1]!.text);
    expect(text("[data-delivers]")).toBe("Only held seats go.");
    expect(text("#plan-m-progress")).toMatch(/^Milestone 2 of 2 · 1 of 3 markedplan\.md L\d+$/);
    expect(text('[data-plan-item="M02.VAL01"] code')).toBe("M02.VAL01");
    cleanup();
    openSpec(at(goldens.expire, "/plan?m=final"), goldens.expire);
    await drawn();
    expect(document.querySelector("[data-delivers], #plan-milestone-read")).toBeNull();
    expect(text("#plan-m-progress")).toMatch(/^0 of \d+ marked$/);
  });

  it("tells in the index which milestones have work left", async () => {
    openSpec(at(goldens.expire, "/plan"), goldens.expire);
    await drawn();
    const state = (id: string) => one(`#plan-m-${id} [data-state]`).dataset.state;
    expect([state("M01"), state("M02"), state("final")]).toEqual(["marked", "open", "open"]);
    expect(document.querySelector("#plan-m-M01 progress")).toBeNull();
    const share = one("#plan-m-M02 progress") as HTMLProgressElement;
    expect([share.value, share.max]).toEqual([1, 3]);
    expect(text("#plan-m-M01 [data-reopened] .sr-only")).toBe("reopened in 1 entry");
    // The view opens at the first of them.
    expect(one("#plan-m-M02").hasAttribute("data-chosen")).toBe(true);
  });

  it("keeps the open items with their counts, and says when a filter leaves none", async () => {
    openSpec(at(goldens.expire, "/plan?m=M02&filter=open"), goldens.expire);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-plan-item]")].map((r) =>
        r.getAttribute("data-plan-item"),
      ),
    ).toEqual(["M02.VAL01", "M02.CLOSE01"]);
    expect(
      [...document.querySelectorAll("[data-group]")].map((g) => g.getAttribute("data-group")),
    ).toEqual(["VAL", "CLOSE"]);
    // Under a filter a group says how many of its rows it shows.
    expect([...document.querySelectorAll("[data-group-count]")].map((c) => c.textContent)).toEqual([
      "1 of 1",
      "1 of 1",
    ]);
    expect(one("[data-filter=open]").hasAttribute("data-chosen")).toBe(true);
    cleanup();
    openSpec(at(goldens.expire, "/plan?m=M02&filter=reopened"), goldens.expire);
    await drawn();
    expect(text("[data-none]")).toBe("No item of this milestone was reopened.");
  });

  it("shows an item with its criterion, its mark with the line that writes it, and the entry that says where it stands", async () => {
    openSpec(at(goldens.expire, "/plan?item=M01.VAL01"), goldens.expire);
    await drawn();
    expect(one("[data-item-state]").dataset.itemState).toBe("marked");
    expect(text("[data-item-state]")).toBe("Markedexecution.md L27");
    expect(one("#plan-detail-mark").getAttribute("href")).toBe(
      at(goldens.expire, "/read/execution?line=27"),
    );
    expect(text("#plan-detail")).toBe("M01.VAL01Validation");
    // The criterion leads to its trace, and its result stays there.
    expect(text("[data-proves]")).toContain("AC-01");
    expect(document.querySelector("[data-detail] [data-result]")).toBeNull();
    expect(one("#plan-trace-AC-01").getAttribute("href")).toBe(
      `${at(goldens.expire, "/trace")}?ac=AC-01`,
    );
    expect(one("#plan-detail-evidence").getAttribute("href")).toBe(
      at(goldens.expire, "/evidence?item=M01.VAL01"),
    );
    expect(text("#plan-detail-read")).toContain("plan.md L");
  });

  it("tells every entry by its word and its title, the newest first, with the one behind the mark open", async () => {
    openSpec(at(goldens.expire, "/plan?item=M01.VAL01"), goldens.expire);
    await drawn();
    // The list tells what happened before any entry is opened.
    expect(
      [...document.querySelectorAll("[data-item-entry]")].map(
        (e) =>
          `${e.getAttribute("data-item-entry")} ${e.getAttribute("data-words")} ${e.querySelector("[data-entry-title]")?.textContent}`,
      ),
    ).toEqual([
      `58 Passed,Limit ${goldens.expire.records.execution.events[2]!.title}`,
      `51 Reopened ${goldens.expire.records.execution.events[1]!.title}`,
      `43 Passed ${goldens.expire.records.execution.events[0]!.title}`,
    ]);
    const open = () =>
      [...document.querySelectorAll("[data-item-entry] [aria-expanded]")].map((button) =>
        button.getAttribute("aria-expanded"),
      );
    expect(open()).toEqual(["true", "false", "false"]);
    const toggle = one('[id="history-M01.VAL01-EV-001-toggle"]');
    fireEvent.click(toggle);
    fireEvent.click(one('[id="history-M01.VAL01-EV-002-toggle"]'));
    expect(open()).toEqual(["true", "true", "true"]);
    // Each says only its lines about the item: EV-001 also marks a task.
    const lines = (entry: number) =>
      [...document.querySelectorAll(`[data-item-entry="${entry}"] [data-outcome]`)].map(
        (line) => line.textContent,
      );
    expect(lines(43)).toEqual(["PassedTestSweepReleases passed."]);
    expect(lines(51)).toEqual([
      "ReopenedThe sweep read the clock twice; see <script>alert(1)</script>.",
    ]);
    expect(lines(58)).toEqual(["PassedTestSweepReleases passed on CI.", "Limitone time zone."]);
    expect(document.querySelector("[data-item-entry] [class*=line-clamp]")).toBeNull();
    fireEvent.click(toggle);
    expect(open()).toEqual(["true", "true", "false"]);
  });

  it("finds an earlier entry open again on Back to its link", async () => {
    const { app } = openSpec(at(goldens.expire, "/plan?item=M01.VAL01"), goldens.expire);
    await drawn();
    fireEvent.click(one('[id="history-M01.VAL01-EV-001-toggle"]'));
    const link = '[id="history-M01.VAL01-EV-001-entry"]';
    one(link).focus();
    fireEvent.click(one(link));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ entry: "EV-001" }));
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement).toBe(one(link)));
  });

  it("names no criterion for an item that declares none, and says when no entry names it", async () => {
    openSpec(at(goldens.expire, "/plan?item=M02.CLOSE01"), goldens.expire);
    await drawn();
    expect(one("[data-item-state]").dataset.itemState).toBe("waiting");
    expect(document.querySelector("[data-proves]")).toBeNull();
    expect(text("[data-no-entry]")).toBe("No evidence entry names this item.");
    expect(document.querySelector("#plan-detail-evidence")).toBeNull();
  });

  it("draws the code spans of an item as code and the rest as text", async () => {
    const spec = copy(goldens.expire);
    spec.records.plan.items[0] = {
      ...spec.records.plan.items[0]!,
      text: "Run `make ci-fast` <b>now</b>.",
    };
    openSpec(at(spec, "/plan?item=M01.TASK01"), spec);
    await drawn();
    const shown = one("[data-item-title]");
    expect([...shown.querySelectorAll("code")].map((c) => c.textContent)).toEqual(["make ci-fast"]);
    expect(shown.textContent).toBe("Run make ci-fast <b>now</b>.");
    expect(shown.querySelector("b")).toBeNull();
  });

  it("moves to the item before and after in place of the current one, so Back leads to the list", async () => {
    const { app } = openSpec(at(goldens.expire, "/plan?m=M01"), goldens.expire);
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

describe("a long list of items", () => {
  // long gives the second milestone twenty tasks, marked as told, before its
  // validation and its closure check.
  function long(checked: (n: number) => boolean): Spec {
    const spec = copy(goldens.expire);
    const { plan } = spec.records;
    const task = plan.items.find(({ id }) => id === "M02.TASK01")!;
    const tasks = Array.from({ length: 20 }, (_, i) => ({
      ...task,
      id: `M02.TASK${String(i + 1).padStart(2, "0")}`,
      line: 200 + i,
      checked: checked(i + 1),
      outcome: "",
    }));
    plan.items = plan.items.flatMap((item) => (item === task ? tasks : [item]));
    return spec;
  }
  const tasks = () => document.querySelectorAll("[data-group=TASK] [data-plan-item]").length;

  it("shows its first items, the count of all, and the others on request", async () => {
    openSpec(
      at(goldens.expire, "/plan?m=M02"),
      long(() => true),
    );
    await drawn();
    expect(tasks()).toBe(12);
    expect(text("[data-group=TASK] [data-group-count]")).toBe("20");
    expect(document.querySelectorAll("[data-group=VAL] [data-plan-item]")).toHaveLength(1);
    const button = one("#plan-M02-TASK-toggle");
    expect(button.textContent).toBe("Show 8 more");
    fireEvent.click(button);
    expect(tasks()).toBe(20);
    expect(document.activeElement?.id).toBe("plan-item-M02.TASK13");
    // The button goes up with the end of the list, and the page goes with it.
    const scroll = vi.spyOn(Element.prototype, "scrollIntoView");
    fireEvent.click(button);
    expect(tasks()).toBe(12);
    expect(scroll.mock.contexts).toEqual([button]);
    scroll.mockRestore();
  });

  it("stays whole while some are done and others are not", async () => {
    openSpec(
      at(goldens.expire, "/plan?m=M02"),
      long((n) => n < 16),
    );
    await drawn();
    expect(tasks()).toBe(20);
    expect(document.querySelector("#plan-M02-TASK-toggle")).toBeNull();
    expect(one("[data-chosen=first][data-plan-item]").dataset.planItem).toBe("M02.TASK16");
  });

  it("stays whole when its last open item is marked under the reader", async () => {
    const waiting = long((n) => n !== 5);
    openSpec(at(goldens.expire, "/plan?m=M02&item=M02.TASK03"), waiting);
    await drawn();
    expect(tasks()).toBe(20);
    one("[id='plan-item-M02.TASK18']").focus();
    serve({ "/api/project": english, [`/api/specs/${waiting.id}`]: long(() => true) });
    fireEvent.click(one("#read-again"));
    await waitFor(() =>
      expect(one('[data-plan-item="M02.TASK05"] [data-state]').dataset.state).toBe("marked"),
    );
    expect(tasks()).toBe(20);
    expect(document.activeElement?.id).toBe("plan-item-M02.TASK18");
  });

  it("opens where the arrow of the detail goes past its first items, and Back folds it again", async () => {
    const { app } = openSpec(
      at(goldens.expire, "/plan?item=M02.TASK12"),
      long(() => true),
    );
    await drawn();
    expect(tasks()).toBe(12);
    const next = one("[data-detail] [data-around] a:last-of-type");
    fireEvent.click(next);
    await waitFor(() => expect(one("[data-detail]").dataset.detail).toBe("M02.TASK13"));
    expect(tasks()).toBe(20);
    // The page takes the place it had, which is one of the shorter list.
    act(() => app.router.history.back());
    await waitFor(() => expect(one("[data-detail]").dataset.detail).toBe("M02.TASK12"));
    expect(tasks()).toBe(12);
    act(() => app.router.history.forward());
    await waitFor(() => expect(tasks()).toBe(20));
  });

  it("opens for an item of its end, and Back finds it as the reader left it", async () => {
    const { app } = openSpec(
      at(goldens.expire, "/plan?item=M02.TASK18"),
      long(() => true),
    );
    await drawn();
    expect(tasks()).toBe(20);
    const near = one("[id='plan-item-M02.TASK02']");
    near.focus();
    fireEvent.click(near);
    await waitFor(() => expect(one("[data-detail]").dataset.detail).toBe("M02.TASK02"));
    // The rows do not go from under the reader.
    expect(tasks()).toBe(20);
    fireEvent.click(one("#tab-overview"));
    await waitFor(() => expect(document.querySelector("[data-checklist]")).toBeNull());
    act(() => app.router.history.back());
    await waitFor(() => expect(tasks()).toBe(20));
    // A list that the reader folds stays so, with the item chosen among the hidden ones.
    act(() => app.router.history.back());
    await waitFor(() => expect(one("[data-detail]").dataset.detail).toBe("M02.TASK18"));
    fireEvent.click(one("#plan-M02-TASK-toggle"));
    expect(tasks()).toBe(12);
    fireEvent.click(one("#tab-overview"));
    await waitFor(() => expect(document.querySelector("[data-checklist]")).toBeNull());
    act(() => app.router.history.back());
    await waitFor(() => expect(tasks()).toBe(12));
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
      "M02.VAL01 (AC-02): Run <code><span>TestSweepKeepsConfirmed</span></code>",
      "<ul><li>a confirmed seat</li><li>a paid seat<ul><li>by card</li></ul></li><li>a held seat</li></ul>",
    );
    under(
      "FINAL01: Verify all criteria against the final revision",
      "<ol><li>at the tag</li><li>on CI</li></ol>",
    );
    return spec;
  }

  it("count in the row and show whole in the detail", async () => {
    openSpec(at(nesting(), "/plan?m=M02&item=M02.VAL01"), nesting());
    await drawn();
    expect(text("#plan-item-M02\\.VAL01 [data-nested-count]")).toBe("+3 in its lists");
    const lists = one("[data-detail-column] [data-nested]");
    expect(
      [...lists.querySelectorAll(":scope > ul > li")].map((li) => li.firstChild?.textContent),
    ).toEqual(["a confirmed seat", "a paid seat", "a held seat"]);
    expect(lists.querySelector("ul ul li")?.textContent).toBe("by card");
  });

  it("have no count in the row for one entry alone, which goes on with the text", async () => {
    const spec = copy(goldens.expire);
    const { plan } = spec.records;
    const item = "FINAL01: Verify all criteria against the final revision";
    plan.html = plan.html.replace(item, `${item}<ul><li>at the tag</li></ul>`);
    openSpec(at(spec, "/plan?m=final"), spec);
    await drawn();
    expect(document.querySelector("[data-nested-count]")).toBeNull();
    expect(text("[data-detail-column] [data-nested]")).toBe("at the tag");
  });

  it("show the lists of the selected final check in its detail", async () => {
    openSpec(at(nesting(), "/plan?m=final"), nesting());
    await drawn();
    expect(text("#plan-item-FINAL01 [data-nested-count]")).toBe("+2 in its lists");
    expect([...document.querySelectorAll("[data-nested] li")].map((li) => li.textContent)).toEqual([
      "at the tag",
      "on CI",
    ]);
  });

  it("show whole in the card of the Trace that checks the criterion", async () => {
    openSpec(at(nesting(), "/trace?ac=AC-02"), nesting());
    await drawn();
    const card = one('[data-check="M02.VAL01"]');
    expect(
      [...card.querySelectorAll("[data-nested] > ul > li")].map((li) => li.firstChild?.textContent),
    ).toEqual(["a confirmed seat", "a paid seat", "a held seat"]);
  });
});
