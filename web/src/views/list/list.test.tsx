import { createMemoryHistory } from "@tanstack/react-router";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { Interface, createApp } from "../../app/interface";
import { copy, goldens } from "../../testing/test-goldens";
import { listed } from "../../testing/test-specs";
import { serve } from "../../testing/test-serve";

afterEach(cleanup);

describe("the row of the list", () => {
  it("is chosen for the spec the reader opened last, once the reader comes back", async () => {
    const id = "2026-12/14-rotate-keys";
    serve({
      "/api/project": { name: "orders", language: "en" },
      "/api/specs": { specs: listed },
      [`/api/specs/${id}`]: { ...copy(goldens.rotate), id, title: "Rotate keys" },
    });
    render(<Interface app={createApp(createMemoryHistory({ initialEntries: ["/?q=rotate"] }))} />);
    await screen.findByRole("heading", { level: 1, name: "Specifications" });
    expect(document.querySelectorAll("[data-spec][data-chosen]")).toHaveLength(0);
    fireEvent.click(screen.getByText("Rotate keys"));
    await screen.findAllByRole("heading", { level: 1, name: "Rotate keys" });
    fireEvent.click(within(screen.getByRole("banner")).getByRole("link", { name: "Faber" }));
    await screen.findByRole("heading", { level: 1, name: "Specifications" });
    expect(
      [...document.querySelectorAll("[data-spec][data-chosen]")].map((row) =>
        row.getAttribute("data-spec"),
      ),
    ).toEqual([id]);
    cleanup();

    // A fresh router has neither the last highlighted row nor its filter.
    render(<Interface app={createApp(createMemoryHistory({ initialEntries: ["/"] }))} />);
    await screen.findByRole("heading", { level: 1, name: "Specifications" });
    expect(document.querySelector("[data-spec][data-chosen]")).toBeNull();
    expect(screen.getByRole("link", { name: "Faber" }).getAttribute("href")).toBe("/");
    expect(screen.getAllByRole("rowheader")).toHaveLength(listed.length);
  });
});
