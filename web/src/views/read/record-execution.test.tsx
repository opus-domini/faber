import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import type { Spec } from "../../api.gen";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";
import { mountExecution } from "./mount-execution";
import { outlineOf } from "./use-current-section";

afterEach(cleanup);

const { execution, plan, review } = goldens.expire.records;
const items = [...plan.items, ...plan.final];
const item = (id: string) => items.find((item) => item.id === id)!;
const href = (selector: string) => one(selector).getAttribute("href");

async function read(record: string, spec: Spec = goldens.expire) {
  const opened = openSpec(at(spec, `/read/${record}`), spec);
  await drawn();
  return opened;
}

describe("the progress of an execution in Read", () => {
  it("gives each milestone its ID, its marks and the way to what stays open", async () => {
    await read("execution");
    expect(
      [...document.querySelectorAll("table[data-board] tbody tr")].map((row) =>
        [...row.children].slice(0, 2).map((cell) => cell.textContent.trim()),
      ),
    ).toEqual([
      ["M01Release stale seats", "3 of 3"],
      ["M02Keep confirmed seats", "1 of 3"],
      ["FINALFinal Validation", "0 of 2"],
    ]);
    expect(text("table[data-board] tbody tr td:last-child")).toBe("Nothing open");
    expect(
      [...document.querySelectorAll("table[data-board] .text-warning")].map((id) => id.textContent),
    ).toEqual(["M02.VAL01", "M02.CLOSE01", "FINAL01", "FINAL02"]);
    expect(href("#read-board-to-M02\\.VAL01")).toBe(
      at(goldens.expire, `/read/execution?line=${item("M02.VAL01").mark}`),
    );
  });

  it("leads from a run of open items to the first of them", async () => {
    const spec = copy(goldens.expire);
    const record = spec.records.execution;
    record.html = record.html.replace("FINAL01, FINAL02", "FINAL01–FINAL02");
    expect(record.html).toContain("FINAL01–FINAL02");
    await read("execution", spec);
    expect(text('[id="read-board-to-FINAL01–FINAL02"] [data-pill]')).toBe("FINAL01 to FINAL02");
    expect(href('[id="read-board-to-FINAL01–FINAL02"]')).toBe(
      at(spec, `/read/execution?line=${item("FINAL01").mark}`),
    );
  });

  it("lists the limits that stand, each with its item and its entry", async () => {
    await read("execution");
    expect(text("[data-limits] h3")).toBe("Limits");
    expect(text("[data-limits] li > :first-child")).toBe("one time zone.");
    expect(ids("[data-limits] .declaration-links a", "id")).toEqual([
      "read-limit-0-to-M01.VAL01",
      "read-limit-0",
    ]);
    expect(href("#read-limit-0")).toBe(at(goldens.expire, "/read/execution?line=58"));
  });

  it("heads each milestone with its marks and the way to the Plan", async () => {
    await read("execution");
    expect(ids("header[data-milestone]", "data-milestone")).toEqual(["M01", "M02", "FINAL"]);
    expect(text('header[data-milestone="M02"] h3')).toBe("Keep confirmed seats");
    expect(text('header[data-milestone="M02"] .declaration-links')).toBe("1 of 3Plan M02");
    expect(href("#read-plan-final")).toBe(at(goldens.expire, "/plan?m=final"));
  });

  it("gives each item its box, its text without the IDs, and its links beside it", async () => {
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
    expect(text(`${row} [data-requirement-body]`).trim()).toBe("Run TestSweepReleases");
    expect(text(`${row} [data-requirement-body] code`)).toBe("TestSweepReleases");
    expect(ids(`${row} .declaration-links a`, "id")).toEqual([
      "read-M01.VAL01-to-AC-01",
      "read-M01.VAL01-to-EV-003",
    ]);
    expect(ids('li[data-requirement="M01.TASK01"] .declaration-links a', "id")).toEqual([
      "read-M01.TASK01-to-IMP-01",
      "read-M01.TASK01-to-EV-001",
    ]);
    expect(href("#read-M01\\.VAL01-to-EV-003")).toBe(at(goldens.expire, "/read/execution?line=58"));
    // The ID of an item leads to the plan, which declares it.
    expect(href("#read-item-M01\\.VAL01")).toBe(
      at(goldens.expire, `/read/plan?line=${item("M01.VAL01").line}`),
    );
    expect(ids('li[data-requirement="M02.CLOSE01"] .declaration-links a', "id")).toEqual([]);
  });

  it.each([
    ["Reopened", "Reopened"],
    ["Also reopened", "Reopened"],
    ["Failed", "Failed"],
  ])("colors the entry that left an item open: %s", async (outcome, label) => {
    const spec = copy(goldens.expire);
    Object.assign(
      spec.records.plan.items.find(({ id }) => id === "M02.VAL01")!,
      {
        outcome,
        entry: "EV-002",
      },
    );
    await read("execution", spec);
    const row = 'li[data-requirement="M02.VAL01"] .declaration-links';
    expect(text(row)).toContain(`${label}EV-002`);
    expect(ids(`${row} .text-warning`, "data-pill")).toEqual(["sm"]);
    expect(document.querySelector('li[data-requirement="M01.VAL01"] .text-warning')).toBeNull();
  });

  it("opens the criterion an item names in the record that declares it", async () => {
    const { app } = await read("execution");
    fireEvent.click(one("#read-M01\\.VAL01-to-AC-01"));
    await waitFor(() => expect(app.router.state.location.pathname).toContain("/read/requirements"));
    const { criteria } = goldens.expire.records.requirements;
    expect(app.router.state.location.search).toEqual({ line: criteria[0]!.line });
    expect(document.querySelector("dialog[open]")).toBeNull();
  });
});

