import { cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

async function read(address: string) {
  const opened = openSpec(at(goldens.expire, `/read/${address}`), goldens.expire);
  await drawn();
  return opened;
}

const legend = () =>
  [...document.querySelectorAll("#read-legend dt [data-pill]")].map((pill) => pill.textContent);

describe("the tools of Read", () => {
  it("folds a record to its titles in the address, and only in its rendered form", async () => {
    const { app } = await read("requirements");
    const titles = one("#read-titles");
    expect(titles.getAttribute("aria-pressed")).toBe("false");
    fireEvent.click(titles);
    await waitFor(() => expect(app.router.state.location.search).toEqual({ titles: true }));
    expect(one("#read-titles").getAttribute("aria-pressed")).toBe("true");
    expect(one("[data-titles] [data-rendered-of]").dataset.renderedOf).toBe("requirements");
    fireEvent.click(one("#read-source"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ source: true }));
    expect(document.querySelector("#read-titles, [data-titles]")).toBeNull();
  });

  it.each([
    ["requirements", ["FR", "NFR", "AC", "IMP", "Q", "DEC"]],
    ["plan", ["TASK", "VAL", "CLOSE", "FINAL"]],
    ["execution", ["TASK", "VAL", "CLOSE", "FINAL", "EV"]],
    ["review", ["AC", "EVAL", "REV"]],
  ])("explains only the IDs that %s holds", async (record, families) => {
    await read(record);
    expect(legend()).toEqual(families);
  });

  it("finds words of the record and opens the line that holds them", async () => {
    const { app } = await read("execution");
    fireEvent.click(one("#read-find-open"));
    const field = one("#read-find-desk");
    fireEvent.change(field, { target: { value: "clock TWICE" } });
    expect(ids('[data-found="desk"] a', "id")).toEqual(["read-found-desk-56"]);
    expect(document.querySelector('[data-outline="desk"]')).toBeNull();
    fireEvent.click(one("#read-found-desk-56"));
    await waitFor(() => expect(app.router.state.location.search).toEqual({ line: 56 }));
    expect(one("[data-rendered-of] [data-chosen]").closest("[data-entry]")).toBe(
      one('[data-entry="EV-002"]'),
    );
    fireEvent.change(field, { target: { value: "nothing says this" } });
    expect(text('[data-found="desk"]')).toBe("No match in this record.");
    fireEvent.change(field, { target: { value: "" } });
    expect(one('[data-outline="desk"]')).not.toBeNull();
  });

  it("keeps the search in the head of the sections until the reader asks for it", async () => {
    await read("execution");
    const closed = () => {
      expect(document.querySelector("#read-find-desk")).toBeNull();
      expect(one('[data-outline="desk"]')).not.toBeNull();
    };
    const open = () => {
      fireEvent.click(one("#read-find-open"));
      expect(document.activeElement).toBe(one("#read-find-desk"));
      return one("#read-find-desk");
    };
    closed();
    // Escape and the button end the search and leave the reader where it began.
    for (const end of [
      () => fireEvent.keyDown(one("#read-find-desk"), { key: "Escape" }),
      () => fireEvent.click(one("#read-find-close")),
    ]) {
      fireEvent.change(open(), { target: { value: "clock" } });
      end();
      closed();
      expect(document.activeElement).toBe(one("#read-find-open"));
      expect(open().getAttribute("value")).toBe("");
      end();
    }
    // Only an empty field closes when the reader moves on.
    fireEvent.change(open(), { target: { value: "clock" } });
    fireEvent.blur(one("#read-find-desk"));
    fireEvent.change(one("#read-find-desk"), { target: { value: "" } });
    fireEvent.blur(one("#read-find-desk"));
    closed();
  });

  it("ends a record with the next one the spec has", async () => {
    await read("requirements");
    expect(one("#read-next").getAttribute("href")).toBe(at(goldens.expire, "/read/plan"));
    cleanup();
    await read("review");
    expect(document.querySelector("#read-next")).toBeNull();
  });

  it("returns to a result of the search that is already in the address", async () => {
    const { app } = await read("execution?line=56");
    fireEvent.click(one("#read-find-open"));
    fireEvent.change(one("#read-find-desk"), { target: { value: "clock twice" } });
    const chosen = one("[data-rendered-of] [data-chosen]");
    const reveal = vi.spyOn(chosen, "scrollIntoView");
    fireEvent.click(one("#read-found-desk-56"));
    expect(reveal).toHaveBeenCalledWith({ block: "start" });
    expect(app.router.state.location.search).toEqual({ line: 56 });
  });

  it("offers no way to a tab that is locked", async () => {
    const spec = copy(goldens.expire);
    spec.summary.plan = false;
    spec.records.execution.state = "invalid";
    openSpec(at(spec, "/read/plan"), spec);
    await drawn();
    expect(one('[data-requirement="M01.VAL01"]')).not.toBeNull();
    expect(document.querySelector('[id^="read-plan-"]')).toBeNull();
  });
});
