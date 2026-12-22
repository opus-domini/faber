import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../testing/test-goldens";
import { at, drawn, one, openSpec, parsed, text } from "../testing/test-view";

afterEach(cleanup);

describe("a view whose address chooses no row", () => {
  const first = () => [...document.querySelectorAll('[data-chosen="first"]')].map((row) => row.id);

  it("opens the first open item of the milestone in the Plan, and leaves the address as it is", async () => {
    const { app } = openSpec(at(goldens.expire, "/plan?m=M02"), goldens.expire);
    await drawn();
    expect(first()).toEqual(["plan-item-M02.VAL01"]);
    expect(text("[data-detail-column] #plan-detail-read")).toBe("plan.md L55");
    expect(app.router.state.location.search).toEqual({ m: "M02" });
    cleanup();
    openSpec(at(goldens.expire, "/plan?m=M01"), goldens.expire);
    await drawn();
    // Every item of M01 is marked, so the first item opens.
    expect(first()).toEqual(["plan-item-M01.TASK01"]);
  });

  it("opens the first criterion that does not pass in the Trace, else the first", async () => {
    const earlier = copy(goldens.expire);
    earlier.summary.latest = 0;
    openSpec(at(earlier, "/trace"), earlier);
    await drawn();
    expect(first()).toEqual(["trace-ac-AC-02"]);
    cleanup();
    openSpec(at(goldens.expire, "/trace"), goldens.expire);
    await drawn();
    expect(first()).toEqual(["trace-ac-AC-01"]);
    expect(document.querySelector("[data-detail-column] [data-steps]")).not.toBeNull();
  });

  it("opens the latest entry the filters keep in the Evidence", async () => {
    openSpec(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    expect(first()).toEqual(["evidence-entry-EV-005"]);
    cleanup();
    openSpec(at(goldens.expire, "/evidence?phase=local&action=Completed"), goldens.expire);
    await drawn();
    expect(first()).toEqual(["evidence-entry-EV-004"]);
    expect(text("[data-detail-column] [data-entry-text]").trim()).toBe(
      "Confirmed reservations skipped",
    );
  });

  it("marks a row the reader chose as a choice of the reader's", async () => {
    openSpec(at(goldens.expire, "/plan?m=M02&item=M02.TASK01"), goldens.expire);
    await drawn();
    expect(first()).toEqual([]);
    expect(one("#plan-item-M02\\.TASK01").getAttribute("data-chosen")).toBe("");
  });
});

describe("the addresses", () => {
  it("name an item that does not exist in a notice, and keep the Plan", async () => {
    openSpec(at(goldens.expire, "/plan?item=M99.TASK01"), goldens.expire);
    await drawn();
    expect(text('[data-notice="missing"]')).toBe("No item M99.TASK01 in this plan.");
    expect(one("[data-checklist]").dataset.checklist).toBe("M01");
  });

  it("name a criterion, an entry, an evaluation and a finding that do not exist, each in its view", async () => {
    const cases: [string, string][] = [
      ["/trace?ac=AC-99", "No criterion AC-99 in these requirements."],
      ["/evidence?entry=EV-999", "No entry EV-999 in the execution record."],
      ["/review?rv=EVAL-999", "No evaluation EVAL-999 in this review."],
      ["/review?rv=EVAL-002&finding=REV-099", "No finding REV-099 in this review."],
    ];
    for (const [rest, notice] of cases) {
      const { app } = openSpec(at(goldens.expire, rest), goldens.expire);
      await drawn();
      expect(text('[data-notice="missing"]')).toBe(notice);
      expect(app.router.state.location.pathname).toBe(at(goldens.expire, rest.split("?")[0]));
      cleanup();
    }
  });

  it("open the passage of a finding the address names, at its evaluation", async () => {
    openSpec(at(goldens.expire, "/review?rv=EVAL-002&finding=REV-002"), goldens.expire);
    await drawn();
    expect(one('[data-evaluation-line="56"]').hasAttribute("data-chosen")).toBe(true);
    expect(
      one('[data-group="review-open"] [data-finding="REV-002"]').hasAttribute("data-chosen"),
    ).toBe(true);
    expect(one('[data-finding-detail="REV-002"] [data-passage]').innerHTML).toBe(
      parsed(goldens.expire.records.review.findings[1]!.passage.html),
    );
    expect(document.querySelector('[data-notice="missing"]')).toBeNull();
  });

  it("make each choice an entry of the history, undone by Back and redone by Forward", async () => {
    const { app } = openSpec(at(goldens.expire, "/plan"), goldens.expire);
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
