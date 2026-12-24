import { cleanup } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import type { Spec } from "../../api.gen";
import { copy, goldens } from "../../testing/test-goldens";
import { asking, at, drawn, ids, one, openSpec, text } from "../../testing/test-view";
import { mountReview } from "./mount-review";
import { outlineOf } from "./use-current-section";

afterEach(cleanup);

const { review } = goldens.expire.records;

async function read(spec: Spec = goldens.expire) {
  openSpec(at(spec, "/read/review"), spec);
  await drawn();
}

// shown is the text of a part without the hints that stand hidden in its links.
function shown(part: Element): string {
  const copied = part.cloneNode(true) as Element;
  for (const hint of copied.querySelectorAll("[popover]")) hint.remove();
  return copied.textContent.trim();
}

const texts = (selector: string) => [...document.querySelectorAll(selector)].map(shown);
const href = (selector: string) => one(selector).getAttribute("href");
const line = (n: number) => at(goldens.expire, `/read/review?line=${n}`);

describe("the first section of a review in Read", () => {
  it("leads with the verdict, the title and what is not covered", async () => {
    await read();
    expect(texts(".verdict-line")[0]).toBe("Approved2026-12-16 · d4e5f6aEVAL-002");
    expect(text("[data-verdict-title]")).toBe("The sweep keeps a seat that a guest confirms");
    expect(texts("[data-limits] li")).toEqual([
      "One region, with now fixed.",
      "The mobile client was read and not run.EVAL-001",
    ]);
    expect(href("#read-limit-1-to-EVAL-001")).toBe(line(39));
  });

  it.each(["none stated", "nenhum declarado"])(
    "says so when no evaluation states a limit, in the record as %s",
    async (words) => {
      const spec = copy(goldens.expire);
      const { review: record } = spec.records;
      record.evaluations.forEach((evaluation) => (evaluation.limits = []));
      // The record writes that line itself, with the last evaluation behind it.
      record.html = record.html
        .replace(/<li[^>]*><strong>Limit<\/strong> The mobile client[^]*?<\/li>/, "")
        .replace("One region, with <code><span>now</span></code> fixed.", words);
      await read(spec);
      expect(texts("[data-limits] li")).toEqual(["This evaluation states no limit."]);
    },
  );

  it("counts the findings that are open and those that are resolved", async () => {
    const spec = copy(goldens.expire);
    spec.records.review.findings.forEach((finding) => (finding.word = "Resolved"));
    await read(spec);
    expect(text("h3:has(+ [data-findings])")).toBe("Findings2 resolved");
  });

  it("says where each finding stands, and colors only the open one", async () => {
    await read();
    expect(text("h3:has(+ [data-findings])")).toBe("Findings1 open · 1 resolved");
    expect(texts("[data-findings] > li")).toEqual([
      "REV-002Name the clock nowMinorPartialEVAL-002",
      "REV-001A confirmation during the sweep loses its seatMajorResolvedEVAL-002",
    ]);
    const pills = [...document.querySelectorAll('[data-findings] a[id*="-to-REV-"] [data-pill]')];
    expect(pills.map((pill) => pill.className.includes("warning"))).toEqual([true, false]);
    const boxes = [...document.querySelectorAll<HTMLInputElement>("[data-findings] input")];
    expect(boxes.map((box) => [box.ariaLabel, box.checked])).toEqual([
      ["REV-002", false],
      ["REV-001", true],
    ]);
    expect(href("#read-board-to-REV-002")).toBe(line(65));
  });

  it("leads each criterion to the evaluation that checked it", async () => {
    await read();
    expect(href("#read-standing-0-to-EVAL-001")).toBe(line(39));
    // The latest evaluation checked it, so the line names none.
    expect(document.querySelector("#read-standing-1-to-EVAL-002")).toBeNull();
    expect(href("#read-standing-1-to-AC-02")).toBe(
      at(goldens.expire, "/read/requirements?line=37"),
    );
  });

  it("lists the evaluations as rows, and none of it while there is one", async () => {
    await read();
    expect(
      [...document.querySelectorAll("[data-history] tbody tr")].map((row) =>
        [...row.querySelectorAll("td")].map(shown),
      ),
    ).toEqual([
      [
        "EVAL-002 The sweep keeps a seat that a guest confirms",
        "2026-12-16 · d4e5f6a",
        "Approved",
        "1 open",
      ],
      [
        "EVAL-001 A confirmed seat can still be released",
        "Not recorded · c3d4e5f +, uncommitted",
        "Changes requested",
        "2 open",
      ],
    ]);
    cleanup();
    await read(asking());
    expect(document.querySelector("[data-history]")).toBeNull();
    expect(
      [...document.querySelectorAll<HTMLElement>("h3, table")].filter((e) => e.hidden),
    ).toHaveLength(2);
  });
});

