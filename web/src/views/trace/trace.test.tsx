import { cleanup } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("the Trace", () => {
  it("draws the chain of a criterion: its items with their entries, then each result apart", async () => {
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
    await drawn();
    expect(ids("[data-check]", "data-check")).toEqual(["M01.VAL01"]);
    expect(ids('[data-check="M01.VAL01"] [data-item-entry]', "data-item-entry")).toEqual([
      "25",
      "33",
      "41",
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
      "CriterionAC-01requirements.md L26",
      "Checked by the plan1 itemM01.VAL01",
      "Evidence3 evidence entries1 reopening",
      "Judged by the reviewPassedin 2 of 3 evaluations",
    ]);
  });

  it("lets the keyboard reach the criterion, each item and its entries, then each result, each leading to its line", async () => {
    openSpec(at(goldens.expire, "/trace?ac=AC-01"), goldens.expire);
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
      "entry 25",
      "entry 33",
      "entry 41",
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
    openSpec(at(earlier, "/trace?filter=failing"), earlier);
    await drawn();
    expect(ids("[data-criterion]", "data-criterion")).toEqual(["AC-02"]);
    expect(ids("[data-filter] [data-filter-count]", "data-filter-count")).toHaveLength(2);
    expect([...document.querySelectorAll("[data-filter]")].map((f) => f.textContent)).toEqual([
      "All2",
      "Not passing1",
    ]);
    cleanup();
    openSpec(at(goldens.expire, "/trace?filter=failing"), goldens.expire);
    await drawn();
    expect(text("[data-none]")).toBe("Every criterion passes at the latest completed evaluation.");
  });

  it("says when no item declares a criterion and no evaluation judged it", async () => {
    const spec = copy(goldens.expire);
    spec.records.requirements.criteria.push({
      ...spec.records.requirements.criteria[0]!,
      id: "AC-03",
      text: "Given more, then more.",
      line: 30,
    });
    openSpec(at(spec, "/trace?ac=AC-03"), spec);
    await drawn();
    expect(text("[data-no-check]")).toBe("No item of the plan declares it.");
    expect(text("[data-no-judgement]")).toBe("No evaluation judged it.");
  });
});
