import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";
import { copy, goldens } from "../testing/test-goldens";
import { scoped } from "../testing/test-scope";
import { asking, at, drawn, one, openSpec, text } from "../testing/test-view";

// tight gives the window a width where the detail beside a list is narrow, or
// takes it away, as someone who drags the edge of the window does.
let tight = true;
const watching = new Set<() => void>();
function resize(narrow: boolean) {
  tight = narrow;
  act(() => watching.forEach((changed) => changed()));
}

beforeEach(() => {
  tight = true;
  vi.spyOn(window, "matchMedia").mockImplementation(
    (media) =>
      ({
        media,
        get matches() {
          return tight;
        },
        addEventListener: (_: string, changed: () => void) => watching.add(changed),
        removeEventListener: (_: string, changed: () => void) => watching.delete(changed),
      }) as unknown as MediaQueryList,
  );
});

afterEach(() => {
  cleanup();
  expect(watching.size).toBe(0);
  localStorage.clear();
  vi.restoreAllMocks();
});

const toggle = () => one("#list-toggle");
const noToggle = () => expect(document.getElementById("list-toggle")).toBeNull();
const hidden = () => one("[data-list-column]").dataset.listColumn === "hidden";

describe("the list beside a detail", () => {
  it.each([
    ["/trace?ac=AC-01", "1 of 2"],
    ["/evidence?entry=EV-001", "5 of 5"],
    ["/review?rv=EVAL-001", "2 of 2"],
    ["/review?finding=REV-002", "1 of 2"],
  ])("hides from %s, says the place of the row in it and comes back", async (path, place) => {
    openSpec(at(goldens.expire, path), goldens.expire);
    await drawn();
    expect(hidden()).toBe(false);
    expect(document.querySelector("[data-at]")).toBeNull();
    expect(toggle().title).toBe("Hide the list");
    expect(toggle().getAttribute("aria-label")).toBe("Hide the list");
    expect(toggle().getAttribute("aria-expanded")).toBe("true");

    const button = toggle();
    fireEvent.click(button);
    expect(hidden()).toBe(true);
    expect(text("[data-at]")).toBe(place);
    // The button is the same one, so it keeps the focus and brings the list back.
    expect(toggle()).toBe(button);
    expect(button.title).toBe("Show the list");
    expect(button.getAttribute("aria-label")).toBe("Show the list");
    expect(button.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(button);
    expect(hidden()).toBe(false);
    expect(document.querySelector("[data-at]")).toBeNull();
  });

  it("stays hidden from one row to the next, in the other views and on the next visit", async () => {
    const { app } = openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    fireEvent.click(toggle());
    fireEvent.click(one("#trace-next"));
    await waitFor(() => expect(text("[data-at]")).toBe("2 of 2"));
    expect(hidden()).toBe(true);
    // The address and the history say nothing of it.
    expect(app.router.state.location.search).toEqual({ ac: "AC-02" });
    fireEvent.click(one('a[data-view="evidence"]'));
    await waitFor(() => expect(text("[data-at]")).toBe("1 of 5"));
    expect(hidden()).toBe(true);
    cleanup();
    openSpec(at(goldens.expire, "/review"), goldens.expire);
    await drawn();
    expect(hidden()).toBe(true);
    fireEvent.click(toggle());
    cleanup();
    openSpec(at(goldens.expire, "/review"), goldens.expire);
    await drawn();
    expect(hidden()).toBe(false);
  });

  it("counts the rows that the filter leaves, and offers the button for a single one", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[2]!.outcomes[0]!.findings = ["REV-001"];
    openSpec(at(spec, "/evidence?group=M01"), spec);
    await drawn();
    fireEvent.click(toggle());
    expect(text("[data-at]")).toBe("1 of 3");
    expect(document.querySelector("#evidence-next")).not.toBeNull();
    cleanup();
    openSpec(at(spec, "/evidence?links=finding"), spec);
    await drawn();
    expect(text("[data-at]")).toBe("1 of 1");
    expect(document.querySelector("#evidence-next")).toBeNull();
    fireEvent.click(toggle());
    expect(hidden()).toBe(false);
  });

  it("shows whatever was chosen where no detail stands beside it", async () => {
    localStorage.setItem("faber.list", "hidden");
    // The one evaluation of a review takes the place of the list.
    openSpec(at(goldens.expire, "/review"), asking());
    await drawn();
    expect(hidden()).toBe(false);
    noToggle();
    cleanup();
    // A filter that leaves nothing has no detail, and the way out is in the list.
    openSpec(at(goldens.expire, "/evidence?group=M99"), goldens.expire);
    await drawn();
    expect(document.querySelector("[data-detail-column]")).toBeNull();
    expect(hidden()).toBe(false);
    cleanup();
    // The checklist of the Plan is what its milestone says.
    openSpec(at(goldens.expire, "/plan"), goldens.expire);
    await drawn();
    expect(document.querySelector("[data-detail-column]")).not.toBeNull();
    expect(hidden()).toBe(false);
    noToggle();
  });

  it("comes back in a window with room for both, and goes again in a narrower one", async () => {
    localStorage.setItem("faber.list", "hidden");
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    expect(hidden()).toBe(true);
    resize(false);
    expect(hidden()).toBe(false);
    noToggle();
    expect(document.querySelector("[data-at]")).toBeNull();
    resize(true);
    expect(hidden()).toBe(true);
  });

  it("comes back with the chosen row in view", async () => {
    openSpec(at(goldens.expire, "/evidence?entry=EV-001"), goldens.expire);
    await drawn();
    const row = one("#evidence-entry-EV-001");
    const scroll = vi.spyOn(row, "scrollIntoView");
    let top = window.innerHeight + 200;
    row.getBoundingClientRect = () => new DOMRect(0, top, 300, 60);
    fireEvent.click(toggle());
    expect(scroll).not.toHaveBeenCalled();
    fireEvent.click(toggle());
    expect(scroll).toHaveBeenCalledExactlyOnceWith({ block: "nearest" });
    // A row in view stays where it is.
    top = 200;
    fireEvent.click(toggle());
    fireEvent.click(toggle());
    expect(scroll).toHaveBeenCalledOnce();
  });

  it("starts each detail at its top while the head of the last one was under the tabs", async () => {
    localStorage.setItem("faber.list", "hidden");
    const scroll = vi.spyOn(window, "scrollBy").mockImplementation(() => {});
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    expect(scroll).not.toHaveBeenCalled();
    // The line stays at 44 px while its panel went 300 px up.
    vi.spyOn(Element.prototype, "getBoundingClientRect").mockImplementation(function (
      this: Element,
    ) {
      return new DOMRect(0, this.matches("[data-head-line]") ? 44 : -256, 900, 48);
    });
    fireEvent.click(one("#trace-next"));
    await waitFor(() => expect(text("[data-at]")).toBe("2 of 2"));
    expect(scroll).toHaveBeenCalledExactlyOnceWith(0, -300);
  });

  it("has the chosen row in view on the way back to an entry left without the list", async () => {
    localStorage.setItem("faber.list", "hidden");
    const { app } = openSpec(at(goldens.expire, "/evidence?entry=EV-005"), goldens.expire);
    await drawn();
    fireEvent.click(one("#evidence-next"));
    await waitFor(() => expect(text("[data-at]")).toBe("2 of 5"));
    fireEvent.click(toggle());
    const row = one("#evidence-entry-EV-005");
    const scroll = vi.spyOn(row, "scrollIntoView");
    row.getBoundingClientRect = () => new DOMRect(0, window.innerHeight + 200, 300, 60);
    act(() => app.router.history.back());
    await waitFor(() => expect(scroll).toHaveBeenCalledExactlyOnceWith({ block: "center" }));
    // An entry left beside the list keeps the place the reader left.
    act(() => app.router.history.forward());
    await waitFor(() => expect(row.hasAttribute("data-chosen")).toBe(false));
  });

  it("goes on from the part of the text that was being read", async () => {
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    const column = one("[data-detail-column]");
    const parts = [...column.querySelectorAll("h4")];
    // Each part is 100 px under the one before, and the fixed line ends at 105 px.
    let read = 0;
    parts.forEach((part, i) => {
      part.getBoundingClientRect = () => new DOMRect(0, 60 + i * 100 - read, 300, 40);
    });
    column.querySelectorAll<HTMLElement>("*").forEach((part) => {
      part.checkVisibility = () => part.localName === "h4";
    });
    one("[data-head-line]").getBoundingClientRect = () => new DOMRect(0, 57, 300, 48);
    one("[data-head-line]").parentElement!.getBoundingClientRect = () => new DOMRect(0, 57);
    const scroll = vi.spyOn(window, "scrollBy").mockImplementation(() => {});
    // A detail at its start stays there.
    fireEvent.click(toggle());
    expect(scroll).not.toHaveBeenCalled();
    fireEvent.click(toggle());
    expect(column.scrollTop).toBe(0);

    column.scrollTop = 40;
    read = 20;
    fireEvent.click(toggle());
    // The second part stands at 140 px, and goes under the line.
    expect(scroll).toHaveBeenLastCalledWith(0, 140 - 109);
    column.getBoundingClientRect = () => new DOMRect(0, -200, 300, 900);
    vi.spyOn(window, "getComputedStyle").mockReturnValue({
      scrollPaddingTop: "56px",
    } as CSSStyleDeclaration);
    column.scrollTop = 0;
    fireEvent.click(toggle());
    expect(column.scrollTop).toBe(140 - 109);
  });

  it("goes on in the text of a rule, not in the criteria under it", async () => {
    const spec = scoped();
    openSpec(at(spec, "/trace?goal=G-01"), spec);
    await drawn();
    const column = one("[data-detail-column]");
    const rule = one("[data-detail-column] li[data-declaration]:has(li)");
    const words = rule.querySelector<HTMLElement>("[data-written]")!;
    const criterion = rule.querySelector<HTMLElement>("li")!;
    column.querySelectorAll<HTMLElement>("*").forEach((part) => {
      part.checkVisibility = () => part === words || part === criterion;
    });
    one(".under-tabs").getBoundingClientRect = () => new DOMRect(0, 57, 300, 48);
    // The text is half as tall where it has both columns.
    words.getBoundingClientRect = () =>
      hidden() ? new DOMRect(0, 160, 600, 100) : new DOMRect(0, 60, 300, 200);
    criterion.getBoundingClientRect = () => new DOMRect(0, 270, 300, 30);
    const scroll = vi.spyOn(window, "scrollBy").mockImplementation(() => {});
    column.scrollTop = 40;
    fireEvent.click(toggle());
    // The line ended 49 px down a text of 200 px, so it does 24.5 px down one of 100 px.
    expect(scroll).toHaveBeenLastCalledWith(0, 160 + 24.5 - 109);
  });

  it("works for this page when the browser refuses to keep it", async () => {
    vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("refused");
    });
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new Error("refused");
    });
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    expect(hidden()).toBe(false);
    fireEvent.click(toggle());
    expect(hidden()).toBe(true);
  });
});
