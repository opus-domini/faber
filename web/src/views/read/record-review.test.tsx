import { cleanup } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";
import { mountReview } from "./mount-review";
import { outlineOf } from "./use-current-section";

afterEach(cleanup);

const { review } = goldens.expire.records;

async function read(record: string) {
  openSpec(at(goldens.expire, `/read/${record}`), goldens.expire);
  await drawn();
}

// The names and the values of a strip of fields.
const fields = (strip: string) =>
  [...document.querySelectorAll(`${strip} dl > div`)].map((field) =>
    [...field.children].map((part) => part.textContent.trim()),
  );

describe("the review in Read", () => {
  it("states the fields of each evaluation, and only its verdict has a color", async () => {
    await read("review");
    expect(ids("[data-evaluation]", "data-evaluation")).toEqual([
      "EVAL-001",
      "EVAL-002",
      "EVAL-003",
    ]);
    const strip = '[data-evaluation="EVAL-002"] [data-facts]';
    expect(fields(strip)).toEqual([
      ["Verdict", "Approved"],
      ["Date", "2026-12-16"],
      ["Phase", "CI"],
      ["Revision", "d4e5f6a"],
    ]);
    expect(ids(`${strip} [data-tone]`, "data-tone")).toEqual(["green"]);
    expect(document.querySelectorAll("table [data-tone]")).toHaveLength(0);
    expect(ids("table [data-token]", "data-token")).toEqual([
      "PENDING",
      "APPROVED",
      "CHANGES_REQUESTED",
    ]);
    expect(one("#read-review-EVAL-002").getAttribute("href")).toBe(
      at(goldens.expire, "/review?rv=EVAL-002"),
    );
  });

  it("starts each result with its criterion, and colors the result alone", async () => {
    await read("review");
    const row = (line: number) => `li[data-line="${line}"]`;
    expect(text(`${row(35)} [data-requirement-body]`).trim()).toBe(
      "Failed — A confirmed reservation lost its seat when it was confirmed during the sweep.",
    );
    expect(ids("li[data-requirement] [data-tone]", "data-tone")).toEqual([
      "green",
      "red",
      "green",
      "green",
    ]);
    // Two evaluations judge one criterion, each on its own line.
    expect(ids('li[data-requirement="AC-01"] > span a', "id")).toEqual([
      "read-33-to-AC-01",
      "read-73-to-AC-01",
    ]);
    expect(text(`${row(81)} [data-token]`)).toBe("Partial");
    expect(one("#read-81-to-REV-002").getAttribute("href")).toBe(
      at(goldens.expire, "/read/review?line=48"),
    );
  });

  it("keeps the whole text of a finding and leads to what later evaluations decided", async () => {
    await read("review");
    const finding = '[data-record-finding="REV-001"]';
    expect(text(`${finding} h4`)).toBe("A confirmation during the sweep loses its seat Major");
    expect(text(`${finding} h5`)).toBe("Reproduction");
    expect(text(`${finding} ol`).trim()).toBe("Confirm while the sweep runs.");
    expect(ids(`${finding} .declaration-links a`, "id")).toEqual([
      "read-REV-001-to-EVAL-002",
      "read-review-REV-001",
    ]);
    expect(one("#read-REV-001-to-EVAL-002").getAttribute("href")).toBe(
      at(goldens.expire, "/read/review?line=79"),
    );
    expect(text('[data-record-finding="REV-002"] h4 code')).toBe("now");
  });
});

describe("the outline of a review", () => {
  it("lists the findings of a review and names its latest complete evaluation", () => {
    const outline = outlineOf(review);
    expect(outline.filter(({ level }) => level === 2)).toEqual([
      { level: 2, line: 16, text: "EVAL-001", items: 0 },
      { level: 2, line: 56, text: "EVAL-002", items: 0, latest: true },
      { level: 2, line: 87, text: "EVAL-003", items: 0 },
    ]);
    const first = outline.filter(({ line }) => line > 16 && line < 56);
    expect(first.filter(({ items }) => items).map(({ text, items }) => [text, items])).toEqual([
      ["3. AC Traceability", 2],
      ["4. Findings", 2],
    ]);
    expect(first.filter(({ level }) => level === 4).map(({ text }) => text)).toEqual([
      "REV-001",
      "REV-002",
    ]);
  });
});

describe("the mounts of the review", () => {
  it("give its markup back as it was", () => {
    const root = document.createElement("div");
    root.innerHTML = `<div class="record">${review.html}</div>`;
    // The space between two blocks draws nothing, and moves with them.
    const markup = () => root.innerHTML.replace(/>\s+</g, "><");
    const before = markup();
    const restore: (() => void)[] = [];
    mountReview(root, review, restore);
    expect(markup()).not.toBe(before);
    for (const release of restore.reverse()) release();
    expect(markup()).toBe(before);
  });
});
