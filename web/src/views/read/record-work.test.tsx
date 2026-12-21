import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import type { Spec } from "../../api.gen";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";
import { mountWork } from "./mount-work";
import { outlineOf } from "./use-current-section";

afterEach(cleanup);

const { execution, plan, review } = goldens.expire.records;
const items = [...plan.items, ...plan.final];
const item = (id: string) => items.find((item) => item.id === id)!;

async function read(record: string, spec: Spec = goldens.expire) {
  const opened = openSpec(at(spec, `/read/${record}`), spec);
  await drawn();
  return opened;
}

describe("the execution in Read", () => {
  it("gives each item its box, its text without the IDs and the links its line holds", async () => {
    await read("execution");
    expect(ids("li[data-requirement]", "data-requirement")).toEqual(items.map(({ id }) => id));
    for (const { id, checked } of items) {
      const box = one(`li[data-requirement="${id}"] input[type="checkbox"]`) as HTMLInputElement;
      expect([box.checked, box.disabled, box.getAttribute("aria-label")]).toEqual([
        checked,
        true,
        id,
      ]);
    }
    const row = 'li[data-requirement="M01.VAL01"]';
    expect(text(`${row} [data-requirement-body]`).trim()).toBe("Run TestSweepReleases.");
    expect(text(`${row} [data-requirement-body] code`)).toBe("TestSweepReleases");
    expect(ids(`${row} .declaration-links a`, "id")).toEqual([
      "read-M01.VAL01-to-AC-01",
      "read-plan-M01.VAL01",
    ]);
    expect(one("#read-plan-M01\\.VAL01").getAttribute("href")).toBe(
      at(goldens.expire, "/plan?m=M01&item=M01.VAL01"),
    );
    expect(one("#read-plan-FINAL01").getAttribute("href")).toBe(
      at(goldens.expire, "/plan?m=final&item=FINAL01"),
    );
  });

  it("opens the criterion an item names in the record that declares it", async () => {
    const { app } = await read("execution");
    fireEvent.click(one("#read-M01\\.VAL01-to-AC-01"));
    await waitFor(() => expect(app.router.state.location.pathname).toContain("/read/requirements"));
    const { criteria } = goldens.expire.records.requirements;
    expect(app.router.state.location.search).toEqual({ line: criteria[0]!.line });
    expect(document.querySelector("dialog[open]")).toBeNull();
  });

  it("heads an entry with its action and its items, over the text as written", async () => {
    await read("execution");
    expect(ids("[data-entry]", "data-entry")).toEqual(execution.events.map(({ id }) => id));
    const entry = '[data-entry="EV-002"]';
    expect(text(`${entry} h4`)).toBe("EV-002");
    expect(text(`${entry} header [data-token]`)).toBe("Reopened");
    expect(one(`${entry} header [data-token]`).dataset.tone).toBeUndefined();
    expect(one("#read-EV-002-to-M01\\.VAL01").getAttribute("href")).toBe(
      at(goldens.expire, `/read/execution?line=${item("M01.VAL01").mark}`),
    );
    expect(one("#read-evidence-EV-002").getAttribute("href")).toBe(
      at(goldens.expire, "/evidence?entry=EV-002"),
    );
    // The action stands once, and what the author wrote stays text.
    expect(document.querySelectorAll(`${entry} strong`)).toHaveLength(0);
    expect(text(`${entry} [data-card] > p:last-child`)).toBe(
      "The sweep read the clock twice; see <script>alert(1)</script>",
    );
    expect(document.querySelector(`${entry} script`)).toBeNull();
    expect(ids('[data-entry="EV-005"] header a', "id")).toEqual(["read-evidence-EV-005"]);
  });

  it("links an entry to the findings it names and to the entry it corrects", async () => {
    const spec = copy(goldens.expire);
    const record = spec.records.execution;
    const event = record.events[2]!;
    event.action = "Corrected";
    event.corrects = "EV-002";
    event.ids = [];
    event.findings = ["REV-001", "REV-404"];
    const at3 = record.html.indexOf(">EV-003</h4>");
    record.html =
      record.html.slice(0, at3) +
      record.html
        .slice(at3)
        .replace("</em></p>", '</em></p>\n<p data-line="46"><strong>Findings</strong> REV-001</p>');
    await read("execution", spec);
    expect(ids('[data-entry="EV-003"] [data-card] a', "id")).toEqual([
      "read-EV-003-to-EV-002",
      "read-evidence-EV-003",
      "read-EV-003-to-REV-001",
    ]);
    expect(one("#read-EV-003-to-REV-001").getAttribute("href")).toBe(
      at(spec, `/read/review?line=${review.findings[0]!.line}`),
    );
    expect(text('[data-entry="EV-003"] p strong')).toBe("Findings");
  });

  it("chooses the whole entry of a line, and the block of a line inside it", async () => {
    const { app } = await read("execution?line=33");
    await waitFor(() => expect(document.activeElement).toBe(one('[data-entry="EV-002"]')));
    expect(one("[data-rendered-of] [data-chosen]").dataset.entry).toBe("EV-002");
    act(() => app.router.history.push(at(goldens.expire, "/read/execution?line=17")));
    await waitFor(() =>
      expect(one("[data-rendered-of] [data-chosen]").dataset.requirement).toBe("M01.VAL01"),
    );
  });
});

