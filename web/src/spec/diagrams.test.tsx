import { cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vite-plus/test";
import { copy, goldens } from "../testing/test-goldens";
import { serve } from "../testing/test-serve";
import { at, drawn, english, one, openSpec, text } from "../testing/test-view";

// jsdom has no canvas. Let Mermaid use its built-in text metrics here.
beforeEach(() => {
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(null);
});

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

it("keeps a diagram at its line across a refresh and removes it when the passage changes", async () => {
  const spec = copy(goldens.expire);
  spec.records.requirements.html =
    '<pre data-line="7"><code class="language-mermaid">flowchart LR\nHost --&gt; Party</code></pre>';
  openSpec(at(spec, "/read/requirements?line=8"), spec);
  await drawn();
  const image = await waitFor(() => one("pre[data-chosen] [data-diagram] img"));
  expect(decodeURIComponent(image.getAttribute("src")!)).toContain("Host");
  fireEvent.click(one('[aria-label="Zoom in"]'));
  expect(text('[aria-label="Reset zoom"]')).toBe("125%");

  const update = copy(spec);
  update.title = "Revised reservations";
  serve({ "/api/project": english, [`/api/specs/${spec.id}`]: update });
  fireEvent.click(one("#read-again"));
  await waitFor(() => expect(document.title).toContain(update.title));
  expect(one("pre[data-chosen] img")).toBe(image);
  expect(text('[aria-label="Reset zoom"]')).toBe("125%");

  update.records.requirements.html = '<p data-line="7">Revised explanation</p>';
  serve({ "/api/project": english, [`/api/specs/${spec.id}`]: update });
  fireEvent.click(one("#read-again"));
  await waitFor(() => expect(text("p[data-chosen]")).toBe("Revised explanation"));
  expect(document.querySelector("[data-diagram]")).toBeNull();
});

it("shows the original code on image failure in an Overview passage", async () => {
  const spec = copy(goldens.expire);
  spec.purpose.html = '<pre><code class="language-Mermaid">graph TD\nA --&gt; B</code></pre>';
  openSpec(at(spec), spec);
  await drawn();
  const image = await waitFor(() => one("[data-diagram] img"));
  fireEvent.error(image);
  expect(document.querySelector("[data-diagram]")).toBeNull();
  expect(text("pre code")).toBe("graph TD\nA --> B");
  expect(text("pre")).toContain("Showing the source");
});
