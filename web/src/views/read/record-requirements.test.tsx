import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { serve } from "../../testing/test-serve";
import { at, drawn, english, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("requirements in Read", () => {
  it("previews one AC in place, links to its exact line and back to both declarations", async () => {
    const spec = goldens.expire;
    const { app } = openSpec(at(spec, "/read/requirements?line=19"), spec);
    await drawn();
    expect(ids("[data-requirement]", "data-requirement")).toEqual(["FR-01", "FR-02", "NFR-01"]);
    const first = "[data-requirement=FR-01]";
    expect(text(first + " [data-pill]")).toBe("FR-01");
    expect(text(first + " [data-requirement-body]").trim()).toBe(
      "Release the seat of a reservation unconfirmed for fifteen minutes.",
    );
    expect(one("[data-requirement][data-chosen]")).toBe(one(first));
    const link = one(first + " [aria-haspopup=dialog]");
    expect(link.getAttribute("href")).toBe(at(spec, "/read/requirements?line=26"));
    fireEvent.click(link);
    expect(app.router.state.location.search).toEqual({ line: 19 });
    expect(text("dialog[open] [data-phase=Then]")).toContain("its seat is free");
    expect(ids("dialog[open] a", "href")).toEqual(
      [26, 19, 22].map((n) => at(spec, "/read/requirements?line=" + n)),
    );
    fireEvent.click(one("dialog[open] a"));
    await waitFor(() => expect(one("[data-rendered-of] [data-chosen]").dataset.line).toBe("26"));
    expect(document.querySelector("dialog[open]")).toBeNull();
    const back = one("#requirement-AC-01-NFR-01");
    back.focus();
    fireEvent.click(back);
    await waitFor(() =>
      expect(one("[data-requirement][data-chosen]").dataset.requirement).toBe("NFR-01"),
    );
    expect(app.router.state.location.search).toEqual({ line: 22 });
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement).toBe(back));
  });

  it("keeps the linked titles in declaration order and the expanded group after a jump", async () => {
    const spec = goldens.expire;
    openSpec(at(spec, "/read/requirements"), spec, {
      "/api/project": { name: "demo", language: "pt-BR" },
    });
    await drawn();
    const toggle = one("[data-requirement=NFR-01] button");
    expect(text("[data-requirement=NFR-01] button")).toBe("2 critérios");
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(toggle);
    const list = "#" + toggle.getAttribute("aria-controls");
    expect(
      [...document.querySelectorAll(list + " a")].map((a) => a.getAttribute("aria-label")),
    ).toEqual(["AC-01 · Release stale seats", "AC-02 · Keep confirmed seats"]);
    fireEvent.click(one(list + " a:last-child"));
    expect(text("dialog[open] a")).toContain("Ler no documento");
    fireEvent.click(one("#preview-requirement-AC-02-FR-02"));
    await waitFor(() =>
      expect(one("[data-requirement][data-chosen]").dataset.requirement).toBe("FR-02"),
    );
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    fireEvent.click(toggle);
    expect(one(list).hidden).toBe(true);
  });

  it("leaves prose intact and retains code, tables and links within an unlinked requirement", async () => {
    const spec = copy(goldens.expire);
    const req = spec.records.requirements;
    req.html = req.html.replace(
      "</ul>",
      '<li data-line="23" data-requirement="NFR-20">NFR-20: Read <code>this</code> <span data-record-link="plan.md">plan</span>.<table data-line="24"><tbody><tr><td>FR-02: example</td></tr></tbody></table></li><li>FR-01: only prose</li></ul>',
    );
    req.requirement_lines["NFR-20"] = 23;
    openSpec(at(spec, "/read/requirements"), spec);
    await drawn();
    const item = "[data-requirement=NFR-20]";
    expect(text(item + " [data-requirement-links]")).toBe("No linked AC");
    expect(text(item + " [data-requirement-body] code")).toBe("this");
    expect(text(item + " td")).toBe("FR-02: example");
    expect(one(item + " a").getAttribute("href")).toBe(at(spec, "/read/plan"));
    expect(text(item + " + li")).toBe("FR-01: only prose");
    expect(document.querySelector(item + " + li [data-pill]")).toBeNull();
  });

  it("preserves source bytes and drops stale links when the snapshot becomes invalid", async () => {
    const spec = goldens.rotate;
    openSpec(at(spec, "/read/requirements?line=14"), spec);
    await drawn();
    fireEvent.click(one("#read-source"));
    await waitFor(() => expect(text("[data-source-of]")).toBe(spec.records.requirements.source));
    expect(one("[data-source-of] [data-chosen]").dataset.line).toBe("14");
    fireEvent.click(one("#read-rendered"));
    await waitFor(() => expect(text("[data-requirement=FR-01] [data-pill]")).toBe("FR-01"));
    fireEvent.click(one("#read-FR-01-to-AC-01"));
    fireEvent.click(one("dialog[open] tbody tr:last-child button"));
    expect(text("dialog[open] [data-phase=Then]")).toContain("new key");
    expect(text("[data-rendered-of] [data-phase=Then]")).toContain("<key>");
    const update = copy(spec);
    Object.assign(update.records.requirements, {
      state: "invalid",
      digest: "changed",
      criteria: [],
      requirement_lines: {},
      html: '<ul><li data-line="14">FR-01: Broken.</li></ul>',
    });
    serve({ "/api/project": english, [`/api/specs/${spec.id}`]: update });
    fireEvent.click(one("#read-again"));
    await waitFor(() => expect(text("[data-rendered-of]")).toBe("FR-01: Broken."));
    expect(document.querySelector("dialog[open], [data-requirement], [data-criterion]")).toBeNull();
  });
});
