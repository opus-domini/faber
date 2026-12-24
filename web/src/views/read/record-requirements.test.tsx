import { act, cleanup, fireEvent, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { copy, goldens } from "../../testing/test-goldens";
import { serve } from "../../testing/test-serve";
import { at, drawn, english, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

describe("requirements in Read", () => {
  it("previews one AC in place, links to its exact line and back to both declarations", async () => {
    const spec = goldens.expire;
    const { app } = openSpec(at(spec, "/read/requirements?line=26"), spec);
    await drawn();
    expect(ids("[data-requirement]", "data-requirement")).toEqual([
      "FR-01",
      "FR-02",
      "NFR-01",
      "IMP-01",
      "IMP-02",
    ]);
    const first = "[data-requirement=FR-01]";
    expect(text(first + " [data-pill]")).toBe("FR-01");
    expect(text(first + " [data-requirement-body]").trim()).toBe(
      "Release the seat of a reservation unconfirmed for fifteen minutes.",
    );
    expect(one("[data-requirement][data-chosen]")).toBe(one(first));
    const link = one(first + " [aria-haspopup=dialog]");
    expect(link.getAttribute("href")).toBe(at(spec, "/read/requirements?line=33"));
    expect(text("#" + link.getAttribute("aria-describedby"))).toBe(
      "Covered by Release stale seats",
    );
    expect(link.hasAttribute("title")).toBe(false);
    fireEvent.click(link);
    expect(app.router.state.location.search).toEqual({ line: 26 });
    expect(text("dialog[open] [data-phase=Then]")).toContain("its seat is free");
    expect(ids("dialog[open] a", "href")).toEqual(
      [33, 26, 29].map((n) => at(spec, "/read/requirements?line=" + n)),
    );
    fireEvent.click(one("dialog[open] a"));
    await waitFor(() => expect(one("[data-rendered-of] [data-chosen]").dataset.line).toBe("33"));
    expect(document.querySelector("dialog[open]")).toBeNull();
    const back = one("#requirement-AC-01-NFR-01");
    back.focus();
    fireEvent.click(back);
    await waitFor(() =>
      expect(one("[data-requirement][data-chosen]").dataset.requirement).toBe("NFR-01"),
    );
    expect(app.router.state.location.search).toEqual({ line: 29 });
    act(() => app.router.history.back());
    await waitFor(() => expect(document.activeElement).toBe(back));
  });

  it("shows all linked IDs in declaration order and previews each one directly", async () => {
    const spec = goldens.expire;
    openSpec(at(spec, "/read/requirements"), spec, {
      "/api/project": { name: "demo", language: "pt-BR" },
    });
    await drawn();
    const list = "[data-requirement=NFR-01] [data-requirement-links]";
    const links = [...document.querySelectorAll(list + " a")];
    expect(links.map((link) => link.textContent)).toEqual(["AC-01", "AC-02", "IMP-01"]);
    expect(links.map((link) => text("#" + link.getAttribute("aria-describedby")))).toEqual([
      "Coberto por Release stale seats",
      "Coberto por Keep confirmed seats",
      "Origem de Scheduler — The sweep runs every minute. A slow database delays it.",
    ]);
    expect(document.querySelector(list + " button")).toBeNull();
    fireEvent.click(one("#read-NFR-01-to-AC-02"));
    expect(text("dialog[open] [data-pill]")).toBe("AC-02");
    expect(text("dialog[open] a")).toContain("Ler no documento");
    expect(text("#preview-requirement-AC-02-FR-02-title")).toContain("Cobre · Requisito funcional");
    expect(text("#requirement-AC-02-NFR-01-title")).toContain("Cobre · Requisito não funcional");
    fireEvent.click(one("#preview-requirement-AC-02-FR-02"));
    await waitFor(() =>
      expect(one("[data-requirement][data-chosen]").dataset.requirement).toBe("FR-02"),
    );
    expect(one("#read-NFR-01-to-AC-02")).toBe(links[1]);
  });

  it("uses the same requirement descriptions in the record and its dialog", async () => {
    const spec = goldens.expire;
    openSpec(at(spec, "/read/requirements"), spec);
    await drawn();
    fireEvent.click(one("#read-FR-01-to-AC-01"));
    for (const [id, kind] of [
      ["FR-01", "Functional"],
      ["NFR-01", "Non-functional"],
    ]) {
      const href = "#requirement-AC-01-" + id;
      const detail = text(href + "-title");
      expect(detail).toBe(
        `Covers · ${kind} requirement ${text(`[data-requirement=${id}] [data-requirement-body]`).trim()}`,
      );
      const preview = "#preview-requirement-AC-01-" + id;
      expect(text(preview + "-title")).toBe(detail);
      expect(one(preview).getAttribute("aria-describedby")).toBe(preview.slice(1) + "-title");
      expect(one(href).getAttribute("aria-describedby")).toBe(href.slice(1) + "-title");
    }
  });

  it("gives the folded rules of a criterion one list in the record and another in its dialog", async () => {
    const spec = copy(goldens.expire);
    const { rules, criteria } = spec.records.requirements;
    for (const id of ["FR-31", "FR-32", "FR-33"]) {
      rules[id] = { line: 9, text: id };
      criteria[0]!.requirements.push(id);
    }
    openSpec(at(spec, "/read/requirements"), spec);
    await drawn();
    fireEvent.click(one("#read-FR-01-to-AC-01"));
    const counts = [...document.querySelectorAll('[id$="AC-01-to-covers-list-count"]')];
    expect(counts).toHaveLength(2);
    for (const count of counts) {
      const lists = document.querySelectorAll(`[id="${count.getAttribute("popovertarget")}"]`);
      expect(lists).toHaveLength(1);
      expect(lists[0]!.closest("dialog")).toBe(count.closest("dialog"));
    }
  });

  it("leaves prose intact and retains code, tables and links within an unlinked requirement", async () => {
    const spec = copy(goldens.expire);
    const req = spec.records.requirements;
    req.html = req.html.replace(
      "</ul>",
      '<li data-line="23" data-requirement="NFR-20">NFR-20: Read <code>this</code> <span data-record-link="plan.md">plan</span>.<table data-line="24"><tbody><tr><td>FR-02: example</td></tr></tbody></table></li><li>FR-01: only prose</li></ul>',
    );
    req.rules["NFR-20"] = { line: 23, text: "Read `this` plan." };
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
      rules: {},
      html: '<ul><li data-line="13">FR-01: Broken.</li></ul>',
    });
    serve({ "/api/project": english, [`/api/specs/${spec.id}`]: update });
    fireEvent.click(one("#read-again"));
    await waitFor(() => expect(text("[data-rendered-of]")).toBe("FR-01: Broken."));
    expect(document.querySelector("dialog[open], [data-requirement], [data-criterion]")).toBeNull();
  });
});

