import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, beforeAll, describe, expect, it, vi } from "vite-plus/test";
import type { Spec } from "../../api.gen";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

// jsdom draws a popover as any other element and has no way to close it.
beforeAll(() => {
  HTMLElement.prototype.hidePopover = vi.fn();
});

const all = (selector: string) => [...document.querySelectorAll<HTMLElement>(selector)];
const rows = () => ids("[data-log] [data-entry]", "data-entry");
const row = (line: number) => `[data-log] [data-entry="${line}"]`;
const counts = (by: string) =>
  all(`[id^="evidence-${by}"][data-${by}]`).map((choice) => choice.textContent.trim());
const steps = () => ids("[data-entry-detail] [data-step]", "data-step");
// The rows of a part, each with its ID, its title and its end.
const listed = (step: string) =>
  all(`[data-step=${step}] li`).map((item) => [...item.children].map((cell) => cell.textContent));

async function open(rest: string, spec: Spec = goldens.expire) {
  const { app } = openSpec(at(spec, `/evidence${rest}`), spec);
  await drawn();
  return app;
}

describe("the log of the Evidence", () => {
  it("counts the entries of each choice, observations included", async () => {
    await open("");
    expect(counts("action")).toEqual([
      "All 5",
      "Done 2",
      "Passed 2",
      "Reopened 1",
      "Observed 1",
      "Limit 1",
    ]);
    expect(counts("group")).toEqual([
      "All milestones5",
      "M01Release stale seats3",
      "M02Keep confirmed seats1",
      "Final checks1",
    ]);
    // No entry names a finding, so nothing tells the entries apart by it.
    expect(counts("links")).toEqual([]);
    expect(rows()).toEqual(["80", "73", "58", "51", "43"]);
    expect(ids("[data-day]", "data-day")).toEqual(["2026-12-15"]);
  });

  it("says in each row what the entry did and what is left of it", async () => {
    await open("?order=oldest");
    const said = (line: number) =>
      [...one(`${row(line)} [data-about]`).children].map((part) => part.textContent);
    expect([43, 51, 58, 73, 80].map(said)).toEqual([
      ["Done · Passed", "Proves 1 of 2"],
      ["Reopened", "Repaired by EV-003"],
      ["Passed · Limit"],
      ["Done"],
      ["Observed"],
    ]);
    expect(text(`${row(51)} [data-written]`)).toBe(
      "A reservation expires twice when the clock is read twice",
    );
    expect(all("[data-log] [data-past]").map((each) => each.dataset.entry)).toEqual(["51"]);
  });

  it("colors the word of a reopening until another entry gives the mark back", async () => {
    const amber = () => all(`${row(51)} .text-warning`).map((each) => each.textContent);
    await open("");
    // The icon alone, without a word.
    expect(amber()).toEqual([""]);
    cleanup();
    const spec = copy(goldens.expire);
    const { execution, plan } = spec.records;
    execution.events.splice(2, 1);
    Object.assign(
      plan.items.find(({ id }) => id === "M01.VAL01")!,
      {
        checked: false,
        outcome: "Reopened",
        entry: "EV-002",
      },
    );
    await open("?entry=EV-002", spec);
    expect(amber()).toEqual(["Reopened", ""]);
    expect(text("[data-entry-detail] [data-standing]")).toBe("ReopenedNot repaired yet");
  });

  it("leaves out of the rows the word that the chosen tab says", async () => {
    await open("?action=Reopened");
    expect(all("[data-log] [data-entry-words]")).toEqual([]);
    expect(text(`${row(51)} [data-left]`)).toBe("Repaired by EV-003");
    cleanup();
    // An entry that writes another word too keeps its words, and so do the others.
    await open("?action=Done");
    expect(all("[data-log] [data-entry-words]").map((each) => each.textContent)).toEqual([
      "Done",
      "Done · Passed",
    ]);
    cleanup();
    // The head names a milestone, which says no word.
    await open("?group=M02");
    expect(all("[data-log] [data-entry-words]").map((each) => each.textContent)).toEqual(["Done"]);
  });

  it("says how much of a reopening still waits, in its row, its head and its items", async () => {
    const spec = copy(goldens.expire);
    const { execution, plan } = spec.records;
    const [, reopening, repair] = execution.events;
    reopening!.outcomes[0]!.ids = ["M01.VAL01", "M02.VAL01"];
    repair!.outcomes = repair!.outcomes.slice(0, 1);
    Object.assign(
      plan.items.find(({ id }) => id === "M02.VAL01")!,
      {
        checked: false,
        outcome: "Reopened",
        entry: "EV-002",
      },
    );
    await open("?action=Reopened&entry=EV-002", spec);
    expect(text(`${row(51)} [data-about]`)).toBe("Reopened1 of 2 not repaired yet");
    expect(text("[data-entry-detail] [data-standing]")).toBe("Reopened1 of 2 not repaired yet");
    expect(listed("items")).toEqual([
      ["M01", "Release stale seats"],
      ["M01.VAL01", "Run TestSweepReleases", "Repaired by EV-003"],
      ["M02", "Keep confirmed seats"],
      ["M02.VAL01", "Run TestSweepKeepsConfirmed", "Not repaired yet"],
    ]);
  });

  it("names for each item the entry that repaired it when several did", async () => {
    const spec = copy(goldens.expire);
    const { events } = spec.records.execution;
    events[1]!.outcomes[0]!.ids = ["M01.VAL01", "M02.TASK01"];
    events[3]!.repairs = ["EV-002"];
    await open("?entry=EV-002", spec);
    expect(text(`${row(51)} [data-left]`)).toBe("Repaired by EV-003 +1");
    expect(listed("items").flatMap((cells) => cells.slice(2))).toEqual([
      "Repaired by EV-003",
      "Repaired by EV-004",
    ]);
  });

  it("says that an item which failed again still waits", async () => {
    const spec = copy(goldens.expire);
    const { execution, plan } = spec.records;
    const [, reopening, repair, , last] = execution.events;
    reopening!.outcomes[0]!.ids = ["M01.VAL01", "M01.CLOSE01"];
    repair!.outcomes = [{ ...repair!.outcomes[0]!, ids: ["M01.VAL01"] }];
    last!.outcomes = [{ ...last!.outcomes[0]!, word: "Failed", ids: ["M01.CLOSE01"] }];
    Object.assign(
      plan.items.find(({ id }) => id === "M01.CLOSE01")!,
      {
        checked: false,
        outcome: "Failed",
        entry: "EV-005",
      },
    );
    await open("?entry=EV-002", spec);
    expect(text(`${row(51)} [data-left]`)).toBe("1 of 2 not repaired yet");
    expect(one(row(51)).hasAttribute("data-past")).toBe(false);
    expect(listed("items").flatMap((cells) => cells.slice(2))).toEqual([
      "Repaired by EV-003",
      "Not repaired yet",
    ]);
    cleanup();
    // The entry that saw it fail says what failed.
    await open("?entry=EV-005", spec);
    expect(all("[data-step] h4").map((each) => each.textContent)).toContain("What failed");
    expect(text("[data-entry-detail] [data-standing]")).toBe("FailedNot repaired yet");
  });

  it("says only that nothing is recorded in a record without an entry", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events = [];
    await open("", spec);
    expect(text("[data-panel=evidence-log]")).toBe("EvidenceNo evidence entry yet.");
  });

  it("names the entry that took the place of another one", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[2]!.repairs = [];
    await open("?entry=EV-002", spec);
    expect(text(`${row(51)} [data-left]`)).toBe("Superseded by EV-003");
    expect(text("[data-entry-detail] header dl")).toBe(
      "Superseded byEV-003One reading of the clock decides every reservation",
    );
  });

  it("shows the newest entry first, or the order of the record when asked", async () => {
    const app = await open("");
    expect(one("[data-entry-detail]").dataset.entryDetail).toBe("80");
    expect(text("#evidence-order")).toBe("Order: Newest first");
    const order = one("#evidence-order");
    fireEvent.click(order);
    await waitFor(() => expect(rows()).toEqual(["43", "51", "58", "73", "80"]));
    expect(app.router.state.location.search).toEqual({ order: "oldest" });
    expect(one("[data-entry-detail]").dataset.entryDetail).toBe("43");
    expect(text("#evidence-order")).toBe("Order: Oldest first");
    // The same element, so the focus stays on it.
    expect(one("#evidence-order")).toBe(order);
    expect(one("#evidence-order").hasAttribute("aria-current")).toBe(false);
    // A link of the detail keeps the order that the reader chose.
    expect(one("#entry-later-EV-001-EV-002").getAttribute("href")).toContain("order=oldest");
    fireEvent.click(one("#evidence-order"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({}));
  });

  it("splits the rows where the day changes", async () => {
    const spec = copy(goldens.expire);
    const { events } = spec.records.execution;
    events[0]!.date = "2026-12-14";
    events[4]!.date = "unrecorded";
    await open("", spec);
    expect(all("[data-day]").map((day) => day.textContent)).toEqual([
      "Not recorded",
      "2026-12-15",
      "2026-12-14",
    ]);
    expect(all("#evidence-order")).toHaveLength(1);
  });

  it("shows the entries of the item the address asks about, and leads back to every one", async () => {
    const app = await open("?item=M01.VAL01");
    expect(rows()).toEqual(["58", "51", "43"]);
    expect(text("[data-item-filter]")).toBe("M01.VAL01Run TestSweepReleases");
    expect(text("[data-log-count]")).toBe("3 of 5 evidence entries");
    expect(counts("action")).toEqual([
      "All 3",
      "Done 1",
      "Passed 2",
      "Reopened 1",
      "Observed 0",
      "Limit 1",
    ]);
    fireEvent.click(one("#evidence-item-clear"));
    await waitFor(() => expect(rows()).toHaveLength(5));
    expect(app.router.state.location.search).toEqual({});
    expect(document.querySelector("[data-narrowed]")).toBeNull();
  });

  it("keeps the intersection of two choices, and clearing both restores every entry", async () => {
    await open("");
    fireEvent.click(one('[data-action="Reopened"]'));
    await waitFor(() => expect(rows()).toEqual(["51"]));
    expect(counts("group")).toEqual([
      "All milestones1",
      "M01Release stale seats1",
      "M02Keep confirmed seats0",
      "Final checks0",
    ]);
    // A choice with no entry leads nowhere.
    expect(one('[data-group="M02"]').matches("a")).toBe(false);
    cleanup();
    const narrowed = await open("?action=Reopened&group=M02");
    expect(text("[data-none]")).toBe("No entry holds these choices.");
    expect(text("[data-narrowed]")).toBe(
      "Keep confirmed seats0 of 5 evidence entriesShow every entry",
    );
    fireEvent.click(one("#evidence-every"));
    await waitFor(() => expect(rows()).toHaveLength(5));
    expect(narrowed.router.state.location.search).toEqual({});
  });

  it("narrows the log to a milestone from its menu", async () => {
    const app = await open("");
    expect(text("#evidence-milestone")).toBe("All milestones");
    fireEvent.click(one('[data-group="M01"]'));
    await waitFor(() => expect(rows()).toEqual(["58", "51", "43"]));
    expect(app.router.state.location.search).toEqual({ group: "M01" });
    expect(text("#evidence-milestone")).toBe("Milestone: M01");
    expect(text("[data-narrowed] [data-written]")).toBe("Release stale seats");
    // The milestone of every row is the chosen one.
    expect(text(row(58))).not.toContain("M01");
  });

  it("opens a long menu whole again after it was filtered", async () => {
    const spec = copy(goldens.expire);
    const [milestone] = spec.records.plan.milestones;
    const many = Array.from({ length: 12 }, (_, i) => `M${String(i + 1).padStart(2, "0")}`);
    spec.records.plan.milestones = many.map((id) => ({ ...milestone!, id }));
    spec.records.execution.events[4]!.outcomes[0]!.ids = many;
    await open("", spec);
    const field = one("#evidence-milestones input") as HTMLInputElement;
    fireEvent.change(field, { target: { value: "M1" } });
    expect(ids("#evidence-milestones [data-group]", "data-group")).toEqual(["M10", "M11", "M12"]);
    fireEvent(
      one("#evidence-milestones"),
      Object.assign(new Event("toggle"), { newState: "closed" }),
    );
    await waitFor(() => expect(field.value).toBe(""));
    expect(all("#evidence-milestones [data-group]")).toHaveLength(13);
  });

  it("narrows the log to the entries that name a finding, and back", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[2]!.outcomes[0]!.findings = ["REV-001"];
    const app = await open("", spec);
    expect(counts("links")).toEqual(["With findings1"]);
    fireEvent.click(one("#evidence-links"));
    await waitFor(() => expect(rows()).toEqual(["58"]));
    expect(app.router.state.location.search).toEqual({ links: "finding" });
    fireEvent.click(one("#evidence-links"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({}));
  });

  it("keeps the chosen entry under a choice that keeps it, and opens the latest one kept otherwise", async () => {
    const app = await open("?entry=EV-002");
    // EV-002 reopens a validation of M01, and passes nothing.
    expect(one('[data-group="M01"]').getAttribute("href")).toContain("entry=EV-002");
    expect(one('[data-action="Passed"]').getAttribute("href")).not.toContain("entry=");
    fireEvent.click(one('[data-action="Passed"]'));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ action: "Passed" }));
    expect(one("[data-entry-detail]").dataset.entryDetail).toBe("58");
    // An earlier entry the filter leaves out leads to the whole log.
    expect(one("#entry-earlier-EV-003-EV-001").getAttribute("href")).toBe(
      at(goldens.expire, "/evidence?entry=EV-001"),
    );
  });

  it("says once for the whole log what every entry did, and keeps a choice of the address", async () => {
    const plain = copy(goldens.expire);
    for (const event of plain.records.execution.events) {
      event.outcomes = [{ ...event.outcomes[0]!, word: "Archived", ids: ["M01.VAL01"] }];
    }
    await open("", plain);
    expect(counts("action")).toEqual([]);
    expect(document.querySelector("[data-log-filters]")).toBeNull();
    expect(text("[data-panel=evidence-log] > p")).toBe("5 evidence entriesArchived");
    expect(all("[data-log] [data-entry-words]")).toEqual([]);
    cleanup();
    await open("?group=M01", plain);
    expect(counts("group")).toEqual(["All milestones5", "M01Release stale seats5"]);
  });

  it("explains an entry outside the filters and shows only matching evidence", async () => {
    await open("?action=Reopened&entry=EV-001");
    expect(document.body.textContent).toContain("Entry EV-001 is outside the selected filters.");
    // The choice that shows it again opens it.
    expect(one("#evidence-action-all").getAttribute("href")).toContain("entry=EV-001");
    expect(text("#evidence-entry")).toBe(
      "A reservation expires twice when the clock is read twice",
    );
  });

  it("names what an address asks for and the record does not have", async () => {
    await open("?group=M99");
    expect(document.body.textContent).toContain("No milestone M99 in this plan.");
    cleanup();
    await open("?item=M01.VAL99");
    expect(document.body.textContent).toContain("No item M01.VAL99 in this plan.");
    cleanup();
    await open("?action=Nope");
    expect(text("[data-narrowed]")).toBe("0 of 5 evidence entriesShow every entry");
    cleanup();
    // A value that no choice has does not narrow the list, and no link keeps it.
    await open("?links=nope&order=nope&entry=EV-003");
    expect(all("main a[href*=nope]")).toEqual([]);
    expect(rows()).toHaveLength(5);
    expect(one("[data-log] [data-entry]").getAttribute("href")).not.toContain("links=");
  });

  it("keeps the entry, the order and the other choices when it clears one", async () => {
    await open("?item=M01.VAL01&action=Passed&order=oldest&entry=EV-003");
    const kept = (selector: string) =>
      Object.fromEntries(new URL(one(selector).getAttribute("href")!, "http://x").searchParams);
    expect(kept("#evidence-item-clear")).toEqual({
      action: "Passed",
      order: "oldest",
      entry: "EV-003",
    });
    expect(kept("#evidence-every")).toEqual({ order: "oldest", entry: "EV-003" });
  });

  it("translates the words and keeps the values of the filter", async () => {
    const pt = { "/api/project": { name: "reservas", language: "pt-BR" } };
    const { app } = openSpec(at(goldens.expire, "/evidence?entry=EV-001"), goldens.expire, pt);
    await drawn();
    expect(text("[data-entry-detail] [data-standing]")).toBe(
      "Feito · PassouAinda prova 1 de 2 itens",
    );
    expect(text('[data-action="Reopened"]')).toBe("Reaberto 1");
    fireEvent.click(one('[data-action="Reopened"]'));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ action: "Reopened" }));
    expect(text("[data-step=text] h4")).toBe("Por que reabriu");
  });
});

