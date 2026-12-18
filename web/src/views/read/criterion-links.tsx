import { Link } from "@tanstack/react-router";
import { Fragment, type ReactNode } from "react";
import type { Records } from "../../api.gen";
import type { SpecParams } from "../../spec/context";
import { declarationStyle } from "../../spec/marks";
import { resolveRecordLink, revisitLine } from "./use-record-links";

// Save the inline parts of linked lines before the React card replaces the
// list item. Only a reference annotated by the server can become a link.
// Code, images and substituted example values never supply a destination.
export function linkedLines(item: HTMLElement) {
  const lines = new Map<number, Node[]>();
  for (const link of item.querySelectorAll("[data-record-link]")) {
    const block = link.closest<HTMLElement>("[data-line]");
    // In tight lists the title is a direct child of the item we replace.
    if (block && !block.matches("td, th"))
      lines.set(Number(block.dataset.line), [...block.childNodes]);
  }
  return lines;
}

export function renderLinkedLines(
  lines: Map<number, Node[]>,
  records: Records,
  params: SpecParams,
  scope = "ac",
) {
  const rendered = new Map<number, (fill: (text: string) => string) => ReactNode>();
  for (const [line, nodes] of lines) {
    // The card already supplies the declaration, heading or step keyword.
    rendered.set(line, (fill) => {
      const inline = (node: Node, key: string): ReactNode => {
        if (!(node instanceof HTMLElement)) {
          const value = node.textContent ?? "";
          return fill(node === nodes[0] ? value.replace(prefix, "") : value);
        }
        if (node.hasAttribute("data-line")) return null;
        const label = node.textContent;
        if (node.dataset.recordLink) {
          const target = resolveRecordLink(records, "requirements", label, node.dataset.recordLink);
          return target ? (
            <Link
              key={key}
              id={`read-${scope}-link-${line}-${key}`}
              className={`${declarationStyle(target.id ?? label).ink} hover:underline`}
              to="/specs/$month/$day/read/$record"
              params={{ ...params, record: target.record }}
              onClick={(event) => revisitLine(event, target.record, target.line)}
              search={target.line ? { line: target.line } : {}}
            >
              {fill(label)}
            </Link>
          ) : (
            fill(label)
          );
        }
        const children = Array.from(node.childNodes, (n, i) => inline(n, `${key}-${i}`));
        if (node.tagName === "CODE") return <code key={key}>{children}</code>;
        if (node.tagName === "EM") return <em key={key}>{children}</em>;
        if (node.tagName === "STRONG") return <strong key={key}>{children}</strong>;
        return <Fragment key={key}>{children}</Fragment>;
      };
      return nodes.map((node, i) => inline(node, String(i)));
    });
  }
  return rendered;
}

const prefix =
  /^(?:AC-\d+ \([^)]+\):|Scenario(?: Outline)?:|Constraint:|Given|When|Then|And|But)\s*/;
