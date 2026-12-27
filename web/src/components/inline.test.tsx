import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { Inline } from "./inline";

describe("a code span of a written text", () => {
  afterEach(cleanup);

  it("keeps a name whole in one piece, so a line never breaks it at a hyphen", () => {
    const { container } = render(<Inline text="Set `--diagram-text` and `docs/` here." />);
    const codes = [...container.querySelectorAll("code")];
    expect(codes.map((code) => code.innerHTML)).toEqual([
      '<span class="inline-block max-w-full">--diagram-text</span>',
      '<span class="inline-block max-w-full">docs/</span>',
    ]);
  });

  it("draws a name too long for a narrow line as text, which goes on in the next line", () => {
    const name = "REV-2026-12-04-capacity-tier-map";
    const { container } = render(<Inline text={`From \`${name}\` and \`specs/${name}s\`.`} />);
    expect([...container.querySelectorAll("code")].map((code) => code.innerHTML)).toEqual([
      `<span class="inline-block max-w-full">${name}</span>`,
      `<span class="inline-block max-w-full">specs/</span><wbr>${name}s`,
    ]);
  });

  it("breaks a long path after each of its slashes, and its text stays the path", () => {
    const path = "internal/templates/assets/base/docs/assets/faber/portal.js:7";
    const { container } = render(<Inline text={`See \`${path}\` now.`} />);
    const code = container.querySelector("code")!;
    expect(code.textContent).toBe(path);
    expect(code.querySelectorAll("wbr")).toHaveLength(7);
    expect([...code.querySelectorAll("span")].map((piece) => piece.textContent)).toEqual([
      "internal/",
      "templates/",
      "assets/",
      "base/",
      "docs/",
      "assets/",
      "faber/",
      "portal.js:7",
    ]);
  });

  it("breaks a command at its spaces, which stay text, and keeps each flag whole", () => {
    const command = "go test -count=1  ./internal/ui";
    const { container } = render(<Inline text={`Run \`${command}\`.`} />);
    const code = container.querySelector("code")!;
    expect(code.textContent).toBe(command);
    expect([...code.querySelectorAll("span")].map((piece) => piece.textContent)).toEqual([
      "go",
      "test",
      "-count=1",
      "./",
      "internal/",
      "ui",
    ]);
    expect(code.querySelectorAll("wbr")).toHaveLength(2);
  });
});

describe("a strong passage of a written text", () => {
  afterEach(cleanup);

  it("is strong with the code it holds, and the rest stays text", () => {
    const { container } = render(<Inline text="**Run `make`** once, <b>not</b> **twice**." />);
    expect(container.textContent).toBe("Run make once, <b>not</b> twice.");
    expect([...container.querySelectorAll("strong")].map((s) => s.textContent)).toEqual([
      "Run make",
      "twice",
    ]);
    expect(container.querySelector("strong code")!.textContent).toBe("make");
    expect(container.querySelector("b")).toBeNull();
  });

  it("keeps the asterisks of code, of a product and of a pair that nothing closes", () => {
    for (const text of ["2 ** 3 ** 4", "open **here", "***both***"]) {
      const { container, unmount } = render(<Inline text={text} />);
      expect(container.textContent).toBe(text);
      expect(container.querySelector("strong")).toBeNull();
      unmount();
    }
    const { container } = render(<Inline text="`web/**/*.ts` and `src/**`" />);
    expect(container.textContent).toBe("web/**/*.ts and src/**");
  });
});
