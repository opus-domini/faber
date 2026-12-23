import { act, cleanup, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import type { Spec } from "../../api.gen";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, ids, one, openSpec, text } from "../../testing/test-view";

afterEach(cleanup);

async function read(record: string, spec: Spec = goldens.expire) {
  const opened = openSpec(at(spec, `/read/${record}`), spec);
  await drawn();
  return opened;
}

// The names and the values of a strip of fields.
const fields = (strip: string) =>
  [...document.querySelectorAll(`${strip} dl > div`)].map((field) =>
    [...field.children].map((part) => part.textContent.trim()),
  );

describe("the fields under a title", () => {
  const strip = ".record > [data-facts]";

  it("state who approved a record, when and where, and leave no list behind", async () => {
    await read("requirements");
    expect(fields(strip)).toEqual([
      ["Track", "Standard (compact)"],
      ["Status", "Approved"],
      ["Decided by", "Ana Lima"],
      ["Date", "2026-12-15"],
      ["Source", "Planning notes (https://example.com/notes/15)"],
    ]);
    expect(ids(`${strip} [data-token]`, "data-token")).toEqual(["approved"]);
    expect(ids(`${strip} [data-tone]`, "data-tone")).toEqual(["grey"]);
    expect(one(strip).nextElementSibling?.tagName).toBe("H2");
    // A digest is for Faber alone.
    expect(text(".record")).not.toContain("sha256:");
  });

  it.each([
    ["reopened", "Reopened", "grey"],
    ["proposed", "Amendment proposed", "grey"],
    ["invalid", "Invalid", "red"],
  ])("show an approval that is %s, and what the file says in the title", async (...state) => {
    const [approval, label, tone] = state;
    const spec = copy(goldens.expire);
    spec.records.requirements.approval = approval;
    await read("requirements", spec);
    const { dataset, title, textContent } = one(`${strip} [data-fact="Status"] [data-token]`);
    expect([dataset.token, textContent, dataset.tone]).toEqual([approval, label, tone]);
    expect(title).toBe("Recorded value · approved");
    expect(fields(strip)).toHaveLength(5);
  });

  it("lead to the records that this one follows, at the line of each field", async () => {
    await read("execution?line=5");
    expect(ids(`${strip} a`, "href")).toEqual([
      at(goldens.expire, "/read/plan"),
      at(goldens.expire, "/read/requirements"),
    ]);
    await waitFor(() =>
      expect(one("[data-rendered-of] [data-chosen]").dataset.fact).toBe("Requirements"),
    );
  });

  it("keep the retired IDs written below them in their list", async () => {
    await read("requirements", goldens.rotate);
    expect(fields(strip)).toEqual([
      ["Track", "Standard (compact)"],
      ["Status", "Pending"],
    ]);
    expect(text(".record > [data-facts] + ul").trim()).toBe("Retired: IMP-04");
  });

  it("follow the language of the project and give the Markdown back", async () => {
    const { app } = openSpec(at(goldens.expire, "/read/requirements"), goldens.expire, {
      "/api/project": { name: "teste", language: "pt-BR" },
    });
    await drawn();
    expect(fields(strip).slice(0, 3)).toEqual([
      ["Trilha", "Padrão (compacta)"],
      ["Status", "Aprovado"],
      ["Decisão de", "Ana Lima"],
    ]);
    act(() => app.router.history.push(at(goldens.expire, "/read/requirements?source=1")));
    await waitFor(() => expect(text("[data-source-of]")).toContain("- **Status** approved\n"));
  });

  it("stay as written in a record Faber does not recognize", async () => {
    const spec = copy(goldens.expire);
    spec.records.requirements.state = "unrecognized";
    await read("requirements", spec);
    expect(document.querySelector("[data-facts]")).toBeNull();
    expect(text(".record > h1 + ul")).toContain("Status approved");
  });
});
