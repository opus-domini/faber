import { cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { goldens } from "../testing/test-goldens";
import { at, diagnosed, drawn, one, openSpec, text } from "../testing/test-view";

afterEach(cleanup);

describe("the locks", () => {
  it("keep Trace open with impacts alone and explain the remaining locks", async () => {
    openSpec(at(goldens.rotate), goldens.rotate);
    await drawn();
    const locked = [...document.querySelectorAll("nav [data-locked]")].map((tab) =>
      tab.getAttribute("data-view"),
    );
    expect(locked).toEqual(["plan", "evidence", "review"]);
    expect(one("#tab-trace").tagName).toBe("A");
    for (const tab of document.querySelectorAll("nav [data-locked]")) {
      expect(tab.tagName).toBe("SPAN");
      expect(tab.getAttribute("aria-disabled")).toBe("true");
    }
    expect(text('[data-locked][data-view="plan"]')).toContain("locked: plan.md does not exist.");
    const notice = text('[data-notice="locks"]');
    expect(notice).toContain("Locked: Plan, Evidence, Review.");
    expect(notice).toContain("plan.md does not exist.");
    expect(notice).toContain("review.md does not exist.");
    expect(document.querySelector("[data-milestone], [data-final], [data-count]")).toBeNull();
  });

  it("send the address of a locked view to the Overview, with the notice", async () => {
    const { app } = openSpec(at(goldens.rotate, "/plan?item=M01.TASK01"), goldens.rotate);
    await drawn();
    expect(app.router.state.location.pathname).toBe(at(goldens.rotate));
    expect(text('[data-notice="locks"]')).toContain("plan.md does not exist.");
  });

  it("keep the notice of an address that names no view when the Overview is locked", async () => {
    const { app } = openSpec(at(goldens.legacy, "/nowhere"), goldens.legacy);
    await drawn();
    expect(app.router.state.location.pathname).toBe(at(goldens.legacy, "/read/requirements"));
    expect(text('[data-notice="missing"]')).toBe(
      `No view at ${at(goldens.legacy, "/nowhere")} in this spec.`,
    );
    expect(document.querySelector('[data-notice="locks"]')).not.toBeNull();
  });

  it("open a spec with no recognized record in Read, every other view locked, with one notice", async () => {
    const { app } = openSpec(at(goldens.legacy), goldens.legacy);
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

describe("Sources", () => {
  it("gives each record its path, state, digest and lines, and its diagnostics lead to their lines", async () => {
    const { app } = openSpec(at(goldens.expire), diagnosed());
    await drawn();
    fireEvent.click(one("#sources-button"));
    expect(one("#sources").hasAttribute("open")).toBe(true);
    const review = one('[data-source="review"]');
    expect(review.textContent).toContain("specs/2026-12/15-expire-stale-reservations/review.md");
    expect(review.querySelector("[data-tone]")?.textContent).toBe("Invalid");
    expect(review.querySelector("[data-digest]")?.textContent).toBe(
      goldens.expire.records.review.digest,
    );
    expect(review.querySelector("[data-lines]")?.textContent).toBe(
      String(goldens.expire.records.review.lines),
    );
    expect(one('[data-source="research"]').querySelector("[data-digest]")).toBeNull();
    fireEvent.click(one('[data-source="review"] [data-diagnostic="89"]'));
    await waitFor(() =>
      expect(app.router.state.location.pathname).toBe(at(goldens.expire, "/read/review")),
    );
    expect(app.router.state.location.search).toEqual({ line: 89 });
    expect(one("#sources").hasAttribute("open")).toBe(false);
  });
});

describe("the tabs", () => {
  it.each(["", "/read/requirements", "/plan", "/trace", "/evidence", "/review"])(
    "make the tab of %s alone the current page",
    async (rest) => {
      openSpec(at(goldens.expire, rest), goldens.expire);
      await drawn();
      const tabs = one("#tab-overview").closest("nav")!;
      const current = [...tabs.querySelectorAll("[aria-current=page]")].map((tab) => tab.id);
      expect(current).toEqual([`tab-${rest.split("/")[1] || "overview"}`]);
    },
  );

  it("lead an address that names no view to the Overview of its spec, with one notice", async () => {
    const { app } = openSpec(at(goldens.expire, "/nowhere"), goldens.expire);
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
