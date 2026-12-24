import { cleanup } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import type { Spec } from "../../api.gen";
import { copy, goldens } from "../../testing/test-goldens";
import { at, drawn, one, openSpec, text } from "../../testing/test-view";
import { mountResearch } from "./mount-research";
import { mountRow, type RowTarget } from "./mount-row";
import { outlineOf } from "./use-current-section";
import { resolveRecordLink } from "./use-record-links";

afterEach(cleanup);

const { rotate } = goldens;
const { research } = rotate.records;

async function read(spec: Spec = rotate, rest = "", answers = {}) {
  openSpec(at(spec, `/read/research${rest}`), spec, answers);
  await drawn();
}

// shown is the text of a part without the hints that stand hidden in its links.
function shown(part: Element): string {
  const copied = part.cloneNode(true) as Element;
  for (const hint of copied.querySelectorAll("[popover]")) hint.remove();
  return copied.textContent.replace(/\s+/g, " ").trim();
}

const row = (id: string) => one(`[data-requirement="${id}"]`);
const parts = (id: string) => [...row(id).children].map(shown);

describe("a research in Read", () => {
  it("opens with when it read the project and the question it answers", async () => {
    await read();
    expect(shown(one('[data-fact="Examined"]'))).toBe("Examined2026-12-13 · 65d2842");
    expect(text("[data-question]")).toBe("How often should we change the key that signs sessions?");
    expect(shown(one("[data-limits]"))).toContain("Not covered");
    expect([...document.querySelectorAll("[data-limits] li")].map(shown)).toEqual([
      "Nothing ran under production load.",
      "The mobile client was read and not run.",
    ]);
    // The list of the answer keeps its own lines alone.
    expect([...document.querySelectorAll("ul[data-line='12'] > li")].map(shown)).toEqual([
      "A leaked key is found after eleven days on average.",
      "Each change costs one restart.",
    ]);
  });

  it("says so when it states no limit", async () => {
    const spec = copy(rotate);
    const { research } = spec.records;
    research.html = research.html.replaceAll("<strong>Limit</strong> ", "");
    await read(spec);
    expect(shown(one("[data-limits] li"))).toBe("This research states no limit.");
  });

  it("takes only a line that opens with the word for a limit", async () => {
    const spec = copy(rotate);
    const { research } = spec.records;
    const [first] = research.html.match(/<li[^>]*>\s*<p[^>]*><strong>Limit<\/strong>/) ?? [];
    expect(first).toBeDefined();
    research.html = research.html
      .replace(first!, `<li><p>Never cross the <strong>Limit</strong> of it.</p></li>${first}`)
      .replace(/(<h2[^>]*>2\. )/, "<hr>$1");
    await read(spec);
    expect([...document.querySelectorAll("[data-limits] li")].map(shown)).toEqual([
      "Nothing ran under production load.",
      "The mobile client was read and not run.",
    ]);
    expect(document.body.textContent).toContain("Never cross the Limit of it.");
  });

  it("keeps a block that follows a title out of it", async () => {
    const spec = copy(rotate);
    const { research } = spec.records;
    const line = research.html.match(/<strong>Reject<\/strong>[^<]*/)![0];
    research.html = research.html.replace(line, `${line}<pre><code>one key</code></pre>`);
    await read(spec);
    expect(shown(row("REC-05").querySelector("[data-point-title]")!)).toBe(
      "One key for each guest",
    );
    expect(row("REC-05").querySelector("pre")).not.toBeNull();
  });

  it("gives each point its word, its title, what it rests on and what answers it", async () => {
    await read();
    expect(parts("REC-01")).toEqual([
      "REC-01Fix",
      "No job changes the key keys.go:41 reads it once, at the start.",
      "Rests onREF-01Answered byFR-01requirements.md L15",
    ]);
    expect(parts("REC-02")[2]).toBe("Rests onREF-01REF-02No item answers it yet");
    expect(parts("REC-04")).toEqual([
      "REC-04Open",
      "Who changes the key after a leak?",
      "No item answers it yet",
    ]);
    expect(parts("REC-05")).toEqual(["REC-05Reject", "One key for each guest", ""]);
    const amber = ["REC-01", "REC-02", "REC-03", "REC-04", "REC-05"].filter((id) =>
      row(id).querySelector("[data-pill]")!.className.includes("warning"),
    );
    expect(amber).toEqual(["REC-02", "REC-04"]);
  });

  it("gives each source the points that use it", async () => {
    await read();
    expect(parts("REF-02")).toEqual([
      "REF-02",
      "Key management (https://example.com/keys), third edition.",
      "Used byREC-02REC-03",
    ]);
  });

  it("speaks the language of the interface, and keeps what the author wrote", async () => {
    await read(rotate, "", { "/api/project": { name: "chaves", language: "pt-BR" } });
    expect(parts("REC-04")[0]).toBe("REC-04Em aberto");
    expect(shown(one("[data-limits] h3"))).toBe("Não coberto");
    expect(shown(row("REC-05").children[1]!)).toBe("One key for each guest");
  });

  it("explains its two kinds of ID", async () => {
    await read();
    expect([...document.querySelectorAll("#read-legend dt [data-pill]")].map(shown)).toEqual([
      "REC",
      "REF",
    ]);
  });

  it("is the target of a link that another record writes", () => {
    const { records } = rotate;
    const target = (label: string) =>
      resolveRecordLink(records, "requirements", label, "research.md");
    expect(target("REC-04")).toEqual({ record: "research", line: 32, id: "REC-04" });
    expect(target("REF-02, REF-01")).toEqual({ record: "research", line: 38, id: "REF-02" });
    expect(target("REC-09")).toEqual({ record: "research" });
    expect(target("the study")).toEqual({ record: "research" });
    for (const dest of ["./research.md", "research.md#rec-04", "./research.md#rec-04"]) {
      expect(resolveRecordLink(records, "requirements", "REC-04", dest)?.id).toBe("REC-04");
    }
  });

  it("counts the points and the sources beside their headings", () => {
    expect(outlineOf(research).map(({ text, items }) => [text, items])).toEqual([
      ["1. Answer", 0],
      ["2. Recommendations and Open Points", 5],
      ["The job", 2],
      ["The rest", 3],
      ["3. Sources", 2],
      ["4. Evidence", 0],
    ]);
  });

  it("gives its markup back as it was, whatever closes the answer", () => {
    const only = research.html.replace(/<li data-line="12">[^]*?<\/li>\s*<li[^]*?<\/li>/, "");
    const prose = research.html.replace(/<ul data-line="12">[^]*?<\/ul>/, "");
    for (const html of [research.html, only, prose]) {
      const root = document.createElement("div");
      root.innerHTML = `<div class="record">${html}</div>`;
      const before = root.innerHTML.replace(/>\s+</g, "><");
      const restore: (() => void)[] = [];
      const rows = new Map<string, RowTarget>();
      for (const item of root.querySelectorAll<HTMLElement>("li[data-requirement]")) {
        mountRow(item, item.dataset.requirement!, rows, item.dataset.requirement!, restore);
      }
      mountResearch(root, research, rows, restore);
      expect(root.querySelector("[data-point-title]")).not.toBeNull();
      expect(root.querySelector("[data-limits] li")).not.toBeNull();
      for (const release of restore.reverse()) release();
      expect(root.innerHTML.replace(/>\s+</g, "><")).toBe(before);
    }
  });
});