it("keeps responses, their rule links and the criterion dialog attached to the risk", async () => {
  const spec = copy(goldens.expire);
  const req = spec.records.requirements;
  req.scope = [
    { id: "G-01", kind: "G", line: 12, text: "Free seats.", responses: [] },
    { id: "NG-01", kind: "NG", line: 13, text: "No alerts.", responses: [] },
    {
      id: "RISK-01",
      kind: "RISK",
      line: 38,
      text: "The clock drifts.",
      responses: [
        { kind: "Mitigation", line: 39, text: "Read the **clock**.", targets: ["FR-01", "NFR-01"] },
        { kind: "Mitigation", line: 40, text: "Allow retries.", targets: [] },
        { kind: "Check", line: 41, text: "Wait.", targets: ["AC-01"] },
      ],
    },
  ];
  req.scope_links = {
    "G-01": [{ relation: "Supported by", id: "FR-01", line: 19 }],
    "FR-01": [
      { relation: "Supports", id: "G-01", line: 19 },
      { relation: "Mitigates", id: "RISK-01", line: 39 },
    ],
    "AC-01": [{ relation: "Checks", id: "RISK-01", line: 41 }],
  };
  req.html =
    req.html.replace("FR-01: Release", "FR-01 (G-01): Release") +
    `<ul>
    <li data-line="12" data-requirement="G-01">G-01: Free seats.</li>
    <li data-line="13" data-requirement="NG-01">NG-01: No alerts.</li>
    <li data-line="38" data-requirement="RISK-01"><p>RISK-01: The clock drifts.</p><ul>
      <li data-line="39"><p>Mitigation (FR-01, NFR-01): Read the <strong>clock</strong>.</p></li>
      <li data-line="40">Mitigation: Allow retries.</li>
      <li data-line="41">Check (AC-01): Wait.</li>
    </ul></li></ul>`;
  const { app } = openSpec(at(spec, "/read/requirements"), spec, {
    "/api/project": { name: "demo", language: "pt-BR" },
  });
  await drawn();
  expect(text("[data-requirement=FR-01] [data-requirement-body]")).not.toContain("G-01");
  expect(text("[data-requirement=NG-01] [data-requirement-links]")).toBe("");
  expect(text("#read-G-01-to-FR-01-title")).toContain("Atendido por Release");
  expect(text("#read-FR-01-to-G-01-title")).toBe("Contribui para Free seats.");
  expect(text("#read-AC-01-to-RISK-01-title")).toBe("Verifica The clock drifts.");
  expect(ids("[data-response]", "data-response")).toEqual(["Mitigation", "Mitigation", "Check"]);
  expect(text("[data-response] strong")).toBe("clock");
  expect(text("[data-response][data-line='40']")).toContain("Mitigação");
  expect(ids("[data-response] a", "id")).toEqual([
    "read-RISK-01-39-to-FR-01",
    "read-RISK-01-39-to-NFR-01",
    "read-RISK-01-41-to-AC-01",
  ]);
  fireEvent.click(one("#read-RISK-01-41-to-AC-01"));
  expect(text("dialog[open] [data-pill]")).toBe("AC-01");
  fireEvent.click(one("dialog[open] a"));
  await waitFor(() => expect(app.router.state.location.search).toEqual({ line: 33 }));
  const back = one("#read-AC-01-to-RISK-01");
  back.focus();
  fireEvent.click(back);
  await waitFor(() =>
    expect(one("[data-requirement][data-chosen]").dataset.requirement).toBe("RISK-01"),
  );
  act(() => app.router.history.back());
  await waitFor(() => expect(document.activeElement).toBe(back));
  fireEvent.click(one("#read-source-RISK-01"));
  await waitFor(() => expect(one("[data-source-of] [data-chosen]").dataset.line).toBe("38"));
});

