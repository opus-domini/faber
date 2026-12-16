import { useSuspenseQuery } from "@tanstack/react-query";
import { projectQuery } from "./api";
import { en, ptBR, type Labels } from "./words";

export { en, ptBR, type Labels };

// labelsFor gives the labels of a language. The project decides it, as it
// does for the templates of its records: pt-BR, or English for any other.
export function labelsFor(language: string): Labels {
  return language === "pt-BR" ? ptBR : en;
}

export function useLabels(): Labels {
  const { data } = useSuspenseQuery(projectQuery);
  return labelsFor(data.language);
}

// useLanguage gives the language the interface writes in, for the dates and
// times it formats.
export function useLanguage(): "en" | "pt-BR" {
  const { data } = useSuspenseQuery(projectQuery);
  return data.language === "pt-BR" ? "pt-BR" : "en";
}

// fill puts each value in its place in a label.
export function fill(label: string, values: Record<string, string | number>): string {
  return label.replace(/\{(\w+)\}/g, (whole, name: string) =>
    name in values ? String(values[name]) : whole,
  );
}

// A count names its thing in the singular for one and in the plural otherwise,
// in both languages: the labels ending in One and Other.
type Counted = {
  [K in keyof Labels]: K extends `${infer Base}One`
    ? `${Base}Other` extends keyof Labels
      ? Base
      : never
    : never;
}[keyof Labels];

export function count(l: Labels, thing: Counted, n: number): string {
  return n === 1 ? l[`${thing}One`] : fill(l[`${thing}Other`], { n });
}
