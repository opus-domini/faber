import { createMemoryHistory } from "@tanstack/react-router";
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import type { SpecRow } from "../../api.gen";
import { Interface, createApp } from "../../app/interface";
import { serve } from "../../testing/test-serve";
import { listed, summary } from "../../testing/test-specs";

afterEach(cleanup);

const project = { name: "orders", language: "en" };
function provide(specs: SpecRow[]) {
  serve({ "/api/project": project, "/api/specs": { specs } });
}
async function open(specs: SpecRow[], path = "/") {
  provide(specs);
  const app = createApp(createMemoryHistory({ initialEntries: [path] }));
  render(<Interface app={app} />);
  await screen.findByRole("table");
  return app.router;
}
function ids() {
  return [...document.querySelectorAll("tbody [data-spec]")].map((row) =>
    row.getAttribute("data-spec"),
  );
}
function choose(label: string, value: string) {
  fireEvent.click(screen.getByRole("combobox", { name: label }));
  fireEvent.click(screen.getByRole("option", { name: value }));
}
function sort(label: string) {
  fireEvent.click(within(screen.getByRole("columnheader", { name: label })).getByRole("button"));
}
const specs = Array.from({ length: 500 }, (_, i) => {
  const date = new Date(Date.UTC(2026, 11, 16 - i))
    .toISOString()
    .slice(0, 10)
    .replace(/-(\d\d)$/, "/$1");
  return { ...listed[0]!, id: date + "-spec-" + i, title: "Spec " + i };
});
const approved: SpecRow = {
  ...listed[0]!,
  id: "2026-12/13-secure",
  title: "Rotação de chaves",
  summary: summary({
    plan: true,
    items: { id: "", total: 2, marked: 2, reopenings: 0 },
    latest: 0,
    revision: "abcde12",
    verdict: "APPROVED",
    pending: true,
  }),
};
const blocked: SpecRow = {
  ...listed[0]!,
  id: "2026-11/11-lock",
  title: "Lock orders",
  summary: summary({
    plan: true,
    items: { id: "", total: 5, marked: 0, reopenings: 0 },
    latest: 0,
    revision: "fedcba2",
    verdict: "BLOCKED",
  }),
};

