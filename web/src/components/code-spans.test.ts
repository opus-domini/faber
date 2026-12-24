import { describe, expect, it } from "vite-plus/test";
import { passages, pieces, plain, spans } from "./code-spans";

describe("the code spans of a text", () => {
  it("draw each span between backticks as code and keep the rest as text", () => {
    expect(spans("Run `make ci-fast` and `make test-ui`.")).toEqual([
      { code: false, text: "Run " },
      { code: true, text: "make ci-fast" },
      { code: false, text: " and " },
      { code: true, text: "make test-ui" },
      { code: false, text: "." },
    ]);
  });

  it("close a run only with a run of the same length", () => {
    expect(spans("A ``code with ` inside`` here")).toEqual([
      { code: false, text: "A " },
      { code: true, text: "code with ` inside" },
      { code: false, text: " here" },
    ]);
  });

  it("strip one space on each side when both sides have one, as CommonMark does", () => {
    expect(spans("`` `x` ``")).toEqual([{ code: true, text: "`x`" }]);
    expect(spans("`  `")).toEqual([{ code: true, text: "  " }]);
    expect(spans("` a`")).toEqual([{ code: true, text: " a" }]);
  });

  it("leave a run that nothing closes as text", () => {
    expect(spans("an `open run")).toEqual([{ code: false, text: "an `open run" }]);
    expect(spans("``a`")).toEqual([{ code: false, text: "``a`" }]);
    expect(spans("")).toEqual([]);
  });

  it("drop the backslash of an escaped character, but for one inside code", () => {
    expect(passages("see \\<b> and \\`x\\`, `a\\*b` C:\\dir")).toEqual([
      {
        strong: false,
        spans: [
          { code: false, text: "see <b> and `x`, " },
          { code: true, text: "a\\*b" },
          { code: false, text: " C:\\dir" },
        ],
      },
    ]);
    expect(passages("**a\\_b** \\*\\*")).toEqual([
      { strong: true, spans: [{ code: false, text: "a_b" }] },
      { strong: false, spans: [{ code: false, text: " **" }] },
    ]);
  });

  it("give the text of a link, but for one inside code", () => {
    expect(
      plain('Takes up [REC-01](research.md), [`keys.go`](../keys.go) (see [a\\]b](x "t")).'),
    ).toBe("Takes up REC-01, keys.go (see a]b).");
    expect(plain("`[x](y)` and \\[x](y) and ``a ` [x](y)``")).toBe(
      "[x](y) and [x](y) and a ` [x](y)",
    );
    expect(plain("a list[0](n) and [open")).toBe("a list0 and [open");
  });

  it("lose their marks where nothing can draw them", () => {
    expect(plain("Run `make ci-fast` **twice** on \\<main>")).toBe(
      "Run make ci-fast twice on <main>",
    );
    expect(plain("")).toBe("");
  });

  it("keep markup as text, inside a span and out of one", () => {
    expect(spans("<b>x</b> `<script>`")).toEqual([
      { code: false, text: "<b>x</b> " },
      { code: true, text: "<script>" },
    ]);
  });

  it("read a line end inside a span as a space", () => {
    expect(spans("`a\nb`")).toEqual([{ code: true, text: "a b" }]);
  });
});

describe("the pieces of a code span", () => {
  it("end at a space or after a slash that closes a part of a path, as the server splits them", () => {
    expect(pieces("internal/ui/render.go")).toEqual(["internal/", "ui/", "render.go"]);
    expect(pieces("/specs/2026-12/15-serve-spec-interface")).toEqual([
      "/specs/",
      "2026-12/",
      "15-serve-spec-interface",
    ]);
    expect(pieces("docs/")).toEqual(["docs/"]);
    expect(pieces("a//b")).toEqual(["a//", "b"]);
    expect(pieces("two  spaces / here")).toEqual(["two", "  ", "spaces", " ", "/", " ", "here"]);
    expect(pieces("--diagram-loop-text")).toEqual(["--diagram-loop-text"]);
    expect(pieces("")).toEqual([]);
  });

  it("join back into the code span, whatever it holds", () => {
    for (const code of ["a/b/c", " lead/ trail ", "//x//", "x y/ /z", "release-please-action"]) {
      expect(pieces(code).join("")).toBe(code);
    }
  });
});
