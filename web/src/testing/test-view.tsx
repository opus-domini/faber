import { createMemoryHistory } from "@tanstack/react-router";
import { render, waitFor } from "@testing-library/react";
import { expect } from "vite-plus/test";
import type { Spec } from "../api.gen";
import { Interface, createApp } from "../app/interface";
import { copy, goldens } from "./test-goldens";
import { serve } from "./test-serve";

export const english = { name: "reservations", language: "en" };

// openSpec draws the address of a spec served with the answers given.
export function openSpec(path: string, spec: Spec, answers: Record<string, unknown> = {}) {
  const asked = serve({ "/api/project": english, [`/api/specs/${spec.id}`]: spec, ...answers });
  const app = createApp(createMemoryHistory({ initialEntries: [path] }));
  render(<Interface app={app} />);
  return { app, asked };
}

export const at = (spec: Spec, rest = "") => `/specs/${spec.id}${rest}`;

export async function drawn(): Promise<HTMLElement> {
  return waitFor(() => {
    const title = document.getElementById("view-title");
    expect(title).not.toBeNull();
    return title!;
  });
}

export function one(selector: string): HTMLElement {
  const found = document.querySelector<HTMLElement>(selector);
  expect(found, selector).not.toBeNull();
  return found!;
}

export function text(selector: string): string {
  return one(selector).textContent ?? "";
}

// before tells whether a comes before b in the order of the page.
export function before(a: Element, b: Element): boolean {
  return Boolean(a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING);
}

// asking is the fixture spec as its first evaluation left it: that one asks for
// changes, with two findings open and one criterion that fails.
export function asking(): Spec {
  const spec = copy(goldens.expire);
  const { review } = spec.records;
  review.evaluations = review.evaluations.slice(0, 1);
  review.findings = review.findings.map((finding) => ({
    ...finding,
    word: "Open",
    evaluation: finding.raised,
  }));
  review.judgements = review.judgements.map((judgement) => ({
    ...judgement,
    evaluation: "EVAL-001",
    ...(judgement.id === "AC-02" ? { word: "Failed", findings: ["REV-001"] } : {}),
  }));
  const [{ verdict, revision }] = review.evaluations as [(typeof review.evaluations)[0]];
  spec.summary = { ...spec.summary, latest: 0, verdict, revision };
  return spec;
}

// diagnosed is the fixture spec with a review that breaks its format. The server
// then sends the text and the diagnostics, and nothing that it read.
export function diagnosed(): Spec {
  const spec = copy(goldens.expire);
  Object.assign(spec.records.review, {
    state: "invalid",
    diagnostics: [
      { line: 89, code: "finding", message: "Close REV-002 with - **Fix** on one line" },
    ],
    evaluations: [],
    findings: [],
    judgements: [],
  });
  spec.summary = { ...spec.summary, latest: -1, verdict: "", revision: "" };
  return spec;
}

// parsed is markup as the page holds it once drawn, which writes some
// characters another way than the server sent them.
export function parsed(html: string): string {
  const holder = document.createElement("div");
  holder.innerHTML = html;
  return holder.innerHTML;
}

export const ids = (selector: string, attribute: string) =>
  [...document.querySelectorAll(selector)].map((e) => e.getAttribute(attribute));
