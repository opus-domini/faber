import { cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import type { Spec } from "../../api.gen";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("the Plan", () => {
  it("shows the planned phase and returns to final checks from a direct item link", async () => {
    const spec = copy(goldens.expire);
    spec.records.plan.final[0]!.phase = "Release";
    const { app } = openSpec(at(spec, "/plan?item=FINAL01"), spec);
    await drawn();
    expect(text("#plan-item-FINAL01")).toContain("Release");
    expect(text("#plan-detail")).toContain("Release");
    expect(one("#plan-next").getAttribute("href")).toContain("m=final");
    fireEvent.click(one("#plan-back"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ m: "final" }));
  });

  it("splits the checklist by kind with their counts, and the filter says how many each choice holds", async () => {
    openSpec(at(goldens.expire, "/plan?m=M02"), goldens.expire);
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
    expect(text("[data-plan-milestone=M01] [data-reopened]")).toBe("Reopened once");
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
    // Under a filter a group says how many rows it shows apart from how many are marked.
    expect([...document.querySelectorAll("[data-group-count]")].map((c) => c.textContent)).toEqual([
      "1 shown · 0 of 1 marked",
      "1 shown · 0 of 1 marked",
    ]);
    expect(one("[data-filter=open]").hasAttribute("data-chosen")).toBe(true);
    cleanup();
    openSpec(at(goldens.expire, "/plan?m=M02&filter=reopened"), goldens.expire);
    await drawn();
    expect(text("[data-none]")).toBe("No item of this milestone was reopened.");
  });

  it("shows an item with its mark, its criterion with the latest result and its revision, and its entries in record order", async () => {
    openSpec(at(goldens.expire, "/plan?item=M01.VAL01"), goldens.expire);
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
    ).toEqual(["25", "33", "41"]);
    const reopening = one('[data-item-entry="33"] [data-entry-text]');
    expect(reopening.className).not.toContain("line-clamp");
    expect(reopening.textContent).toBe(
      goldens.expire.records.execution.events.find((e) => e.line === 33)!.text,
    );
  });

  it("offers the whole of an entry only when its three lines do not hold it, and never clamps a reopening", async () => {
    // jsdom draws nothing: the text of every entry here needs more than the
    // three lines it is given.
    const height = vi.spyOn(Element.prototype, "scrollHeight", "get").mockReturnValue(120);
    openSpec(at(goldens.expire, "/plan?item=M01.VAL01"), goldens.expire);
    await drawn();
    const completed = one('[data-item-entry="25"]');
    const toggle = completed.querySelector("button")!;
    expect(completed.querySelector("[data-entry-text]")!.className).toContain("line-clamp-3");
    expect(toggle.textContent).toBe("Show the whole entry");
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(toggle);
    expect(completed.querySelector("[data-entry-text]")!.className).not.toContain("line-clamp");
    expect(toggle.textContent).toBe("Show less");
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    expect(one('[data-item-entry="33"]').querySelector("button")).toBeNull();
    height.mockRestore();
    cleanup();
    openSpec(at(goldens.expire, "/plan?item=M01.VAL01"), goldens.expire);
    await drawn();
    expect(one('[data-item-entry="25"]').querySelector("button")).toBeNull();
  });

  it("says when an item declares no criterion and no entry names it", async () => {
    openSpec(at(goldens.expire, "/plan?item=M02.CLOSE01"), goldens.expire);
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
    openSpec(at(spec, "/plan?item=M01.TASK01"), spec);
    await drawn();
    const shown = one("[data-detail] p[data-written]");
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
      "M02.VAL01 (AC-02): Run <code><span>TestSweepKeepsConfirmed</span></code>.",
      "<ul><li>a confirmed seat</li><li>a paid seat<ul><li>by card</li></ul></li><li>a held seat</li></ul>",
    );
    under(
      "FINAL01: Verify all criteria against the final revision.",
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
