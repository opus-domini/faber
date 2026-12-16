import { createMemoryHistory } from "@tanstack/react-router";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { Interface, createApp } from "./app";
import { serve } from "./test-serve";

afterEach(cleanup);

const project = { name: "orders", language: "en" };

function open(path: string) {
  const app = createApp(createMemoryHistory({ initialEntries: [path] }));
  render(<Interface app={app} />);
  return app;
}

describe("the shell", () => {
  it("opens the list of specs inside the frame, which names the project", async () => {
    const asked = serve({ "/api/project": project });
    open("/");
    expect(await screen.findByRole("heading", { level: 1, name: "Specs" })).toBeDefined();
    const brand = screen.getByRole("link", { name: "Faber" });
    expect(brand.getAttribute("href")).toBe("/");
    const header = brand.closest("header");
    expect(header?.textContent).toBe("Faberorders");
    expect(asked).toEqual(["/api/project"]);
  });

  it("reads the address of the window when it has no history of its own", async () => {
    serve({ "/api/project": project });
    window.history.replaceState(null, "", "/");
    const app = createApp();
    render(<Interface app={app} />);
    expect(await screen.findByRole("heading", { level: 1, name: "Specs" })).toBeDefined();
    expect(app.router.state.location.pathname).toBe("/");
  });

  it("never reads a query twice after a failure", async () => {
    const asked = serve({});
    const app = open("/");
    expect(app.queryClient.getDefaultOptions().queries?.retry).toBe(false);
    expect(await screen.findByText("no answer at /api/project")).toBeDefined();
    expect(asked).toEqual(["/api/project"]);
  });
});
