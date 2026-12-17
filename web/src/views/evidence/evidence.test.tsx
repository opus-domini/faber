import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("the Evidence", () => {
  const counts = (by: string) =>
    [...document.querySelectorAll(`[data-segments=${by}] a`)].map((a) => a.textContent);

  it("restores the exact earlier entry link on Back", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence?entry=EV-003"), goldens.expire);
    await drawn();
    const link = one('[data-earlier-entry="33"]');
    link.focus();
    fireEvent.click(link);
    await waitFor(() => expect(app.router.state.location.search).toEqual({ entry: "EV-002" }));
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement).toBe(one('[data-earlier-entry="33"]')));
  });

  it("links to the evaluation that raised a finding even after resolution", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[2]!.findings = ["REV-001"];
    openSpec(at(spec, "/evidence?entry=EV-003"), spec);
    await drawn();
    const link = one('a[href*="finding=REV-001"]');
    expect(link.textContent).toBe("REV-001");
    expect(link.getAttribute("href")).toContain("rv=EVAL-001");
  });

  it("counts every entry in each filter, including observations", async () => {
    openSpec(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    expect(counts("phase")).toEqual(["All5", "Local4", "CI1"]);
    expect(counts("action")).toEqual(["All5", "Completed3", "Reopened1", "Observed1"]);
    expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["25", "33", "41", "65", "82"]);
  });

  it("localizes actions and common phases, preserving the filter values and custom phase names", async () => {
    const spec = copy(goldens.expire);
    spec.records.execution.events[0]!.phase = "QA Brasil";
    const pt = { "/api/project": { name: "reservas", language: "pt-BR" } };
    const { app } = openSpec(at(spec, "/evidence?entry=EV-001"), spec, pt);
    await drawn();
    expect(counts("phase")).toContain("QA Brasil1");
    expect(text("[data-entry-detail]")).toContain("QA Brasil");
    expect(text('[data-entry-detail] [data-token="Completed"]')).toBe("Concluído");
    expect(text('[data-action="Reopened"]')).toBe("Reaberto1");
    fireEvent.click(one('[data-action="Reopened"]'));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ action: "Reopened" }));
    expect(text('[data-entry-detail] [data-token="Reopened"]')).toBe("Reaberto");
  });

  it("keeps the intersection of two choices, and clearing both restores the record order", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    fireEvent.click(one('[data-action="Reopened"]'));
    await waitFor(() => expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["33"]));
    expect(counts("phase")).toEqual(["All1", "Local1", "CI0"]);
    fireEvent.click(one('[data-phase="ci"]'));
    await waitFor(() => expect(text("[data-none] p")).toBe("No entry holds both choices."));
    fireEvent.click(one("[data-none] a"));
    await waitFor(() =>
      expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["25", "33", "41", "65", "82"]),
    );
    expect(app.router.state.location.search).toEqual({});
  });

  it("keeps the chosen entry under a filter that keeps it, and opens the latest one kept otherwise", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence?entry=EV-002"), goldens.expire);
    await drawn();
    // L33 is a local reopening: the local phase keeps it, ci leaves it out.
    expect(one('[data-phase="local"]').getAttribute("href")).toContain("entry=EV-002");
    expect(one('[data-phase="ci"]').getAttribute("href")).not.toContain("entry=");
    fireEvent.click(one('[data-phase="ci"]'));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ phase: "ci" }));
    expect(one("[data-entry-detail]").getAttribute("data-entry-detail")).toBe("41");
    // An earlier entry the filter leaves out leads to the whole log.
    expect(one('[data-earlier-entry="33"]').getAttribute("href")).not.toContain("action=Observed");
  });

  it("shows a filter only where the entries differ, or where the address chose", async () => {
    const plain = copy(goldens.expire);
    plain.records.execution.events = plain.records.execution.events.map((event) => ({
      ...event,
      phase: "local",
      action: "Completed",
    }));
    openSpec(at(plain, "/evidence"), plain);
    await drawn();
    expect(document.querySelector("[data-log-filters]")).toBeNull();
    cleanup();
    openSpec(at(plain, "/evidence?phase=local"), plain);
    await drawn();
    expect(counts("phase")).toEqual(["All5", "Local5"]);
    expect(document.querySelector("[data-segments=action]")).toBeNull();
  });

  it("explains an entry outside the requested phase and shows only matching evidence", async () => {
    openSpec(at(goldens.expire, "/evidence?phase=ci&entry=EV-001"), goldens.expire);
    await drawn();
    expect(document.body.textContent).toContain("Entry EV-001 is outside the selected filters.");
    expect(text("[data-entry-whole]")).toBe("TestSweepReleases passed on CI");
  });

  it("links a shared observation to each milestone without implying a final check", async () => {
    const spec = copy(goldens.expire);
    const observation = spec.records.execution.events.find((e) => e.id === "EV-005")!;
    observation.group = "M01";
    observation.milestones = ["M01", "M02"];
    openSpec(at(spec, "/evidence?entry=EV-005"), spec);
    await drawn();
    expect(ids("[data-event-group]", "data-event-group")).toEqual(["M01", "M02"]);
    expect(one('[data-event-group="M02"]').getAttribute("href")).toContain("/plan?m=M02");
  });

  it("filters observations by action", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    fireEvent.click(one('[data-action="Observed"]'));
    await waitFor(() => expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["82"]));
    expect(app.router.state.location.search).toEqual({ action: "Observed" });
    expect(app.router.state.location.href).toContain("action=Observed");
  });

  it("opens an entry whole beside the table, with each item it names leading to the Plan", async () => {
    openSpec(at(goldens.expire, "/evidence?entry=EV-003"), goldens.expire);
    await drawn();
    expect(one('[data-entry="41"]').hasAttribute("data-chosen")).toBe(true);
    expect(
      [...document.querySelectorAll("[data-entry-items] a")].map((a) => a.getAttribute("href")),
    ).toEqual([
      `${at(goldens.expire, "/plan")}?m=M01&item=M01.VAL01`,
      `${at(goldens.expire, "/plan")}?m=M01&item=M01.CLOSE01`,
    ]);
    expect(text("[data-entry-whole]")).toBe("TestSweepReleases passed on CI");
    expect(ids("[data-earlier] [data-earlier-entry]", "data-earlier-entry")).toEqual(["33", "25"]);
  });

  it("shows an observation, naming no item", async () => {
    openSpec(at(goldens.expire, "/evidence?entry=EV-005"), goldens.expire);
    await drawn();
    expect(text('[data-entry-detail] [data-token="Observed"]')).toBe("Observed");
    expect(text("[data-event-group]")).toBe("Final checks");
    expect(one("[data-event-group]").getAttribute("href")).toContain("/plan?m=final");
    expect(text("[data-entry-whole]")).toBe("The final run still needs a clean checkout.");
  });

  it("keeps a stable link to a correction and back when lines shift", async () => {
    const spec = copy(goldens.expire);
    const current = spec.records.execution.events[0]!;
    const original = current.line;
    current.line += 8;
    const events = spec.records.execution.events;
    events.push({
      ...current,
      line: original + 14,
      id: "EV-006",
      action: "Corrected",
      corrects: current.id,
      ids: [],
      text: "Only the focused case ran.",
    });
    openSpec(at(spec, "/evidence?entry=EV-006"), spec);
    await drawn();
    expect(text("[data-event-group]")).toBe("M01 · Release stale seats");
    fireEvent.click(one('[data-entry-detail] a[href$="entry=EV-001"]'));
    await waitFor(() => expect(text("[data-entry-whole]")).toBe(current.text));
    expect(one("#evidence-entry-read").getAttribute("href")).toContain(
      `/read/execution?line=${current.line}`,
    );
    expect(text('[data-entry-detail] a[href$="entry=EV-006"]')).toBe("Corrected by EV-006");
  });
});
