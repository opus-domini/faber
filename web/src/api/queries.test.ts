import { describe, expect, it, vi } from "vite-plus/test";
import { Failed, read, serveCommand } from "./queries";
import { serve } from "../testing/test-serve";

async function failure(path: string): Promise<Failed> {
  try {
    await read(path);
  } catch (error) {
    if (error instanceof Failed) {
      return error;
    }
    throw error;
  }
  throw new Error(`${path} was read`);
}

describe("a reading of the API", () => {
  it("gives the answer of the server", async () => {
    serve({ "/api/project": { name: "orders", language: "pt-BR" } });
    expect(await read("/api/project")).toEqual({ name: "orders", language: "pt-BR" });
  });

  it("gives the message and the status the server wrote with a failure", async () => {
    vi.stubGlobal(
      "fetch",
      async () =>
        new Response(JSON.stringify({ error: "specs/2026-01: not a month" }), { status: 500 }),
    );
    const failed = await failure("/api/specs");
    expect([failed.message, failed.status, failed.unreachable]).toEqual([
      "specs/2026-01: not a month",
      500,
      false,
    ]);
  });

  it("gives the status when the server wrote no message", async () => {
    vi.stubGlobal(
      "fetch",
      async () => new Response("<html>", { status: 502, statusText: "Bad Gateway" }),
    );
    expect((await failure("/api/specs")).message).toBe("502 Bad Gateway");
  });

  it("tells a server that does not answer from one that failed", async () => {
    vi.stubGlobal("fetch", async () => {
      throw new TypeError("Failed to fetch");
    });
    const failed = await failure("/api/specs");
    expect([failed.unreachable, failed.status]).toEqual([true, 0]);
  });
});

describe("the command that serves a page again", () => {
  it("is faber ui on its own port, and names any other port the page came from", () => {
    expect(serveCommand("3100")).toBe("faber ui");
    expect(serveCommand("40123")).toBe("faber ui --port 40123");
    // A page on port 80 has no port in its address.
    expect(serveCommand("")).toBe("faber ui --port 80");
  });
});
