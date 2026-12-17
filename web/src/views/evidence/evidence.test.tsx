import { cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("the Evidence", () => {
  const counts = (by: string) =>
    [...document.querySelectorAll(`[data-segments=${by}] a`)].map((a) => a.textContent);

  it("counts every entry in each filter, the one outside the form under no phase and no action", async () => {
    openSpec(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    expect(counts("phase")).toEqual(["All5", "Local3", "CI1", "No phase1"]);
    expect(counts("action")).toEqual(["All5", "Completed3", "Reopened1", "No action1"]);
    expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["44", "46", "48", "50", "51"]);
  });

  it("localizes actions and common phases, preserving the filter values and custom phase names", async () => {
    const spec = copy(goldens.expire);
    spec.records.plan.events[0]!.phase = "QA Brasil";
    const pt = { "/api/project": { name: "reservas", language: "pt-BR" } };
    const { app } = openSpec(at(spec, "/evidence?entry=44"), spec, pt);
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
    await waitFor(() => expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["46"]));
    expect(counts("phase")).toEqual(["All1", "Local1", "CI0", "No phase0"]);
    fireEvent.click(one('[data-phase="ci"]'));
    await waitFor(() => expect(text("[data-none] p")).toBe("No entry holds both choices."));
    fireEvent.click(one("[data-none] a"));
    await waitFor(() =>
      expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["44", "46", "48", "50", "51"]),
    );
    expect(app.router.state.location.search).toEqual({});
  });

  it("keeps the chosen entry under a filter that keeps it, and opens the latest one kept otherwise", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence?entry=46"), goldens.expire);
    await drawn();
    // L46 is a local reopening: the local phase keeps it, ci leaves it out.
    expect(one('[data-phase="local"]').getAttribute("href")).toContain("entry=46");
    expect(one('[data-phase="ci"]').getAttribute("href")).not.toContain("entry=");
    fireEvent.click(one('[data-phase="ci"]'));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ phase: "ci" }));
    expect(one("[data-entry-detail]").getAttribute("data-entry-detail")).toBe("48");
    // An earlier entry the filter leaves out leads to the whole log.
    expect(one('[data-earlier-entry="46"]').getAttribute("href")).not.toContain("phase=");
  });

  it("shows a filter only where the entries differ, or where the address chose", async () => {
    const plain = copy(goldens.expire);
    plain.records.plan.events = plain.records.plan.events.map((event) => ({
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

  it("chooses the entries with no phase by the empty value of the address", async () => {
    const { app } = openSpec(at(goldens.expire, "/evidence"), goldens.expire);
    await drawn();
    fireEvent.click(one('[data-phase=""]'));
    await waitFor(() => expect(ids("[data-log] [data-entry]", "data-entry")).toEqual(["51"]));
    expect(app.router.state.location.search).toEqual({ phase: "" });
    expect(app.router.state.location.href).toContain("phase=");
  });

  it("opens an entry whole beside the table, with each item it names leading to the Plan", async () => {
    openSpec(at(goldens.expire, "/evidence?entry=48"), goldens.expire);
    await drawn();
    expect(one('[data-entry="48"]').hasAttribute("data-chosen")).toBe(true);
    expect(
      [...document.querySelectorAll("[data-entry-items] a")].map((a) => a.getAttribute("href")),
    ).toEqual([
      `${at(goldens.expire, "/plan")}?m=M01&item=M01.VAL01`,
      `${at(goldens.expire, "/plan")}?m=M01&item=M01.CLOSE01`,
    ]);
    expect(text("[data-entry-whole]")).toBe("TestSweepReleases passed on CI");
    expect(ids("[data-earlier] [data-earlier-entry]", "data-earlier-entry")).toEqual(["46", "44"]);
  });

  it("shows an entry outside the form as written, naming no item", async () => {
    openSpec(at(goldens.expire, "/evidence?entry=51"), goldens.expire);
    await drawn();
    expect(text("[data-entry-detail] [data-no-action]")).toBe("No action");
    expect(text("[data-no-items]")).toBe("This entry names no item.");
    expect(text("#evidence-text")).toBe("As written");
    expect(text("[data-entry-whole]")).toBe(
      "2026-12-15 · A note written by hand, outside the form",
    );
  });
});
