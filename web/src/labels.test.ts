import { describe, expect, it } from "vite-plus/test";
import { en, fill, labelsFor, ptBR } from "./labels";

describe("the labels", () => {
  it("follow the language of the project, and English for any other", () => {
    expect(labelsFor("pt-BR")).toBe(ptBR);
    expect(labelsFor("en")).toBe(en);
    expect(labelsFor("es")).toBe(en);
    expect(labelsFor("pt")).toBe(en);
  });

  it("have each label in both languages, written in each", () => {
    expect(Object.keys(ptBR).sort()).toEqual(Object.keys(en).sort());
    const english = Object.entries(en).filter(
      ([key, value]) =>
        key !== "brand" && key !== "specs" && ptBR[key as keyof typeof en] === value,
    );
    expect(english).toEqual([]);
  });

  it("put each value in its place and leave a name without one", () => {
    expect(fill("{marked} of {total}", { marked: 9, total: 12 })).toBe("9 of 12");
    expect(fill("{n} of {total}", { n: 0 })).toBe("0 of {total}");
    expect(fill("no value", { n: 1 })).toBe("no value");
  });
});