describe("the specification table", () => {
  it("orders all 500 dated IDs before paginating, and keeps a bounded number of rows", async () => {
    const router = await open(specs.toReversed());
    expect(ids()).toEqual(specs.slice(0, 10).map((s) => s.id));
    expect(screen.getByRole("columnheader", { name: "Date" }).getAttribute("aria-sort")).toBe(
      "descending",
    );
    expect(screen.getByRole("button", { name: "Previous page" }).hasAttribute("disabled")).toBe(
      true,
    );
    fireEvent.click(screen.getByRole("link", { name: "Page 50" }));
    await screen.findByText("491–500 of 500");
    expect(ids()).toEqual(specs.slice(-10).map((s) => s.id));
    expect(screen.getByRole("button", { name: "Next page" }).hasAttribute("disabled")).toBe(true);
    expect(router.state.location.search).toEqual({ page: 50 });
    sort("Date");
    await waitFor(() => expect(ids()[0]).toBe(specs[499]!.id));
    expect(screen.getByRole("columnheader", { name: "Date" }).getAttribute("aria-sort")).toBe(
      "ascending",
    );
    expect(router.state.location.search).toEqual({ dir: "asc" });
    choose("Rows per page", "25");
    await screen.findByText("1–25 of 500");
    fireEvent.click(screen.getByRole("button", { name: "Next page" }));
    await screen.findByText("26–50 of 500");
    expect(ids()[0]).toBe(specs[474]!.id);
    expect(ids()).toHaveLength(25);
    fireEvent.click(screen.getByRole("button", { name: "Previous page" }));
    await screen.findByText("1–25 of 500");
    choose("Go to page", "Page 10 of 20");
    await screen.findByText("226–250 of 500");
    fireEvent.change(screen.getByRole("searchbox"), { target: { value: "spec 499" } });
    await waitFor(() => expect(ids()).toEqual([specs[499]!.id]));
    expect(router.state.location.search).toEqual({ q: "spec 499", dir: "asc", size: 25 });
  });

  it("narrows by month, plan and review and keeps a previous approval visible while a review is pending", async () => {
    const router = await open([...listed, approved, blocked]);
    choose("Latest review", "Pending review");
    await waitFor(() => expect(ids()).toEqual([approved.id]));
    expect(screen.getByText("Approved", { selector: "td span" })).toBeDefined();
    expect(screen.getByRole("button", { description: "Pending re-evaluation" })).toBeDefined();
    choose("Latest review", "Approved");
    choose("Plan progress", "Complete");
    choose("Spec date", "December 2026");
    fireEvent.change(screen.getByRole("searchbox"), { target: { value: "CHAVES rotacao" } });
    await waitFor(() =>
      expect(router.state.location.search).toEqual({
        q: "CHAVES rotacao",
        month: "2026-12",
        plan: "complete",
        review: "approved",
      }),
    );
    expect(ids()).toEqual([approved.id]);
    choose("Latest review", "Not approved");
    await screen.findByText("No specifications match these filters.");
    fireEvent.click(screen.getByRole("link", { name: "Clear filters" }));
    await waitFor(() => expect(ids()).toHaveLength(5));
    expect(router.state.location.search).toEqual({});
    choose("Latest review", "Not approved");
    await waitFor(() => expect(ids()).toHaveLength(4));
    expect(ids()).not.toContain(approved.id);
    choose("Spec date", "November 2026");
    await waitFor(() => expect(ids()).toEqual([blocked.id, listed[2]!.id]));
    choose("Latest review", "Blocked");
    await waitFor(() => expect(ids()).toEqual([blocked.id]));
  });

  it("keeps a single verdict and lets the re-evaluation clock open the same details as the arrow", async () => {
    const changes = listed[0]!;
    await open([{ ...changes, summary: { ...changes.summary, pending: true } }, approved, blocked]);
    for (const spec of [changes, approved]) {
      const row = screen.getByRole("row", { name: new RegExp(spec.title) });
      expect(row.querySelectorAll(".spec-review [data-pill]")).toHaveLength(1);
      expect(row.querySelector("[data-verdict]")?.getAttribute("data-verdict")).toBe(
        spec.summary.verdict,
      );
      expect(within(row).getByRole("link").title).toBe(
        `${spec.id}\nRecorded verdict · ${spec.summary.verdict}`,
      );
      const toggle = within(row).getByRole("button", { description: "Pending re-evaluation" });
      fireEvent.click(row.querySelector('[data-icon="clock"]')!);
      expect(toggle.getAttribute("aria-expanded")).toBe("true");
      const details = document.getElementById(toggle.getAttribute("aria-controls")!)!;
      expect(details.textContent).toContain("Pending re-evaluation");
      expect(details.textContent).toContain(spec.summary.revision);
      fireEvent.click(toggle);
      expect(toggle.getAttribute("aria-expanded")).toBe("false");
    }
    const completed = screen.getByRole("row", { name: /Lock orders/ });
    expect(completed.querySelector('[data-icon="clock"]')).toBeNull();
  });

  it("shows a first pending review in words without attributing a verdict to it", async () => {
    await open([{ ...approved, summary: summary({ pending: true }) }, blocked], "/?review=pending");
    expect(ids()).toEqual([approved.id]);
    const row = screen.getByRole("row", { name: /Rotação de chaves/ });
    expect(within(row).getByText("Pending review")).toBeDefined();
    expect(row.querySelector("[data-verdict], [data-icon=clock]")).toBeNull();
  });

  it("keeps invalid execution distinct from missing plans and zero progress", async () => {
    const row = {
      ...listed[0]!,
      records: [
        { kind: "plan", state: "recognized" },
        { kind: "execution", state: "invalid" },
      ],
      summary: summary(),
    };
    await open([row, listed[1]!]);
    expect(screen.getByText("Progress unavailable")).toBeDefined();
    choose("Plan progress", "Progress unavailable");
    await waitFor(() => expect(ids()).toEqual([row.id]));
  });

  it("distinguishes missing plans and missing reviews from zero progress or changes requested", async () => {
    await open([...listed, approved, blocked]);
    choose("Plan progress", "Not started");
    await waitFor(() => expect(ids()).toEqual([blocked.id]));
    choose("Plan progress", "No plan");
    await waitFor(() => expect(ids()).toEqual([listed[1]!.id]));
    choose("Plan progress", "Progress unavailable");
    await waitFor(() => expect(ids()).toEqual([listed[2]!.id]));
    choose("Plan progress", "In progress");
    await waitFor(() => expect(ids()).toEqual([listed[0]!.id]));
    choose("Plan progress", "All plans");
    await waitFor(() => expect(ids()).toHaveLength(5));
    choose("Latest review", "Changes requested");
    await waitFor(() => expect(ids()).toEqual([listed[0]!.id]));
    choose("Latest review", "Not reviewed");
    await waitFor(() => expect(ids()).toEqual([listed[1]!.id, listed[2]!.id]));
  });

  it("orders by the marked proportion and keeps missing plans last in either direction", async () => {
    await open([listed[1]!, listed[0]!, approved, blocked]);
    sort("Plan progress");
    await waitFor(() =>
      expect(ids()).toEqual([blocked.id, listed[0]!.id, approved.id, listed[1]!.id]),
    );
    sort("Plan progress");
    await waitFor(() =>
      expect(ids()).toEqual([approved.id, listed[0]!.id, blocked.id, listed[1]!.id]),
    );
    sort("Title");
    await waitFor(() => expect(ids()[0]).toBe(listed[0]!.id));
    sort("Latest review");
    await waitFor(() =>
      expect(ids()).toEqual([approved.id, blocked.id, listed[0]!.id, listed[1]!.id]),
    );
  });

  it("corrects a stale deep link and moves to the last remaining page after a reread", async () => {
    const router = await open(specs, "/?page=400&size=50&sort=title");
    await screen.findByText("451–500 of 500");
    expect(router.state.location.search).toEqual({ page: 10, size: 50, sort: "title" });
    expect(ids()[0]).toBe(specs[450]!.id);
    provide(specs.slice(0, 51));
    fireEvent.click(screen.getByRole("button", { name: "Read again" }));
    await screen.findByText("51–51 of 51");
    expect(ids()).toEqual([specs[50]!.id]);
    expect(router.state.location.search).toEqual({ page: 2, size: 50, sort: "title" });
  });

  it("restores the table after browser navigation and changes order from the compact controls", async () => {
    const router = await open(specs, "/?page=3&dir=asc");
    choose("Sort by", "Title");
    await waitFor(() => expect(ids()[0]).toBe(specs[0]!.id));
    fireEvent.click(screen.getByRole("button", { name: "Descending" }));
    await waitFor(() => expect(ids()[0]).toBe(specs[499]!.id));
    act(() => router.history.back());
    await waitFor(() => expect(router.state.location.search).toEqual({ sort: "title" }));
    act(() => router.history.back());
    await waitFor(() => expect(ids()[0]).toBe(specs[479]!.id));
  });
});
