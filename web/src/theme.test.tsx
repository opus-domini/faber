import { createMemoryHistory } from "@tanstack/react-router";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it } from "vite-plus/test";
import { Interface, createApp } from "./app";
import { chosenTheme } from "./theme";
import { listed } from "./test-specs";
import { serve } from "./test-serve";

afterEach(cleanup);
beforeEach(() => {
  window.localStorage.clear();
  delete document.documentElement.dataset.theme;
});

async function open() {
  serve({ "/api/project": { name: "orders", language: "en" }, "/api/specs": { specs: listed } });
  const app = createApp(createMemoryHistory({ initialEntries: ["/?q=busy"] }));
  render(<Interface app={app} />);
  await screen.findByRole("heading", { level: 1, name: "Specs" });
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
    expect(chosenTheme()).toBe("dark");
    expect(app.router.state.location.search).toEqual({ q: "busy" });
    fireEvent.click(screen.getByRole("radio", { name: "System", hidden: true }));
    expect(document.documentElement.dataset.theme).toBeUndefined();
    expect(chosenTheme()).toBe("system");
  });

  it("reads a theme kept by an earlier visit, and System for anything else", () => {
    window.localStorage.setItem("faber.theme", "light");
    expect(chosenTheme()).toBe("light");
    window.localStorage.setItem("faber.theme", "sepia");
    expect(chosenTheme()).toBe("system");
  });
});