describe("the review in Read", () => {
  it("states the facts of each evaluation without a color of their own", async () => {
    await read("review");
    expect(ids("[data-evaluation]", "data-evaluation")).toEqual([
      "EVAL-001",
      "EVAL-002",
      "EVAL-003",
    ]);
    const card = '[data-evaluation="EVAL-002"] [data-card]';
    expect([...document.querySelectorAll(`${card} dd`)].map((dd) => dd.textContent)).toEqual([
      "2026-12-16",
      "CI",
      "d4e5f6a",
      "Approved",
    ]);
    expect(document.querySelectorAll(`${card} [data-tone], table [data-tone]`)).toHaveLength(0);
    expect(ids("table [data-token]", "data-token")).toEqual([
      "PENDING",
      "APPROVED",
      "CHANGES_REQUESTED",
    ]);
    expect(one("#read-review-EVAL-002").getAttribute("href")).toBe(
      at(goldens.expire, "/review?rv=EVAL-002"),
    );
  });

  it("starts each result with its criterion, and only a result has a color", async () => {
    await read("review");
    const row = (line: number) => `li[data-line="${line}"]`;
    expect(text(`${row(36)} [data-requirement-body]`).trim()).toBe(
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
      "read-34-to-AC-01",
      "read-74-to-AC-01",
    ]);
    expect(text(`${row(82)} [data-token]`)).toBe("Partial");
    expect(one("#read-82-to-REV-002").getAttribute("href")).toBe(
      at(goldens.expire, "/read/review?line=49"),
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
      at(goldens.expire, "/read/review?line=80"),
    );
    expect(text('[data-record-finding="REV-002"] h4 code')).toBe("now");
  });
});

describe("the outline of the work", () => {
  it("lists the milestones of an execution, each with its entries", () => {
    expect(outlineOf(execution).map(({ level, text, items }) => [level, text, items])).toEqual([
      [2, "M01: Release stale seats", 3],
      [2, "M02: Keep confirmed seats", 1],
      [2, "FINAL: Final Integrated Validation", 1],
    ]);
  });

  it("lists the findings of a review and names its latest complete evaluation", () => {
    const outline = outlineOf(review);
    expect(outline.filter(({ level }) => level === 2)).toEqual([
      { level: 2, line: 17, text: "EVAL-001", items: 0 },
      { level: 2, line: 57, text: "EVAL-002", items: 0, latest: true },
      { level: 2, line: 88, text: "EVAL-003", items: 0 },
    ]);
    const first = outline.filter(({ line }) => line > 17 && line < 57);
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

describe("the mounts of the work", () => {
  it.each([
    ["execution", execution, items],
    ["review", review, []],
  ] as const)("give the markup of the %s back as it was", (_, record, marked) => {
    const root = document.createElement("div");
    root.innerHTML = `<div class="record">${record.html}</div>`;
    // The space between two blocks draws nothing, and moves with them.
    const markup = () => root.innerHTML.replace(/>\s+</g, "><");
    const before = markup();
    const restore: (() => void)[] = [];
    mountWork(root, record, [...marked], restore);
    expect(markup()).not.toBe(before);
    for (const release of restore.reverse()) release();
    expect(markup()).toBe(before);
  });
});
