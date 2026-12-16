import { describe, expect, it, vi } from "vite-plus/test";
import { read } from "./api";
import { labels } from "./labels";
import { serve } from "./test-serve";

describe("a reading of the API", () => {
  it("gives the answer of the server", async () => {
    serve({ "/api/project": { name: "orders", language: "pt-BR" } });
    expect(await read("/api/project")).toEqual({ name: "orders", language: "pt-BR" });
  });

  it("gives the message the server wrote with a failure", async () => {
    vi.stubGlobal(
      "fetch",
      async () =>
        new Response(JSON.stringify({ error: "specs/2026-01: not a month" }), { status: 500 }),
    );
    await expect(read("/api/specs")).rejects.toThrow("specs/2026-01: not a month");
  });

  it("gives the status when the server wrote no message", async () => {
    vi.stubGlobal(
      "fetch",
      async () => new Response("<html>", { status: 502, statusText: "Bad Gateway" }),
    );
    await expect(read("/api/specs")).rejects.toThrow("502 Bad Gateway");
  });

  it("says that the server does not answer and names faber ui", async () => {
    vi.stubGlobal("fetch", async () => {
      throw new TypeError("Failed to fetch");
    });
    await expect(read("/api/specs")).rejects.toThrow(labels.unreachable);
    expect(labels.unreachable).toContain("faber ui");
  });
});