describe("an evaluation in Read", () => {
  it("opens with its title, and its verdict takes the place of the fields", async () => {
    await read();
    expect(texts("[data-evaluation] h3")).toEqual(["EVAL-001", "EVAL-002"]);
    expect(text('[data-evaluation="EVAL-001"]')).toContain(
      "A confirmed seat can still be released",
    );
    expect(texts(".verdict-line")).toEqual([
      "Approved2026-12-16 · d4e5f6aEVAL-002",
      "Changes requestedNot recorded · c3d4e5f + uncommitted",
      "Approved2026-12-16 · d4e5f6a",
    ]);
    // The words of the record that the verdict line repeats are gone.
    expect(texts("li strong").filter((word) => /Verdict|Reviewed|Severity/.test(word))).toEqual([]);
    expect(href("#read-review-EVAL-002")).toBe(at(goldens.expire, "/review?rv=EVAL-002"));
  });

  it("starts each result and each decision with what it is about", async () => {
    await read();
    expect(texts('li[data-line="75"]')[0]).toBe(
      "FailedAC-02REV-001A confirmed reservation lost its seat when it was confirmed during the sweep.",
    );
    expect(href("#read-75-to-REV-001")).toBe(line(51));
    expect(texts('li[data-line="100"]')[0]).toMatch(/^CarriedAC-01EVAL-001/);
    expect(href("#read-95-to-REV-002")).toBe(line(65));
    // An open finding is amber wherever a line names it.
    expect(one("#read-95-to-REV-002 [data-pill]").className).toContain("warning");
    expect(one("#read-94-to-REV-001 [data-pill]").className).not.toContain("warning");
  });

  it("keeps the whole text of a finding, and leads to what settled it", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[2]!.outcomes[0]!.findings = ["REV-001"];
    await read(spec);
    const finding = '[data-record-finding="REV-001"]';
    expect(text("#read-finding-REV-001")).toBe("A confirmation during the sweep loses its seat");
    // Markdown joins the bullets of the text and the line that closes the finding.
    expect(texts(`${finding} ul:not([data-entry-lines]) > li`)).toEqual([
      "Confirm while the sweep runs.",
      "Read the seat again.",
    ]);
    const fields = [...document.querySelectorAll(`${finding} [data-entry-lines] > li`)].map(
      (field) => [...field.children].map((part) => part.textContent.trim()),
    );
    expect(fields).toEqual([
      ["Where", "internal/sweep/sweep.go:41"],
      ["Fix", "Hold the row while the sweep decides."],
    ]);
    expect(text(finding).split("Hold the row")).toHaveLength(2);
    expect(ids(`${finding} .declaration-links a`, "id")).toEqual([
      "read-REV-001-to-EVAL-002",
      "read-REV-001-to-EV-003",
      "read-review-REV-001",
    ]);
  });
});

describe("the outline of a review", () => {
  it("counts the findings and the criteria, and names each evaluation", () => {
    expect(
      outlineOf(review).map(({ level, line, text, items }) => [level, line, text, items]),
    ).toEqual([
      [2, 9, "1. Verdict", 0],
      [3, 20, "Findings", 2],
      [3, 25, "Criteria", 2],
      [3, 30, "History", 0],
      [2, 37, "2. Evaluations", 2],
      [3, 39, "EVAL-001: A confirmed seat can still be released", 0],
      [3, 82, "EVAL-002: The sweep keeps a seat that a guest confirms", 0],
    ]);
  });

  it("leaves out the history of a single evaluation", () => {
    const names = outlineOf(asking().records.review).map(({ text }) => text);
    expect(names).not.toContain("History");
    expect(names).toContain("Criteria");
  });
});

describe("the mounts of the review", () => {
  it("give its markup back as it was, with one evaluation or more", () => {
    for (const record of [review, asking().records.review]) {
      const root = document.createElement("div");
      root.innerHTML = `<div class="record">${record.html}</div>`;
      // The space between two blocks draws nothing, and moves with them.
      const markup = () => root.innerHTML.replace(/>\s+</g, "><");
      const before = markup();
      const restore: (() => void)[] = [];
      mountReview(root, record, restore);
      expect(markup()).not.toBe(before);
      for (const release of restore.reverse()) release();
      expect(markup()).toBe(before);
    }
  });
});