describe("impact links in Read", () => {
  it("preserves Markdown and follows both directions through a task without a criterion", async () => {
    const spec = goldens.expire;
    openSpec(at(spec, "/read/requirements?line=44"), spec);
    await drawn();
    const row = "[data-requirement=IMP-01]";
    expect(text(row + " [data-requirement-body] strong")).toBe("Scheduler");
    expect(text(row + " [data-requirement-body]").trim()).toBe(
      "Scheduler — The sweep runs every minute. A slow database delays it.",
    );
    expect(text("#read-IMP-01-to-FR-01-title")).toContain("Source rule");
    expect(text("#read-FR-01-to-IMP-01-title")).toContain("Source of");
    expect(text("#read-IMP-01-to-DEC-01-title")).toContain("Affected by");
    expect(text("#read-DEC-01-to-IMP-01-title")).toContain("Affects");
    expect(text('[id="read-IMP-01-to-M01.TASK01-title"]')).toBe(
      "Addressed by · plan.md L47 Add the sweep",
    );
    expect(text("[data-requirement=IMP-02] [data-response-state]")).toBe("No planned response");
    expect(one("#read-trace-IMP-02").getAttribute("href")).toBe(at(spec, "/trace?impact=IMP-02"));
    fireEvent.click(one('[id="read-IMP-01-to-M01.TASK01"]'));
    await waitFor(() => expect(one("[data-requirement][data-chosen]").dataset.line).toBe("47"));
    expect(text("[data-requirement-body]").trim()).toBe("Add the sweep");
    expect(text('[id="read-M01.TASK01-to-IMP-01-title"]')).toContain(
      "Addresses · requirements.md L44 Scheduler",
    );
    fireEvent.click(one('[id="read-M01.TASK01-to-IMP-01"]'));
    await waitFor(() => expect(one("[data-requirement][data-chosen]").dataset.line).toBe("44"));
    fireEvent.click(one("#read-source-IMP-01"));
    await waitFor(() =>
      expect(text("[data-source-of] [data-chosen]")).toContain(
        "- IMP-01 (FR-01, NFR-01): **Scheduler**",
      ),
    );
    expect(text("[data-source-of]")).toBe(spec.records.requirements.source);
  });

  it("withholds nonexistent source lines while showing a read failure in both views", async () => {
    const spec = copy(goldens.rotate);
    const plan = spec.records.plan;
    plan.state = "unreadable";
    plan.diagnostics.push({ line: 1, code: "unreadable", message: "The file cannot be read." });
    spec.records.requirements.impact_plan = "unreadable";
    openSpec(at(spec, "/read/plan?line=1&source=true"), spec);
    await drawn();
    expect(text("[data-body=plan]")).toContain("The file cannot be read.");
    expect(
      document.querySelector(
        "#read-source,[data-source-of],[data-notice=missing],[data-body=plan] [data-line]",
      ),
    ).toBeNull();
    fireEvent.click(one("#sources-button"));
    expect(
      document.querySelector("[data-source=plan] [data-digest], [data-source=plan] [data-lines]"),
    ).toBeNull();
    expect(one("[data-source=plan] [data-diagnostic]").getAttribute("href")).toBe(
      at(spec, "/read/plan"),
    );
  });
});
