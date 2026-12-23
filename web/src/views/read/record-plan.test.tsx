import { cleanup, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import type { Spec } from "../../api.gen";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";
import { mountPlan } from "./mount-plan";
import { outlineOf } from "./use-current-section";

afterEach(cleanup);

const { plan } = goldens.expire.records;

async function read(address = "plan", spec: Spec = goldens.expire) {
  const opened = openSpec(at(spec, `/read/${address}`), spec);
  await drawn();
  return opened;
}

const all = (selector: string) => [...document.querySelectorAll<HTMLElement>(selector)];

describe("the design of a plan in Read", () => {
  it("shows each part beside its role, at the line that declares it", async () => {
    await read();
    expect(
      all("[data-parts] > div").map((row) => [
        Number(row.dataset.line),
        row.querySelector("dt")!.textContent,
        row.querySelector("dd")!.textContent,
      ]),
    ).toEqual(plan.boundaries.map(({ line, name, text }) => [line, name, text]));
    expect(text("[data-parts] dt code")).toBe("internal/scheduler");
  });

  it("names the branch in the language of the interface, and keeps its value", async () => {
    await read();
    const branch = '[data-facts] [data-fact="Branch"]';
    expect(text(`${branch} dt`)).toBe("Branch");
    expect(text(`${branch} dd`).trim()).toBe("expire-stale-reservations, from main");
    expect(one("h2 + [data-facts]").contains(one(branch))).toBe(true);
  });

  it("lists the open risks as written", async () => {
    await read();
    const risk = one(`[data-rendered-of] > ul > li[data-line="${riskLine()}"]`);
    expect(risk.textContent).toBe("A slow database can delay a release past the next sweep.");
  });

  it("heads a milestone with its title, what it delivers and one way to its progress", async () => {
    await read();
    expect(ids("[data-milestone]", "data-milestone")).toEqual(plan.milestones.map(({ id }) => id));
    const head = '[data-milestone="M01"]';
    expect(text(`${head} h3`)).toBe("Release stale seats");
    expect(text(`${head} p`).trim()).toBe(plan.milestones[0]!.delivers!.text);
    expect(document.querySelector('[data-milestone="M02"] p')).toBeNull();
    expect(one("#read-plan-M01").getAttribute("href")).toBe(at(goldens.expire, "/plan?m=M01"));
    expect(one("#read-source-M01").getAttribute("href")).toBe(
      at(goldens.expire, `/read/plan?line=${plan.milestones[0]!.line}&source=true`),
    );
    // The items of a milestone share the link of its head. A final check has no head.
    expect(all('[id^="read-plan-M"]')).toHaveLength(plan.milestones.length);
    expect(all('[id^="read-plan-FINAL"]')).toHaveLength(plan.final.length);
  });

  it("names a group without the milestone above it, and says it in full aloud", async () => {
    await read();
    const groups = all('h4[data-group="M01"]');
    expect(groups.map((group) => group.textContent)).toEqual([
      "Tasks",
      "Validations",
      "Closure criteria",
    ]);
    expect(groups.map((group) => group.getAttribute("aria-label"))).toEqual([
      "M01 Tasks",
      "M01 Validations",
      "M01 Closure criteria",
    ]);
  });

  it("keeps the links that a part and a delivery hold", async () => {
    const spec = copy(goldens.expire);
    const record = spec.records.plan;
    for (const text of ["Bookings</strong> — ", "Delivers</strong> "]) {
      expect(record.html).toContain(text);
      record.html = record.html.replace(
        text,
        `${text}<span data-record-link="requirements.md">requirements.md</span> `,
      );
    }
    await read("plan", spec);
    for (const place of ["[data-parts] dd a", "[data-milestone] p a"]) {
      expect(one(place).getAttribute("href")).toBe(at(spec, "/read/requirements"));
    }
  });

  it("chooses the line of a part and the line of a delivery", async () => {
    await read(`plan?line=${plan.boundaries[1]!.line}`);
    await waitFor(() => expect(one("[data-parts] [data-chosen] dt").textContent).toBe("Bookings"));
    cleanup();
    await read(`plan?line=${plan.milestones[0]!.delivers!.line}`);
    await waitFor(() => expect(one("[data-milestone] p[data-chosen]")).not.toBeNull());
  });

  it("leaves a plan without a branch, a delivery or parts as it is", async () => {
    const spec = copy(goldens.expire);
    const record = spec.records.plan;
    record.branch = null;
    record.boundaries = [];
    for (const milestone of record.milestones) milestone.delivers = null;
    await read("plan", spec);
    expect(all("[data-parts], [data-fact=Branch], [data-milestone] p")).toHaveLength(0);
    expect(one(`li[data-line="${plan.branch!.line}"] strong`).textContent).toBe("Branch");
  });

  it("keeps the ID of a milestone in the outline", () => {
    expect(
      outlineOf(plan)
        .filter(({ text }) => /^M\d/.test(text))
        .map(({ text }) => text),
    ).toEqual(["M01: Release stale seats", "M02: Keep confirmed seats"]);
  });

  it("gives the markup back as it was", () => {
    const root = document.createElement("div");
    root.innerHTML = `<div class="record">${plan.html}</div>`;
    const markup = () => root.innerHTML.replace(/>\s+</g, "><");
    const before = markup();
    const restore: (() => void)[] = [];
    mountPlan(root, plan, restore);
    expect(markup()).not.toBe(before);
    for (const release of restore.reverse()) release();
    expect(markup()).toBe(before);
  });
});

function riskLine(): number {
  return plan.source.split("\n").findIndex((line) => line.startsWith("- A slow database")) + 1;
}
