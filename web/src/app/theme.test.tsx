import { createMemoryHistory } from "@tanstack/react-router";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";
import { Interface, createApp } from "./interface";
import { copy, goldens } from "../testing/test-goldens";
import { listed } from "../testing/test-specs";
import { serve } from "../testing/test-serve";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});
beforeEach(() => {
  window.localStorage.clear();
  delete document.documentElement.dataset.theme;
});

async function open() {
  serve({ "/api/project": { name: "orders", language: "en" }, "/api/specs": { specs: listed } });
  const app = createApp(createMemoryHistory({ initialEntries: ["/?q=busy"] }));
  render(<Interface app={app} />);
  await screen.findByRole("heading", { level: 1, name: "Specifications" });
  return app;
}

describe("Theme", () => {
  it("offers System, Light and Dark, and starts on System", async () => {
    await open();
    const choices = screen.getAllByRole("radio", { hidden: true }) as HTMLInputElement[];
    expect(choices.map((choice) => choice.closest("label")?.textContent)).toEqual([
      "System",
      "Light",
      "Dark",
    ]);
    expect(choices.map((choice) => choice.checked)).toEqual([true, false, false]);
  });

  it("sets the chosen theme, keeps it for the next visit and changes nothing else", async () => {
    const app = await open();
    fireEvent.click(screen.getByRole("radio", { name: "Dark", hidden: true }));
    expect(document.documentElement.dataset.theme).toBe("dark");
    expect(window.localStorage.getItem("faber.theme")).toBe("dark");
    expect(app.router.state.location.search).toEqual({ q: "busy" });
    fireEvent.click(screen.getByRole("radio", { name: "System", hidden: true }));
    expect(document.documentElement.dataset.theme).toBeUndefined();
  });

  it("keeps the applied choice across headers when storage refuses writes", async () => {
    const id = listed[0]!.id;
    window.localStorage.setItem("faber.theme", "light");
    document.documentElement.dataset.theme = "light";
    vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
      throw new DOMException("Storage denied");
    });
    await open();
    const selected = () => screen.getByRole("radio", { checked: true, hidden: true });
    expect(selected().getAttribute("value")).toBe("light");
    fireEvent.click(screen.getByRole("radio", { name: "Dark", hidden: true }));
    serve({
      [`/api/specs/${id}`]: { ...copy(goldens.rotate), id, title: "Busy" },
    });
    fireEvent.click(screen.getByText(listed[0]!.title));
    await screen.findAllByRole("heading", { level: 1, name: "Busy" });
    expect(document.documentElement.dataset.theme).toBe("dark");
    expect(window.localStorage.getItem("faber.theme")).toBe("light");
    expect(selected().getAttribute("value")).toBe("dark");
  });
});
