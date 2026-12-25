import { cleanup, render } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vite-plus/test";
import { Icon, type IconName } from "./icons";

afterEach(cleanup);

const names: IconName[] = [
  "check",
  "minus",
  "plus",
  "maximize",
  "git-branch",
  "git-commit",
  "circle-check",
  "rotate-ccw",
  "clock",
  "search",
  "calendar",
  "chevron-down",
  "arrow-down",
  "arrow-up",
  "arrow-up-down",
  "circle-x",
  "triangle-alert",
  "ban",
  "circle",
  "flag",
  "lock",
  "refresh-cw",
  "sun",
  "moon",
  "monitor",
  "book-open",
  "file-text",
  "panel-left",
  "chevron-left",
  "chevron-right",
  "x",
  "layout-dashboard",
  "list-checks",
  "waypoints",
  "scroll-text",
  "clipboard-check",
];

describe("an icon", () => {
  it.each(names)("%s draws in the color of its text and is never read aloud", (name) => {
    const { container } = render(<Icon name={name} />);
    const svg = container.querySelector("svg");
    expect(svg?.getAttribute("aria-hidden")).toBe("true");
    expect(svg?.getAttribute("stroke")).toBe("currentColor");
    expect(svg?.getAttribute("style")).toBeNull();
    expect(svg?.children.length).toBeGreaterThan(0);
  });
});
