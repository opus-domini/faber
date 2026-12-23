import { describe, expect, it } from "vite-plus/test";
import sheet from "./tokens.css?raw";

// Read both schemes and resolve each role against the palette it uses.
function palette(): Record<string, [string, string]> {
  const colors: Record<string, [string, string]> = {};
  for (const [, name, light, dark] of sheet.matchAll(
    /--color-([\w-]+):\s*light-dark\((#[0-9a-f]{6}),\s*(#[0-9a-f]{6})\)/gi,
  )) {
    colors[name!] = [light!, dark!];
  }
  for (const [, role, color] of sheet.matchAll(/--color-([\w-]+):\s*var\(--color-([\w-]+)\)/g)) {
    const pair = colors[color!];
    if (pair) colors[role!] = pair;
  }
  return colors;
}

// luminance and ratio follow WCAG 2.2.
function luminance(hex: string): number {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r! + 0.7152 * g! + 0.0722 * b!;
}

function ratio(a: string, b: string): number {
  const [x, y] = [luminance(a), luminance(b)].sort((p, q) => q - p);
  return (x! + 0.05) / (y! + 0.05);
}

const tones = ["success", "warning", "danger", "muted"];
const surfaces = ["page", "panel", "sunk", "hover", "selected"];
const grounds = [...surfaces, ...tones.map((tone) => `${tone}-ground`)];

function on(ink: string, backgrounds: string[]): [string, string][] {
  return backgrounds.map((background) => [ink, background]);
}

// Links can also appear inside a notice on a colored ground.
const pairs = [
  ...on("ink", surfaces),
  ...on("context", surfaces),
  ...on("accent", grounds),
  ...tones.flatMap((tone) => on(tone, [...surfaces, `${tone}-ground`])),
];
const rings = on("focus", grounds);
const handles = on("handle", ["page", "panel"]);

function below(minimum: number, list: [string, string][]): string[] {
  const colors = palette();
  return ["light", "dark"].flatMap((theme, side) =>
    list
      .map(
        ([ink, ground]) =>
          [ink, ground, ratio(colors[ink]![side]!, colors[ground]![side]!)] as const,
      )
      .filter(([, , value]) => value < minimum)
      .map(([ink, ground, value]) => `${ink} on ${ground} in ${theme}: ${value.toFixed(2)}`),
  );
}

describe("the palette", () => {
  it("declares every color each pair needs, in both themes", () => {
    const colors = palette();
    const named = new Set([...pairs, ...rings, ...handles].flat());
    expect([...named].filter((name) => !colors[name])).toEqual([]);
  });

  it("gives every ink 4.5 to 1 or more against each ground it is drawn on", () => {
    expect(below(4.5, pairs)).toEqual([]);
  });

  it("gives the ring of the focus 3 to 1 or more against what surrounds it", () => {
    expect(below(3, rings)).toEqual([]);
  });

  it("gives the handle of a scrollbar 3 to 1 or more against what it moves over", () => {
    expect(below(3, handles)).toEqual([]);
  });

  it("measures as WCAG does", () => {
    expect(ratio("#000000", "#ffffff")).toBeCloseTo(21, 5);
    expect(ratio("#777777", "#ffffff")).toBeCloseTo(4.48, 2);
  });
});
