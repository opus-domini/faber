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
    expect(ids('li[data-requirement="M01.TASK01"] .declaration-links a', "id")).toEqual([
      "read-M01.TASK01-to-IMP-01",
      "read-plan-M01.TASK01",
    ]);
    expect(text('li[data-requirement="M01.TASK01"] [data-requirement-body]').trim()).toBe(
      "Add the sweep.",
    );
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
    const { app } = await read("execution?line=35");
    await waitFor(() => expect(document.activeElement).toBe(one('[data-entry="EV-002"]')));
    expect(one("[data-rendered-of] [data-chosen]").dataset.entry).toBe("EV-002");
    act(() => app.router.history.push(at(goldens.expire, "/read/execution?line=19")));
    await waitFor(() =>
      expect(one("[data-rendered-of] [data-chosen]").dataset.requirement).toBe("M01.VAL01"),
    );
  });
});

// The names and the values of a strip of fields.
const fields = (strip: string) =>
  [...document.querySelectorAll(`${strip} dl > div`)].map((field) =>
    [...field.children].map((part) => part.textContent.trim()),
  );

describe("the fields under a title", () => {
  const strip = ".record > [data-facts]";

  it("state who approved a record, when and where, and leave no list behind", async () => {
    await read("requirements");
    expect(fields(strip)).toEqual([
      ["Track", "Standard (compact)"],
      ["Status", "Approved"],
      ["Decided by", "Ana Lima"],
      ["Date", "2026-12-15"],
      ["Source", "Planning notes (https://example.com/notes/15)"],
    ]);
    expect(ids(`${strip} [data-token]`, "data-token")).toEqual(["approved"]);
    expect(ids(`${strip} [data-tone]`, "data-tone")).toEqual(["grey"]);
    expect(one(strip).nextElementSibling?.tagName).toBe("H2");
    // A digest is for Faber alone.
    expect(text(".record")).not.toContain("sha256:");
  });

  it.each([
    ["reopened", "Reopened", "grey"],
    ["proposed", "Amendment proposed", "grey"],
    ["invalid", "Invalid", "red"],
  ])("show an approval that is %s, and what the file says in the title", async (...state) => {
    const [approval, label, tone] = state;
    const spec = copy(goldens.expire);
    spec.records.requirements.approval = approval;
    await read("requirements", spec);
    const { dataset, title, textContent } = one(`${strip} [data-fact="Status"] [data-token]`);
    expect([dataset.token, textContent, dataset.tone]).toEqual([approval, label, tone]);
    expect(title).toBe("Recorded value · approved");
    expect(fields(strip)).toHaveLength(5);
  });

  it("lead to the records that this one follows, at the line of each field", async () => {
    await read("execution?line=5");
    expect(ids(`${strip} a`, "href")).toEqual([
      at(goldens.expire, "/read/plan"),
      at(goldens.expire, "/read/requirements"),
    ]);
    await waitFor(() =>
      expect(one("[data-rendered-of] [data-chosen]").dataset.fact).toBe("Requirements"),
    );
  });

  it("keep the retired IDs written below them in their list", async () => {
    await read("requirements", goldens.rotate);
    expect(fields(strip)).toEqual([
      ["Track", "Standard (compact)"],
      ["Status", "Pending"],
    ]);
    expect(text(".record > [data-facts] + ul").trim()).toBe("Retired: IMP-04");
  });

  it("follow the language of the project and give the Markdown back", async () => {
    const { app } = openSpec(at(goldens.expire, "/read/requirements"), goldens.expire, {
      "/api/project": { name: "teste", language: "pt-BR" },
    });
    await drawn();
    expect(fields(strip).slice(0, 3)).toEqual([
      ["Trilha", "Padrão (compacta)"],
      ["Status", "Aprovado"],
      ["Decisão de", "Ana Lima"],
    ]);
    act(() => app.router.history.push(at(goldens.expire, "/read/requirements?source=1")));
    await waitFor(() => expect(text("[data-source-of]")).toContain("- **Status** approved\n"));
  });

  it("stay as written in a record Faber does not recognize", async () => {
    const spec = copy(goldens.expire);
    spec.records.requirements.state = "unrecognized";
    await read("requirements", spec);
    expect(document.querySelector("[data-facts]")).toBeNull();
    expect(text(".record > h1 + ul")).toContain("Status approved");
  });
});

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

describe("the outline of the work", () => {
  it("lists the milestones of an execution, each with its entries", () => {
    expect(outlineOf(execution).map(({ level, text, items }) => [level, text, items])).toEqual([
      [2, "M01: Release stale seats", 3],
      [2, "M02: Keep confirmed seats", 1],
      [2, "FINAL: Final Validation", 1],
    ]);
  });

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