describe("the evidence of an execution in Read", () => {
  const lines = (entry: string) =>
    [...document.querySelectorAll(`[data-entry="${entry}"] [data-entry-lines] > li`)].map((line) =>
      [...line.children].map((part) => part.textContent.trim()),
    );

  it("heads an entry with its title and writes its lines in two columns", async () => {
    await read("execution");
    expect(ids("[data-entry]", "data-entry")).toEqual(execution.events.map(({ id }) => id));
    const entry = '[data-entry="EV-003"]';
    expect(text(`${entry} h3`)).toBe("EV-003");
    expect(text(`${entry} [data-entry-body] > p`)).toBe(
      "One reading of the clock decides every reservation",
    );
    expect(one(entry).getAttribute("aria-labelledby")).toBe("read-entry-EV-003");
    // What the entry repairs stands beside it, with the links.
    expect(lines("EV-003")).toEqual([
      ["Recorded", "2026-12-15 · c3d4e5f + uncommitted"],
      ["Passed", "M01.VAL01TestSweepReleases passed on CI."],
      ["Passed", "M01.CLOSE01The fast checks passed."],
      ["Limit", "M01.VAL01one time zone."],
    ]);
    expect(document.querySelectorAll(`${entry} [data-same]`)).toHaveLength(1);
    expect(ids(`${entry} .declaration-links a`, "id")).toEqual([
      "read-EV-003-to-EV-002",
      "read-EV-003-to-M01.VAL01",
      "read-EV-003-to-M01.CLOSE01",
      "read-evidence-EV-003",
    ]);
    expect(href("#read-EV-003-to-M01\\.VAL01")).toBe(
      at(goldens.expire, `/read/execution?line=${item("M01.VAL01").mark}`),
    );
    expect(href("#read-evidence-EV-003")).toBe(at(goldens.expire, "/evidence?entry=EV-003"));
  });

  it("keeps what the author wrote as text, and steps back an entry that another repaired", async () => {
    await read("execution");
    expect(lines("EV-002").at(-1)).toEqual([
      "Reopened",
      "M01.VAL01The sweep read the clock twice; see <script>alert(1)</script>.",
    ]);
    expect(document.querySelector(".record script")).toBeNull();
    expect(ids('[data-entry="EV-002"] .declaration-links a', "id")).toEqual([
      "read-EV-002-to-EV-003",
      "read-evidence-EV-002",
    ]);
    expect(text('[data-entry="EV-002"] .declaration-links')).toContain("Repaired by");
    expect(ids("[data-entry]:has([data-past])", "data-entry")).toEqual(["EV-002"]);
  });

  it("links an entry to the findings it names and to the one that corrects it", async () => {
    const spec = copy(goldens.expire);
    const { events } = spec.records.execution;
    events[2]!.outcomes[0]!.findings = ["REV-001", "REV-404"];
    events[4]!.outcomes = [
      { ...events[4]!.outcomes[0]!, word: "Corrects", ids: [], entries: ["EV-004"] },
    ];
    await read("execution", spec);
    // An ID that no record declares leads nowhere.
    expect(ids('[data-entry="EV-003"] .declaration-links a[id*="REV"]', "id")).toEqual([
      "read-EV-003-to-REV-001",
    ]);
    expect(href("#read-EV-003-to-REV-001")).toBe(
      at(spec, `/read/review?line=${review.findings[0]!.line}`),
    );
    expect(text('[data-entry="EV-004"] .declaration-links')).toContain("Corrected byEV-005");
  });

  it("names the correction beside the items that rest on the corrected entry", async () => {
    const spec = copy(goldens.expire);
    const record = spec.records.execution;
    record.events[4]!.outcomes = [
      { ...record.events[4]!.outcomes[0]!, word: "Corrects", ids: [], entries: ["EV-003"] },
    ];
    const proof = '<span data-record-link="#ev-003">EV-003</span></li>';
    const correction = '</span>, corrected in <span data-record-link="#ev-005">EV-005</span></li>';
    expect(record.html).toContain(proof);
    record.html = record.html.replaceAll(proof, proof.replace("</span></li>", correction));
    await read("execution", spec);
    const row = 'li[data-requirement="M01.VAL01"]';
    expect(text(`${row} [data-requirement-body]`).trim()).toBe("Run TestSweepReleases");
    expect(ids(`${row} .declaration-links a`, "id")).toEqual([
      "read-M01.VAL01-to-AC-01",
      "read-M01.VAL01-to-EV-003",
      "read-M01.VAL01-to-EV-005",
    ]);
    expect(text(`${row} .declaration-links`)).toContain("Corrected byEV-005");
  });

  it("translates its words and leaves the text of the record alone", async () => {
    openSpec(at(goldens.expire, "/read/execution"), goldens.expire, {
      "/api/project": { name: "teste", language: "pt-BR" },
    });
    await drawn();
    expect(lines("EV-003").map(([word]) => word)).toEqual([
      "Registrado",
      "Passou",
      "Passou",
      "Limite",
    ]);
    expect(lines("EV-003")[1]![1]).toContain("passed on CI.");
    expect(text("[data-limits] h3")).toBe("Limites");
    expect(text("table[data-board] tbody tr td:last-child")).toBe("Nada em aberto");
  });

  it("chooses the whole entry of a line, and the block of a line inside it", async () => {
    const { app } = await read("execution?line=51");
    await waitFor(() => expect(document.activeElement).toBe(one('[data-entry="EV-002"]')));
    expect(one("[data-rendered-of] [data-chosen]").dataset.entry).toBe("EV-002");
    act(() => app.router.history.push(at(goldens.expire, "/read/execution?line=27")));
    await waitFor(() =>
      expect(one("[data-rendered-of] [data-chosen]").dataset.requirement).toBe("M01.VAL01"),
    );
  });
});

describe("the outline of an execution", () => {
  it("lists the milestones with their marks, and counts the entries", () => {
    expect(
      outlineOf(execution).map(({ level, text, items, marks }) => [level, text, marks ?? items]),
    ).toEqual([
      [2, "1. Progress", { marked: 4, total: 8 }],
      [3, "M01: Release stale seats", { marked: 3, total: 3 }],
      [3, "M02: Keep confirmed seats", { marked: 1, total: 3 }],
      [3, "FINAL: Final Validation", { marked: 0, total: 2 }],
      [2, "2. Evidence", 5],
    ]);
  });
});

describe("the mounts of the execution", () => {
  it("give its markup back as it was", () => {
    const root = document.createElement("div");
    root.innerHTML = `<div class="record">${execution.html}</div>`;
    // The space between two blocks draws nothing, and moves with them.
    const markup = () => root.innerHTML.replace(/>\s+</g, "><");
    const before = markup();
    const restore: (() => void)[] = [];
    mountExecution(root, execution, items, restore);
    expect(markup()).not.toBe(before);
    for (const release of restore.reverse()) release();
    expect(markup()).toBe(before);
  });
});
