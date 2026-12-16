import { describe, expect, it } from "vite-plus/test";
import sheet from "./styles.css?raw";

// The palette as styles.css declares it, each color once with light-dark().
function palette(): Record<string, [string, string]> {
  const colors: Record<string, [string, string]> = {};
  for (const [, name, light, dark] of sheet.matchAll(
    /--color-([\w-]+):\s*light-dark\((#[0-9a-f]{6}),\s*(#[0-9a-f]{6})\)/gi,
  )) {
    colors[name!] = [light!, dark!];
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

const tones = ["green", "amber", "red", "grey"];
const neutral = ["page", "panel", "sunk"];

// Each ink with the grounds it is drawn on: the neutral ink and the blue of
// links and selections on the neutral grounds and the selected one, and each
// tone on its own ground, the neutral ones and the selected one.
const pairs: [string, string][] = [
  ...[...neutral, "blue-ground"].map((ground): [string, string] => ["ink", ground]),
  ...[...neutral, "blue-ground"].map((ground): [string, string] => ["blue-ink", ground]),
  ...tones.flatMap((tone) =>
    [`${tone}-ground`, ...neutral, "blue-ground"].map((ground): [string, string] => [
      `${tone}-ink`,
      ground,
    ]),
  ),
];

// The ring of the focus is the blue ink, around a control on any ground.
const rings = [...neutral, "blue-ground", ...tones.map((tone) => `${tone}-ground`)];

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
    const named = new Set([...pairs.flat(), ...rings]);
    expect([...named].filter((name) => !colors[name])).toEqual([]);
  });

  it("gives every ink 4.5 to 1 or more against each ground it is drawn on", () => {
    expect(below(4.5, pairs)).toEqual([]);
  });

  it("gives the ring of the focus 3 to 1 or more against what surrounds it", () => {
    expect(
      below(
        3,
        rings.map((ground): [string, string] => ["blue-ink", ground]),
      ),
    ).toEqual([]);
  });

  it("measures as WCAG does", () => {
    expect(ratio("#000000", "#ffffff")).toBeCloseTo(21, 5);
    expect(ratio("#777777", "#ffffff")).toBeCloseTo(4.48, 2);
  });
});