describe("an entry of the Evidence", () => {
  it("opens whole beside the list: what is left of it, its items, its text and the entries around it", async () => {
    await open("?entry=EV-003");
    expect(one(row(58)).hasAttribute("data-chosen")).toBe(true);
    expect(text("#evidence-entry")).toBe("One reading of the clock decides every reservation");
    expect(text("[data-standing]")).toBe("Passed · LimitProves its 2 items now");
    expect(steps()).toEqual(["items", "text", "earlier"]);
    expect(text("[data-step=items] h4")).toBe("Items it marked");
    expect(one("#evidence-EV-003-M01").getAttribute("href")).toBe(
      at(goldens.expire, "/plan?m=M01"),
    );
    // One word for both items goes without saying.
    expect(listed("items")).toEqual([
      ["M01.VAL01", "Run TestSweepReleases"],
      ["M01.CLOSE01", "Run the fast checks"],
    ]);
    expect(one('[id="evidence-EV-003-M01.VAL01"]').getAttribute("href")).toBe(
      at(goldens.expire, "/plan?m=M01&item=M01.VAL01"),
    );
    expect(text("[data-step=text] h4")).toBe("How it was checked");
    // Three lines have a text, so each says what it is about.
    expect(all("[data-said]").map((line) => line.textContent)).toEqual([
      "PassedM01.VAL01TestSweepReleases passed on CI.",
      "PassedM01.CLOSE01The fast checks passed.",
      "LimitM01.VAL01one time zone.",
    ]);
    expect(all("[data-entry-text] li")).toHaveLength(2);
    // The head names the entry it repairs, so the list of the earlier ones does not.
    expect(text("[data-entry-detail] header dl")).toBe(
      "RepairsEV-002A reservation expires twice when the clock is read twice",
    );
    expect(listed("earlier")).toEqual([
      ["EV-001", "The sweep releases a seat that nobody confirmed", "Done · Passed"],
    ]);
  });

  it("says which of its items rest on another entry now", async () => {
    const app = await open("?entry=EV-001");
    expect(text("[data-standing]")).toBe("Done · PassedProves 1 of 2 items now");
    expect(listed("items")).toEqual([
      ["M01.TASK01", "Add the sweep", "Done"],
      ["M01.VAL01", "Run TestSweepReleases", "now EV-003"],
    ]);
    expect(listed("later").map(([id]) => id)).toEqual(["EV-002", "EV-003"]);
    fireEvent.click(one('[id="evidence-EV-001-M01.VAL01-now"]'));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ entry: "EV-003" }));
  });

  it("leads from a reopening to the entry that repaired it, which its parts do not repeat", async () => {
    const app = await open("?entry=EV-002");
    expect(text("[data-step=items] h4")).toBe("Items it reopened");
    expect(text("[data-step=text] h4")).toBe("Why it was reopened");
    expect(steps()).toEqual(["items", "text", "earlier"]);
    fireEvent.click(one("#evidence-repaired-EV-002-EV-003"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ entry: "EV-003" }));
  });

  it("links a finding to the evaluation that raised it, even after resolution", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[2]!.outcomes[0]!.findings = ["REV-001"];
    await open("?entry=EV-003", spec);
    const link = one('[data-finding="REV-001"] a');
    expect(link.textContent).toBe("REV-001");
    expect(link.getAttribute("href")).toContain("rv=EVAL-001");
    expect(link.getAttribute("href")).toContain("finding=REV-001");
    // A finding is no way of checking, so it has a part of its own.
    expect(steps()).toEqual(["items", "findings", "text", "earlier"]);
    cleanup();
    spec.records.execution.events[1]!.outcomes[0]!.findings = ["REV-001"];
    await open("?entry=EV-002", spec);
    expect(steps()).toEqual(["items", "text", "earlier"]);
    expect(one("[data-step=text]").contains(one("[data-finding]"))).toBe(true);
  });

  it("keeps the word of an item that it only observed", async () => {
    const spec = copy(goldens.expire);
    const { events } = spec.records.execution;
    const [line] = events[4]!.outcomes;
    events[4]!.outcomes = [
      { ...line!, word: "Done", ids: ["FINAL02"], line: 86 },
      { ...line!, ids: ["M01.VAL01", "M02.VAL01"] },
    ];
    Object.assign(spec.records.plan.final[1]!, { checked: true, outcome: "Done", entry: "EV-005" });
    await open("?entry=EV-005", spec);
    expect(listed("items").filter((cells) => cells.length === 3)).toEqual([
      ["M01.VAL01", "Run TestSweepReleases", "Observed"],
      ["M02.VAL01", "Run TestSweepKeepsConfirmed", "Observed"],
      ["FINAL02", "Recheck documentation and outstanding work for this phase", "Done"],
    ]);
    expect(all("[data-step=items] [data-item][data-past]")).toEqual([]);
  });

  it("names the entry whose limit it lifts", async () => {
    const spec = copy(goldens.expire);
    const { events } = spec.records.execution;
    const [line] = events[4]!.outcomes;
    events[4]!.outcomes = [{ ...line!, word: "Lifted", ids: ["M01.VAL01"], entries: ["EV-003"] }];
    await open("?entry=EV-005", spec);
    expect(text("[data-said=Lifted] p")).toBe("Limit liftedEV-003M01.VAL01");
    expect(one("[data-said=Lifted] a").getAttribute("href")).toBe(
      at(spec, "/evidence?entry=EV-003"),
    );
  });

  it("does not claim that an archived entry proves its items", async () => {
    const spec = copy(goldens.expire);
    for (const line of spec.records.execution.events[0]!.outcomes) line.word = "Archived";
    await open("?entry=EV-001", spec);
    expect(document.querySelector(`${row(43)} [data-left]`)).toBeNull();
    expect(text("[data-entry-detail] [data-standing]")).toBe(
      "ArchivedHistorical record without an individual verification result.",
    );
    cleanup();
    // Beside a result of its own, the entry is no such record.
    spec.records.execution.events[0]!.outcomes[1]!.word = "Passed";
    await open("?entry=EV-001", spec);
    expect(text("[data-entry-detail] [data-standing]")).not.toContain("Historical record");
  });

  it("tells apart the links of an entry that corrects and repairs the same one", async () => {
    const spec = copy(goldens.expire);
    const repair = spec.records.execution.events[2]!;
    repair.outcomes.push({
      ...repair.outcomes[0]!,
      word: "Corrects",
      ids: [],
      entries: ["EV-002"],
    });
    await open("?entry=EV-003", spec);
    expect(ids("[data-entry-detail] header dl a", "id")).toEqual([
      "evidence-corrects-EV-003-EV-002",
      "evidence-repairs-EV-003-EV-002",
    ]);
  });

  it("puts the milestone of an observation beside its text, and several in rows", async () => {
    await open("?entry=EV-005");
    expect(steps()).toEqual(["text"]);
    expect(text("[data-step=text]")).toContain("What was observedFinal checks");
    // The final checks as a whole have a page of their own in the Plan.
    expect(one("#evidence-EV-005-FINAL").getAttribute("href")).toBe(
      at(goldens.expire, "/plan?m=final"),
    );
    cleanup();
    const spec = copy(goldens.expire);
    spec.records.execution.events[4]!.outcomes[0]!.ids = ["M01", "M02"];
    await open("?entry=EV-005", spec);
    expect(listed("items")).toEqual([
      ["M01", "Release stale seats"],
      ["M02", "Keep confirmed seats"],
    ]);
    expect(all("[data-step=items] li a").map((link) => link.getAttribute("href"))).toEqual([
      at(spec, "/plan?m=M01"),
      at(spec, "/plan?m=M02"),
    ]);
  });

  it("keeps the first items of a long entry, and the others on request", async () => {
    const spec = copy(goldens.expire);
    const { execution, plan } = spec.records;
    const many = Array.from({ length: 12 }, (_, i) => `M02.TASK${String(i + 1).padStart(2, "0")}`);
    const [task] = plan.items.filter(({ id }) => id === "M02.TASK01");
    plan.items = many.map((id) => ({ ...task!, id }));
    execution.events[3]!.outcomes[0]!.ids = many;
    await open("?entry=EV-004", spec);
    expect(listed("items")).toHaveLength(8);
    const toggle = one("#evidence-EV-004-items-toggle");
    expect(toggle.textContent).toBe("Show 4 more");
    fireEvent.click(toggle);
    expect(listed("items")).toHaveLength(12);
    expect(toggle.textContent).toBe("Show fewer");
    // The rows push the button down, so the focus goes to the first new one.
    expect(document.activeElement).toBe(one("#evidence-EV-004-M02\\.TASK09"));
    // The next entry starts afresh.
    fireEvent.click(one("#evidence-next"));
    await waitFor(() => expect(text("[data-entry-detail] [data-pill]")).toBe("EV-003"));
    fireEvent.click(one("#evidence-previous"));
    await waitFor(() => expect(text("[data-entry-detail] [data-pill]")).toBe("EV-004"));
    expect(listed("items")).toHaveLength(8);
  });

  it("finds the folded items open on Back to the milestone over them", async () => {
    const spec = copy(goldens.expire);
    const { execution, plan } = spec.records;
    const [task] = plan.items.filter(({ id }) => id === "M02.TASK01");
    const many = Array.from({ length: 9 }, (_, i) => `M01.TASK${String(i + 1).padStart(2, "0")}`);
    many.push("M02.TASK01", "M02.TASK02", "M02.TASK03");
    plan.items = many.map((id) => ({ ...task!, id }));
    execution.events[3]!.outcomes[0]!.ids = many;
    const app = await open("?entry=EV-004", spec);
    fireEvent.click(one("#evidence-EV-004-items-toggle"));
    const milestone = one("#evidence-EV-004-M02");
    milestone.focus();
    fireEvent.click(milestone);
    await waitFor(() => expect(app.router.state.location.pathname).toContain("/plan"));
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement).toBe(one("#evidence-EV-004-M02")));
  });

  it("lists the three nearest entries before one, and finds the others open on Back", async () => {
    const spec = copy(goldens.expire);
    const { events } = spec.records.execution;
    for (let n = 6; n <= 8; n++) events.push({ ...events[4]!, id: `EV-00${n}`, line: 80 + n });
    for (const event of events) event.outcomes[0]!.ids = ["M01.VAL01"];
    // The head names the entry that an entry repairs, and the list leaves it out.
    events[2]!.repairs = [];
    const app = await open("?entry=EV-008", spec);
    const near = () => listed("earlier").map(([id]) => id);
    expect(near()).toEqual(["EV-007", "EV-006", "EV-005"]);
    expect(text("#evidence-earlier-toggle")).toBe("Show 4 more");
    fireEvent.click(one("#evidence-earlier-toggle"));
    expect(near()).toHaveLength(7);
    const link = one("#entry-earlier-EV-008-EV-002");
    link.focus();
    fireEvent.click(link);
    await waitFor(() => expect(app.router.state.location.search).toEqual({ entry: "EV-002" }));
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement).toBe(one("#entry-earlier-EV-008-EV-002")));
    expect(near()).toHaveLength(7);
  });

  it("leads from a correction to the entry it corrects and back", async () => {
    const spec = copy(goldens.expire);
    const { events } = spec.records.execution;
    const [line] = events[0]!.outcomes;
    events.push({
      ...events[0]!,
      id: "EV-006",
      line: 90,
      title: "Only the focused case ran",
      outcomes: [{ ...line!, word: "Corrects", ids: [], entries: ["EV-001"], line: 94 }],
    });
    await open("?entry=EV-006", spec);
    expect(text("[data-entry-detail] header dl")).toBe(`CorrectsEV-001${events[0]!.title}`);
    // The line above says it already.
    expect(document.querySelector("[data-entry-detail] [data-standing]")).toBeNull();
    expect(text(`${row(43)} [data-left]`)).toBe("Corrected by EV-006");
    fireEvent.click(one("#evidence-corrects-EV-006-EV-001"));
    await waitFor(() => expect(text("#evidence-entry")).toBe(events[0]!.title));
    expect(one("#evidence-entry-read").getAttribute("href")).toBe(
      at(spec, `/read/execution?line=${events[0]!.line}`),
    );
    expect(text("[data-entry-detail] header dl")).toBe(
      "Corrected byEV-006Only the focused case ran",
    );
  });

  it("leads to the entries beside it in the list", async () => {
    const app = await open("?group=M01&entry=EV-003");
    // At an end the arrow leads nowhere and stays the same element, so it keeps
    // the focus.
    expect(one("#evidence-previous").hasAttribute("href")).toBe(false);
    const next = one("#evidence-next");
    expect(next.getAttribute("aria-label")).toBe("Next: EV-002");
    fireEvent.click(next);
    await waitFor(() =>
      expect(app.router.state.location.search).toEqual({ group: "M01", entry: "EV-002" }),
    );
    expect(one("#evidence-previous").getAttribute("aria-label")).toBe("Previous: EV-003");
    fireEvent.click(one("#evidence-next"));
    await waitFor(() => expect(text("[data-entry-detail] [data-pill]")).toBe("EV-001"));
    expect(one("#evidence-next")).toBe(next);
    expect(one("#evidence-next").getAttribute("aria-disabled")).toBe("true");
    expect(one("#evidence-next").hasAttribute("aria-current")).toBe(false);
    fireEvent.click(one("#evidence-previous"));
    await waitFor(() => expect(text("[data-entry-detail] [data-pill]")).toBe("EV-002"));
    // A phone draws the same two beside the way back.
    expect(one("#evidence-screen-previous").getAttribute("aria-label")).toBe("Previous: EV-003");
  });

  it("keeps the arrow that leaves the entry the view opened", async () => {
    await open("");
    const next = one("#evidence-next");
    fireEvent.click(next);
    await waitFor(() => expect(text("[data-entry-detail] [data-pill]")).toBe("EV-004"));
    expect(one("#evidence-next")).toBe(next);
  });

  it("stands without a list when it is the only one of the record", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events.splice(1);
    await open("", spec);
    expect(document.querySelector("[data-panel=evidence-log]")).toBeNull();
    expect(document.querySelector("#evidence-back")).toBeNull();
    expect(text("#evidence-entry")).toBe("The sweep releases a seat that nobody confirmed");
  });
});
