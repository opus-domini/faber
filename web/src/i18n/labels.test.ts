import { describe, expect, it } from "vite-plus/test";
import { count, en, fill, labelsFor, ptBR } from "./labels";

describe("the labels", () => {
  it("follow the language of the project, and English for any other", () => {
    expect(labelsFor("pt-BR")).toBe(ptBR);
    expect(labelsFor("en")).toBe(en);
    expect(labelsFor("es")).toBe(en);
    expect(labelsFor("pt")).toBe(en);
  });

  it("have each label in both languages, written in each", () => {
    expect(Object.keys(ptBR).sort()).toEqual(Object.keys(en).sort());
    // The words that are the same in both languages.
    const same = [
      "brand",
      "specs",
      "digest",
      "itemsOne",
      "auto",
      "secondsShort",
      "status",
      "phaseLocal",
      "phaseCI",
      "phasePR",
      "planBranch",
    ];
    const english = Object.entries(en).filter(
      ([key, value]) => !same.includes(key) && ptBR[key as keyof typeof en] === value,
    );
    expect(english).toEqual([]);
  });

  it("give each value the same places in both languages", () => {
    const places = (label: string) =>
      [...label.matchAll(/\{(\w+)\}/g)].map((m) => m[1] ?? "").sort((a, b) => a.localeCompare(b));
    const differ = Object.keys(en).filter(
      (key) =>
        places(en[key as keyof typeof en]).join() !== places(ptBR[key as keyof typeof en]).join(),
    );
    expect(differ).toEqual([]);
  });

  it("name one thing in the singular and any other count in the plural", () => {
    expect(count(en, "criteria", 1)).toBe("1 criterion");
    expect(count(en, "criteria", 21)).toBe("21 criteria");
    expect(count(ptBR, "entries", 1)).toBe("1 entrada de evidência");
    expect(count(ptBR, "entries", 4)).toBe("4 entradas de evidência");
  });

  it("put each value in its place and leave a name without one", () => {
    expect(fill("{marked} of {total}", { marked: 9, total: 12 })).toBe("9 of 12");
    expect(fill("{n} of {total}", { n: 0 })).toBe("0 of {total}");
    expect(fill("no value", { n: 1 })).toBe("no value");
  });
});
