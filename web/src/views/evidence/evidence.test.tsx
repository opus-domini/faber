import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("the Evidence", () => {
  const counts = (by: string) =>
    [...document.querySelectorAll(`[id^="evidence-${by}-"][data-${by}]`)].map((a) => a.textContent);
  const rows = () => ids("[data-log] [data-entry]", "data-entry");
  const words = () =>
    [...document.querySelectorAll("[data-entry-lines] dt")].map((word) => word.textContent);

  it("restores the exact earlier entry link on Back", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence?entry=EV-003"), goldens.expire);
    await drawn();
    const link = one("#entry-earlier-EV-003-EV-002");
    link.focus();
    fireEvent.click(link);
    await waitFor(() => expect(app.router.state.location.search).toEqual({ entry: "EV-002" }));
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement).toBe(one("#entry-earlier-EV-003-EV-002")));
  });

  it("links to the evaluation that raised a finding even after resolution", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[2]!.outcomes[0]!.findings = ["REV-001"];
    openSpec(at(spec, "/evidence?entry=EV-003"), spec);
    await drawn();
    const link = one('a[href*="finding=REV-001"]');
    expect(link.textContent).toBe("REV-001");
    expect(link.getAttribute("href")).toContain("rv=EVAL-001");
  });

  it("counts every entry in each filter, including observations", async () => {
    openSpec(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    expect(counts("action")).toEqual([
      "All",
      "Done2",
      "Passed2",
      "Reopened1",
      "Observed1",
      "Limit1",
    ]);
    expect(counts("group")).toEqual(["All", "M013", "M021", "Final checks1"]);
    // No entry names a finding, so nothing tells the entries apart by it.
    expect(counts("links")).toEqual([]);
    expect(rows()).toEqual(["80", "73", "58", "51", "43"]);
  });

  it("says in the list what each entry did, and colors only what took a mark away", async () => {
    openSpec(at(goldens.expire, "/evidence?order=oldest"), goldens.expire);
    await drawn();
    const row = (line: number) => `[data-log] [data-entry="${line}"]`;
    expect([43, 51, 58, 80].map((line) => text(`${row(line)} [data-about]`))).toEqual([
      "Done 1 · Passed 1",
      "Reopened 1",
      "Passed 2",
      "Observed",
    ]);
    expect(text(`${row(51)} [data-written]`)).toBe(
      "A reservation expires twice when the clock is read twice",
    );
    expect(
      [...document.querySelectorAll("[data-log] .text-warning")].map((word) => word.textContent),
    ).toEqual(["Reopened 1"]);
  });

  it("shows the newest entry first, or the order of the record when asked", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    expect(one("[data-entry-detail]").dataset.entryDetail).toBe("80");
    fireEvent.click(one("#evidence-order-oldest"));
    await waitFor(() => expect(rows()).toEqual(["43", "51", "58", "73", "80"]));
    expect(app.router.state.location.search).toEqual({ order: "oldest" });
    expect(one("[data-entry-detail]").dataset.entryDetail).toBe("43");
    fireEvent.click(one("#evidence-order-newest"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({}));
  });

  it("shows the entries of the item the address asks about, and leads back to every one", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence?item=M01.VAL01"), goldens.expire);
    await drawn();
    expect(rows()).toEqual(["58", "51", "43"]);
    expect(one("[data-item-filter]").dataset.itemFilter).toBe("M01.VAL01");
    expect(counts("action")).toEqual([
      "All",
      "Done1",
      "Passed2",
      "Reopened1",
      "Observed0",
      "Limit1",
    ]);
    fireEvent.click(one("#evidence-item-clear"));
    await waitFor(() => expect(rows()).toHaveLength(5));
    expect(app.router.state.location.search).toEqual({});
    expect(document.querySelector("[data-item-filter]")).toBeNull();
  });

  it("translates the words of the entries and keeps the values of the filter", async () => {
    const pt = { "/api/project": { name: "reservas", language: "pt-BR" } };
    const { app } = openSpec(at(goldens.expire, "/evidence?entry=EV-001"), goldens.expire, pt);
    await drawn();
    expect(words()).toEqual(["Feito", "Passou"]);
    expect(text('[data-action="Reopened"]')).toBe("Reaberto1");
    fireEvent.click(one('[data-action="Reopened"]'));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ action: "Reopened" }));
    expect(words()).toEqual(["Reaberto"]);
  });

  it("keeps the intersection of two choices, and clearing both restores every entry", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    fireEvent.click(one('[data-action="Reopened"]'));
    await waitFor(() => expect(rows()).toEqual(["51"]));
    expect(counts("group")).toEqual(["All", "M011", "M020", "Final checks0"]);
    fireEvent.click(one('[data-group="M02"]'));
    await waitFor(() => expect(text("[data-none] p")).toBe("No entry holds these choices."));
    fireEvent.click(one("[data-none] a"));
    await waitFor(() => expect(rows()).toHaveLength(5));
    expect(app.router.state.location.search).toEqual({});
  });

  it("keeps the chosen entry under a filter that keeps it, and opens the latest one kept otherwise", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence?entry=EV-002"), goldens.expire);
    await drawn();
    // EV-002 reopens a validation of M01, and says nothing of M02.
    expect(one('[data-group="M01"]').getAttribute("href")).toContain("entry=EV-002");
    expect(one('[data-action="Passed"]').getAttribute("href")).not.toContain("entry=");
    fireEvent.click(one('[data-action="Passed"]'));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ action: "Passed" }));
    expect(one("[data-entry-detail]").getAttribute("data-entry-detail")).toBe("58");
    // An earlier entry the filter leaves out leads to the whole log.
    expect(one("#entry-earlier-EV-003-EV-002").getAttribute("href")).toBe(
      at(goldens.expire, "/evidence?entry=EV-002"),
    );
  });

  it("shows a filter only where the entries differ, or where the address chose", async () => {
    const plain = copy(goldens.expire);
    for (const event of plain.records.execution.events) {
      event.outcomes = [{ ...event.outcomes[0]!, word: "Passed", ids: ["M01.VAL01"] }];
    }
    openSpec(at(plain, "/evidence"), plain);
    await drawn();
    expect(document.querySelector("[data-log-filters]")).toBeNull();
    cleanup();
    openSpec(at(plain, "/evidence?group=M01"), plain);
    await drawn();
    expect(counts("group")).toEqual(["All", "M015"]);
    expect(counts("action")).toEqual([]);
  });

  it("explains an entry outside the filters and shows only matching evidence", async () => {
    openSpec(at(goldens.expire, "/evidence?action=Reopened&entry=EV-001"), goldens.expire);
    await drawn();
    expect(document.body.textContent).toContain("Entry EV-001 is outside the selected filters.");
    expect(text("#evidence-entry")).toBe(
      "A reservation expires twice when the clock is read twice",
    );
  });

  it("links a shared observation to each milestone without implying a final check", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[4]!.outcomes[0]!.ids = ["M01", "M02"];
    openSpec(at(spec, "/evidence?entry=EV-005"), spec);
    await drawn();
    expect(
      [...document.querySelectorAll("[data-entry-detail] [data-about] a")].map((a) => [
        a.textContent,
        a.getAttribute("href"),
      ]),
    ).toEqual([
      ["M01", at(spec, "/plan?m=M01")],
      ["M02", at(spec, "/plan?m=M02")],
    ]);
  });

  it("filters observations by their word", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    fireEvent.click(one('[data-action="Observed"]'));
    await waitFor(() => expect(rows()).toEqual(["80"]));
    expect(app.router.state.location.href).toContain("action=Observed");
    // The final checks as a whole have a page of their own in the Plan.
    expect(one("[data-entry-detail] [data-about] a").getAttribute("href")).toBe(
      at(goldens.expire, "/plan?m=final"),
    );
  });

  it("opens an entry whole beside the list, each line with its word and the way to what it names", async () => {
    openSpec(at(goldens.expire, "/evidence?entry=EV-003"), goldens.expire);
    await drawn();
    expect(one('[data-entry="58"]').hasAttribute("data-chosen")).toBe(true);
    expect(text("#evidence-entry")).toBe("One reading of the clock decides every reservation");
    expect(one("#evidence-related-EV-003-EV-002").getAttribute("href")).toBe(
      at(goldens.expire, "/evidence?entry=EV-002"),
    );
    // The word of the second line is the one above it.
    expect(words()).toEqual(["Passed", "Passed", "Limit"]);
    expect(document.querySelectorAll("[data-entry-lines] [data-same]")).toHaveLength(1);
    expect(
      [...document.querySelectorAll("[data-entry-lines] dd")].map((line) => [
        line.querySelector("a")?.getAttribute("href"),
        line.querySelector(":scope > [data-written]")?.textContent,
      ]),
    ).toEqual([
      [at(goldens.expire, "/plan?m=M01&item=M01.VAL01"), "TestSweepReleases passed on CI."],
      [at(goldens.expire, "/plan?m=M01&item=M01.CLOSE01"), "The fast checks passed."],
      [at(goldens.expire, "/plan?m=M01&item=M01.VAL01"), "one time zone."],
    ]);
    expect(document.querySelectorAll("[data-entry-text] li")).toHaveLength(2);
    expect(ids("[data-earlier] a", "id")).toEqual([
      "entry-earlier-EV-003-EV-002",
      "entry-earlier-EV-003-EV-001",
    ]);
    expect(document.querySelector("#evidence-earlier-toggle")).toBeNull();
  });

  it("leads from an entry to the one that repaired it", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence?entry=EV-002"), goldens.expire);
    await drawn();
    expect(text("[data-entry-detail] header dl")).toBe("Repaired byEV-003");
    fireEvent.click(one("#evidence-related-EV-002-EV-003"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ entry: "EV-003" }));
  });

  it("lists the three nearest entries before one, and the others on request", async () => {
    const spec = copy(goldens.expire);
    for (const event of spec.records.execution.events) event.outcomes[0]!.ids = ["M01.VAL01"];
    openSpec(at(spec, "/evidence?entry=EV-005"), spec);
    await drawn();
    const listed = () => ids("[data-earlier] a", "id").map((id) => id!.slice(-6));
    expect(listed()).toEqual(["EV-004", "EV-003", "EV-002"]);
    expect(text("#evidence-earlier-toggle")).toBe("Show 1 earlier entry");
    fireEvent.click(one("#evidence-earlier-toggle"));
    expect(listed()).toEqual(["EV-004", "EV-003", "EV-002", "EV-001"]);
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
    openSpec(at(spec, "/evidence?entry=EV-006"), spec);
    await drawn();
    expect(words()).toEqual(["Corrects"]);
    fireEvent.click(one('[data-entry-lines] a[href$="entry=EV-001"]'));
    await waitFor(() => expect(text("#evidence-entry")).toBe(events[0]!.title));
    expect(one("#evidence-entry-read").getAttribute("href")).toBe(
      at(spec, `/read/execution?line=${events[0]!.line}`),
    );
    expect(text("[data-entry-detail] header dl")).toBe("Corrected byEV-006");
  });
});
