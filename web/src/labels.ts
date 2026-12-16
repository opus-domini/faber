import { useSuspenseQuery } from "@tanstack/react-query";
import { projectQuery } from "./api";

// Every word the interface writes, in one place. A token of a record, the
// state of a record and the name of a file are printed as written and are not
// here. {name} marks a value that fill() puts in.
export const en = {
  brand: "Faber",
  specs: "Specs",
  filterSpecs: "Filter by ID or title",
  noSpecs: "This project has no spec yet.",
  noSpecsHint: "Run faber spec new <slug> to start one.",
  noMatch: "No spec matches “{q}”.",
  shown: "{n} of {total}",
  itemsMarked: "{marked} of {total}",
  latestVerdict: "Latest evaluation",
  records: "Records",
  missingSpec: "No spec {id} in this project. Here are the specs it has.",
  unreachable: "The server does not answer. Run faber ui again, then read again.",
  failed: "The specs could not be read: {message}",
  theme: "Theme",
  system: "System",
  light: "Light",
  dark: "Dark",
};

export type Labels = typeof en;

export const ptBR: Record<keyof Labels, string> = {
  brand: "Faber",
  specs: "Specs",
  filterSpecs: "Filtrar por ID ou título",
  noSpecs: "Este projeto ainda não tem nenhuma spec.",
  noSpecsHint: "Rode faber spec new <slug> para começar uma.",
  noMatch: "Nenhuma spec corresponde a “{q}”.",
  shown: "{n} de {total}",
  itemsMarked: "{marked} de {total}",
  latestVerdict: "Última avaliação",
  records: "Registros",
  missingSpec: "Não há a spec {id} neste projeto. Estas são as specs que ele tem.",
  unreachable: "O servidor não responde. Rode faber ui de novo e leia outra vez.",
  failed: "Não foi possível ler as specs: {message}",
  theme: "Tema",
  system: "Sistema",
  light: "Claro",
  dark: "Escuro",
};

// labelsFor gives the labels of a language. The project decides it, as it
// does for the templates of its records: pt-BR, or English for any other.
export function labelsFor(language: string): Labels {
  return language === "pt-BR" ? ptBR : en;
}

export function useLabels(): Labels {
  const { data } = useSuspenseQuery(projectQuery);
  return labelsFor(data.language);
}

// fill puts each value in its place in a label.
export function fill(label: string, values: Record<string, string | number>): string {
  return label.replace(/\{(\w+)\}/g, (whole, name: string) =>
    name in values ? String(values[name]) : whole,
  );
}
