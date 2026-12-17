import { createMemoryHistory } from "@tanstack/react-router";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { Interface, createApp } from "./interface";
import { copy, goldens } from "../testing/test-goldens";
import { listed } from "../testing/test-specs";
import { down, failing, serve } from "../testing/test-serve";

afterEach(cleanup);

const project = { name: "orders", language: "en" };

function open(path: string, answers: Record<string, unknown> = {}) {
  const asked = serve({ "/api/project": project, "/api/specs": { specs: listed }, ...answers });
  const app = createApp(createMemoryHistory({ initialEntries: [path] }));
  render(<Interface app={app} />);
  return { app, asked };
}

// notice gives the text of the notice of a kind, once the page shows it.
async function notice(kind: string): Promise<string> {
  return waitFor(() => {
    const found = document.querySelector(`[data-notice="${kind}"]`);
    expect(found).not.toBeNull();
    return found?.textContent ?? "";
  });
}

function rows() {
  return [...document.querySelectorAll("tbody tr[data-spec]")].map((row) =>
    row.getAttribute("data-spec"),
  );
}

describe("the list of specs", () => {
  it("lists the specs in the order the server gives, newest first, under a frame that names the project", async () => {
    const { asked } = open("/");
    expect(await screen.findByRole("heading", { level: 1, name: "Specifications" })).toBeDefined();
    expect(rows()).toEqual(listed.map((spec) => spec.id));
    expect(screen.getByRole("banner").textContent).toContain("orders");
    expect(asked).toEqual(["/api/project", "/api/specs"]);
  });

  it("shows the count of a plan and the latest verdict where the inspection gives them, and no zero elsewhere", async () => {
    open("/");
    const [first, second, third] = (await screen.findAllByRole("row")).slice(1);
    expect(first?.querySelector("[data-count]")?.textContent).toBe("9 of 12");
    const verdict = first?.querySelector("[data-verdict] [data-tone]");
    expect([verdict?.textContent, verdict?.getAttribute("data-tone")]).toEqual([
      "Changes requested",
      "amber",
    ]);
    expect(first?.querySelector("[data-verdict]")?.getAttribute("data-verdict")).toBe(
      "CHANGES_REQUESTED",
    );
    expect(screen.queryByText("f0254f2")).toBeNull();
    fireEvent.click(within(first!).getByRole("button"));
    const details = first!.nextElementSibling!;
    expect(details.textContent).toContain("Reviewed revision");
    expect(details.textContent).toContain("f0254f2");
    expect(second?.querySelector("[data-count]")).toBeNull();
    expect(second?.querySelector("[data-verdict]")).toBeNull();
    expect(third?.querySelector("[data-count]")).toBeNull();
    // A spec whose format Faber does not know says so once, not once a record.
    expect(third?.querySelector("[data-unread]")?.textContent).toBe("Format not recognized");
    expect(third?.querySelector("[data-record]")).toBeNull();
    expect(third?.textContent).not.toMatch(/\b0\b/);
    expect(third?.querySelector('[data-record="research"]')).toBeNull();
    const plan = details.querySelector('[data-record="plan"]');
    expect([plan?.textContent, plan?.querySelector(".sr-only")?.textContent]).toEqual([
      "planRecognized",
      "Recognized",
    ]);
  });

  it("says that a format is not recognized only of a spec whose every record is unrecognized", async () => {
    const partial = { ...listed[1]!, id: "2026-12/13-partial", title: "Partial" };
    partial.records = partial.records.map((record) =>
      record.kind === "requirements" ? { ...record, state: "partial" } : record,
    );
    const mixed = { ...listed[2]!, id: "2026-11/02-mixed", title: "Mixed" };
    mixed.records = mixed.records.map((record) =>
      record.kind === "plan" ? { ...record, state: "partial" } : record,
    );
    open("/", { "/api/specs": { specs: [partial, mixed] } });
    const [first, second] = (await screen.findAllByRole("row")).slice(1);
    for (const row of [first, second]) {
      expect(row?.querySelector("[data-unread]")).toBeNull();
    }
    fireEvent.click(within(first!).getByRole("button"));
    fireEvent.click(within(second!).getByRole("button"));
    expect(
      first?.nextElementSibling?.querySelector('[data-record="requirements"]')?.textContent,
    ).toBe("requirementsPartial");
    expect(
      [...(second?.nextElementSibling?.querySelectorAll("[data-record]") ?? [])].map(
        (chip) => chip.textContent,
      ),
    ).toEqual(["requirementsUnrecognized", "planPartial"]);
  });

  it("narrows the list by ID or title and writes the filter in the address", async () => {
    const { app } = open("/");
    const filter = await screen.findByRole("searchbox");
    fireEvent.change(filter, { target: { value: "ROTATE" } });
    expect(await screen.findByText("1 of 3")).toBeDefined();
    expect(rows()).toEqual(["2026-12/14-rotate-keys"]);
    expect(app.router.state.location.search).toEqual({ q: "ROTATE" });
    fireEvent.change(filter, { target: { value: "2026-11" } });
    expect(await screen.findByText("1 of 3")).toBeDefined();
    expect(rows()).toEqual(["2026-11/03-legacy-notes"]);
    fireEvent.change(filter, { target: { value: "nothing like it" } });
    expect(await screen.findByText("No spec matches “nothing like it”.")).toBeDefined();
  });

  it("clears a filter that keeps no spec by the control that says so", async () => {
    const { app } = open("/?q=nothing like it");
    fireEvent.click(await screen.findByRole("link", { name: "Clear filters" }));
    await waitFor(() => expect(rows()).toHaveLength(3));
    expect(app.router.state.location.search).toEqual({});
  });

  it("opens with the filter its address names", async () => {
    open("/?q=busy");
    expect(await screen.findByText("1 of 3")).toBeDefined();
    expect(rows()).toEqual(["2026-12/15-check-busy-orders"]);
  });

  it("names faber spec new in a project with no spec", async () => {
    open("/", { "/api/specs": { specs: [] } });
    expect(await screen.findByText("This project has no spec yet.")).toBeDefined();
    expect(
      screen.getByText("faber spec new <slug>", { selector: "code" }).parentElement?.textContent,
    ).toBe("Run faber spec new <slug> to start one.");
    expect(screen.queryByRole("searchbox")).toBeNull();
  });

  it("opens a spec from its row, and its brand leads back with the filter as it was", async () => {
    const id = "2026-12/14-rotate-keys";
    const { app } = open("/?q=rotate", {
      [`/api/specs/${id}`]: { ...copy(goldens.rotate), id, title: "Rotate keys" },
    });
    fireEvent.click(await screen.findByText("Rotate keys"));
    expect(
      await screen.findAllByRole("heading", { level: 1, name: "Rotate keys" }),
    ).not.toHaveLength(0);
    expect(app.router.state.location.pathname).toBe(`/specs/${id}`);
    fireEvent.click(within(screen.getByRole("banner")).getByRole("link", { name: "Faber" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Specifications" })).toBeDefined();
    expect(app.router.state.location.search).toEqual({ q: "rotate" });
  });

  it("sends the first reading of a spec that does not exist to the list, with a notice that names it", async () => {
    const { app } = open("/specs/2026-12/01-no-such-spec");
    const id = await screen.findByText("2026-12/01-no-such-spec", { selector: "code" });
    expect(id.closest("[data-notice]")?.textContent).toBe(
      "No spec 2026-12/01-no-such-spec in this project. Here are the specs it has.",
    );
    expect(app.router.state.location.pathname).toBe("/");
    // The notice is taken from the entry of the history, so a reload of the
    // list, which names nothing missing, shows none.
    await waitFor(() => expect(app.router.state.location.state.missing).toBeUndefined());
    expect(screen.getByText("2026-12/01-no-such-spec", { selector: "code" })).toBeDefined();
    // Once the list leaves the address, the notice is gone, and a way back to
    // the same address does not bring it back.
    fireEvent.change(screen.getByRole("searchbox"), { target: { value: "keys" } });
    await waitFor(() => expect(document.querySelector("[data-notice]")).toBeNull());
    fireEvent.change(screen.getByRole("searchbox"), { target: { value: "" } });
    await waitFor(() => expect(app.router.state.location.search).toEqual({}));
    expect(rows()).toEqual(listed.map((spec) => spec.id));
    expect(document.querySelector("[data-notice]")).toBeNull();
  });

  it("keeps its rows under one notice when a later reading fails, and drops the notice when one succeeds", async () => {
    const { app } = open("/");
    await screen.findByRole("heading", { level: 1, name: "Specifications" });
    serve({ "/api/project": project, "/api/specs": down });
    // A suspense query stays fresh for a second after a reading, so the
    // reading is made stale before the window gets the focus back.
    await act(() => app.queryClient.invalidateQueries({ refetchType: "none" }));
    act(() => {
      window.dispatchEvent(new Event("focus"));
    });
    expect(await notice("failure")).toBe(
      "The server does not answer. Run faber ui again, then read again.",
    );
    expect(rows()).toEqual(listed.map((spec) => spec.id));
    expect(document.querySelectorAll("[data-notice]")).toHaveLength(1);
    // The notice says to read again, and the bar has the control for it.
    serve({ "/api/project": project, "/api/specs": { specs: listed } });
    fireEvent.click(screen.getByRole("button", { name: "Read again" }));
    await waitFor(() => expect(document.querySelector("[data-notice]")).toBeNull());
    expect(app.router.state.location.pathname).toBe("/");
  });

  it("leads an address that names no page to the list, with a notice that names the address", async () => {
    const { app } = open("/nothing/here");
    expect(await notice("missing")).toBe(
      "No page at /nothing/here. Here are the specs of this project.",
    );
    expect(app.router.state.location.pathname).toBe("/");
    expect(rows()).toEqual(listed.map((spec) => spec.id));
  });

  it("replaces a previous notice when another unknown address leads to the same list", async () => {
    const { app } = open("/first");
    expect(await notice("missing")).toContain("/first");
    await waitFor(() => expect(app.router.state.location.state.nowhere).toBeUndefined());
    act(() => app.router.history.push("/second"));
    await waitFor(() =>
      expect(document.querySelector('[data-notice="missing"]')?.textContent).toContain("/second"),
    );
    await waitFor(() => expect(app.router.state.location.state.nowhere).toBeUndefined());
    expect(app.router.state.location.pathname).toBe("/");
    expect(await notice("missing")).not.toContain("/first");
    act(() => app.router.history.back());
    await waitFor(() => expect(document.querySelector("[data-notice]")).toBeNull());
  });

  it("says that the server does not answer when it never did, names faber ui, and reads again by its control", async () => {
    open("/", { "/api/project": down });
    expect(
      await screen.findByText("The server does not answer. Run faber ui again, then read again."),
    ).toBeDefined();
    serve({ "/api/project": project, "/api/specs": { specs: listed } });
    fireEvent.click(screen.getByRole("button", { name: "Read again" }));
    expect(await screen.findByRole("heading", { level: 1, name: "Specifications" })).toBeDefined();
    expect(rows()).toEqual(listed.map((spec) => spec.id));
  });

  it("reads the list again by its control when its first reading failed", async () => {
    open("/", { "/api/specs": down });
    expect(await notice("failure")).toBe(
      "The server does not answer. Run faber ui again, then read again.",
    );
    serve({ "/api/project": project, "/api/specs": { specs: listed } });
    fireEvent.click(screen.getByRole("button", { name: "Read again" }));
    await waitFor(() => expect(document.querySelector("[data-notice]")).toBeNull());
    expect(rows()).toEqual(listed.map((spec) => spec.id));
  });

  it("gives the message of the inspection when the project could not be read", async () => {
    open("/", { "/api/project": failing(500, ".faber.json: unexpected end of JSON input") });
    expect(
      await screen.findByText(
        "The specs could not be read: .faber.json: unexpected end of JSON input",
      ),
    ).toBeDefined();
  });
});

describe("the shell", () => {
  it("reads the address of the window when it has no history of its own", async () => {
    serve({ "/api/project": project, "/api/specs": { specs: listed } });
    window.history.replaceState(null, "", "/");
    const app = createApp();
    render(<Interface app={app} />);
    expect(await screen.findByRole("heading", { level: 1, name: "Specifications" })).toBeDefined();
    expect(app.router.state.location.pathname).toBe("/");
  });

  it("never reads a query twice after a failure", async () => {
    const { app, asked } = open("/", { "/api/specs": failing(500, "specs: permission denied") });
    expect(app.queryClient.getDefaultOptions().queries?.retry).toBe(false);
    expect(await notice("failure")).toBe("The specs could not be read: specs: permission denied");
    expect(screen.getByRole("banner")).toBeDefined();
    await act(async () => {});
    expect(asked.filter((path) => path === "/api/specs")).toHaveLength(1);
  });

  it("shares a single live project reading and changes the labels on refresh", async () => {
    const { app } = open("/?q=busy");
    await screen.findByRole("searchbox", { name: "Search by title or ID" });
    const query = app.queryClient.getQueryCache().find({ queryKey: ["project"] });
    expect(query?.getObserversCount()).toBe(1);
    serve({
      "/api/project": { name: "pedidos", language: "pt-BR" },
      "/api/specs": { specs: listed },
    });
    fireEvent.click(screen.getByRole("button", { name: "Read again" }));
    const filter = await screen.findByRole("searchbox", { name: "Buscar por título ou ID" });
    expect((filter as HTMLInputElement).value).toBe("busy");
    expect(screen.getByRole("banner").textContent).toContain("pedidos");
    expect(document.documentElement.lang).toBe("pt-BR");
    expect(query?.getObserversCount()).toBe(1);
  });

  it("writes the page in the language of the project", async () => {
    open("/", { "/api/project": { name: "pedidos", language: "pt-BR" } });
    expect(await screen.findByRole("heading", { level: 1, name: "Especificações" })).toBeDefined();
    expect(screen.getByRole("searchbox").getAttribute("placeholder")).toBe(
      "Buscar por título ou ID",
    );
    expect(document.documentElement.lang).toBe("pt-BR");
  });
});
