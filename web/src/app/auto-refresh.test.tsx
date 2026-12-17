import { createMemoryHistory } from "@tanstack/react-router";
import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vite-plus/test";
import { Interface, createApp } from "./interface";
import { goldens } from "../testing/test-goldens";
import { down, serve } from "../testing/test-serve";
import { listed } from "../testing/test-specs";
import { at, drawn, one, openSpec } from "../testing/test-view";

const project = { name: "orders", language: "en", branch: "team/orders", detached: "" };
const answers = { "/api/project": project, "/api/specs": { specs: listed } };

beforeEach(() => {
  vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.useRealTimers();
  localStorage.clear();
});

async function open() {
  const asked = serve(answers);
  const app = createApp(createMemoryHistory({ initialEntries: ["/?q=busy"] }));
  render(<Interface app={app} />);
  await drawn();
  return { app, asked };
}

function tick(ms: number) {
  return act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
}

function select(seconds: number) {
  fireEvent.click(screen.getByRole("combobox", { name: "Auto-refresh" }));
  fireEvent.click(
    screen.getByRole("option", { name: seconds ? `Every ${seconds} seconds` : "Off" }),
  );
}

it("refreshes the current list and checkout every 30 seconds without moving focus or changing filters", async () => {
  const { app } = await open();
  expect(one("[data-git-head]").textContent).toBe("team/orders");
  const filter = screen.getByRole("searchbox");
  filter.focus();
  const asked = serve({
    "/api/project": { ...project, branch: "", detached: "1234abcd" },
    "/api/specs": { specs: [{ ...listed[0], title: "Busy warehouse" }] },
  });
  await tick(29999);
  expect(asked).toEqual([]);
  await tick(1);
  expect(asked.toSorted()).toEqual(["/api/project", "/api/specs"]);
  await screen.findByText("Busy warehouse");
  expect(one("[data-git-head]").textContent).toBe("HEAD · 1234abcd");
  expect(document.activeElement).toBe(filter);
  expect(app.router.state.location.search).toEqual({ q: "busy" });
});

it("pauses in hidden tabs, applies a new interval, and keeps manual refresh when turned off", async () => {
  const { asked } = await open();
  const visibility = vi.spyOn(document, "visibilityState", "get").mockReturnValue("hidden");
  select(10);
  await tick(30000);
  expect(asked).toHaveLength(2);
  visibility.mockReturnValue("visible");
  await tick(9999);
  expect(asked).toHaveLength(2);
  await tick(1);
  expect(asked).toHaveLength(4);
  select(0);
  cleanup();
  const reopened = await open();
  await tick(120000);
  expect(reopened.asked).toHaveLength(2);
  fireEvent.click(one("#read-again"));
  await waitFor(() => expect(reopened.asked).toHaveLength(4));
});

it("leaves the last good reading on a failed refresh, then recovers on the next interval", async () => {
  localStorage.setItem("faber.refreshSeconds", "1");
  await open();
  const time = one("[data-read-at]").dataset.readAt;
  const asked = serve({ "/api/project": down, "/api/specs": down });
  await tick(30000);
  expect(asked).toHaveLength(2);
  await screen.findByText(/The server does not answer/);
  expect(one("[data-read-at]").dataset.readAt).toBe(time);
  expect(document.querySelector("[data-git-head]")).toBeNull();
  expect(one("[data-spec]").dataset.spec).toBe(listed[0]!.id);
  serve(answers);
  await tick(30000);
  await waitFor(() => expect(document.querySelector("[data-notice]")).toBeNull());
  expect(one("[data-git-head]").textContent).toBe(project.branch);
});

it("only polls the opened spec and the project and works without storage or Git", async () => {
  vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
    throw new DOMException();
  });
  vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
    throw new DOMException();
  });
  const spec = goldens.expire;
  const { asked } = openSpec(at(spec), spec, {
    "/api/project": { ...project, branch: "" },
  });
  await drawn();
  expect(document.querySelector("[data-git-head]")).toBeNull();
  expect(one("header").textContent).toContain(project.name);
  expect(one("header code").textContent).toBe(spec.id);
  select(60);
  await tick(59999);
  expect(asked).toHaveLength(2);
  await tick(1);
  expect(asked.slice(2).toSorted()).toEqual(["/api/project", `/api/specs/${spec.id}`]);
});
