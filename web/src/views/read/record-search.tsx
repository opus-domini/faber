import { Link } from "@tanstack/react-router";
import { useMemo, useState, type ReactNode } from "react";
import type { Document } from "../../api.gen";
import { count, fill, useLabels } from "../../i18n/labels";
import { revisitLine } from "./use-record-links";

interface Block {
  line: number;
  text: string;
}

const shown = 40;

// blocksOf gives the text of each line of a rendered record once, without the
// lines nested in it. The HTML is parsed, never run.
function blocksOf(html: string): Block[] {
  const root = new DOMParser().parseFromString(html, "text/html").body;
  const lines = new Map<number, string>();
  const read = (node: Node, line: number) => {
    if (node instanceof Text) {
      if (line) lines.set(line, (lines.get(line) ?? "") + node.data);
      return;
    }
    const own = node instanceof Element ? Number(node.getAttribute("data-line")) : 0;
    // Cells and paragraphs run together without a space of their own.
    if (own || (node instanceof Element && node.matches("p, td, th"))) {
      const at = own || line;
      if (lines.has(at)) lines.set(at, `${lines.get(at)} `);
    }
    for (const child of node.childNodes) read(child, own || line);
  };
  read(root, 0);
  return [...lines]
    .map(([line, text]) => ({ line, text: text.replace(/\s+/g, " ").trim() }))
    .filter(({ text }) => text)
    .sort((a, b) => a.line - b.line);
}

// passage starts near the match, so the words the reader wrote are in view.
function passage(text: string, words: string): string {
  const at = text.toLowerCase().indexOf(words);
  const start = at > 40 ? text.indexOf(" ", at - 24) + 1 : 0;
  return (start > 0 ? "…" : "") + text.slice(start, start + 160);
}

// RecordSearch finds an ID or words in the record on screen. Its results take
// the place of the outline until the reader clears the field.
export function RecordSearch({
  document: { html, kind },
  place,
  children,
}: {
  document: Document;
  place: "phone" | "desk";
  children: ReactNode;
}) {
  const l = useLabels();
  const [query, setQuery] = useState("");
  const words = query.trim().toLowerCase();
  const searching = words !== "";
  const blocks = useMemo(() => (searching ? blocksOf(html) : []), [html, searching]);
  const found = blocks.filter(({ text }) => text.toLowerCase().includes(words));
  return (
    <>
      <div className="shrink-0 px-1.5 pt-1.5">
        <input
          type="search"
          id={`read-find-${place}`}
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder={l.findInRecord}
          aria-label={l.findInRecord}
          className="h-target w-full rounded-control border border-line bg-sunk px-3 text-sm text-ink placeholder:text-muted desk:h-9"
        />
        <p className="sr-only" role="status">
          {searching && count(l, "matches", found.length)}
        </p>
      </div>
      {searching ? (
        <ul
          className="space-y-0.5 p-1.5 desk:overflow-y-auto desk-short:overflow-visible"
          data-found={place}
        >
          {found.slice(0, shown).map(({ line, text }) => (
            <li key={line}>
              <Link
                from="/specs/$month/$day/read/$record"
                search={(previous) => ({ line, ...(previous.source && { source: true as const }) })}
                resetScroll={false}
                id={`read-found-${place}-${line}`}
                onClick={(event) => revisitLine(event, kind, line)}
                className="block rounded-control px-2.5 py-1.5 text-sm text-ink hover:bg-hover"
              >
                <span className="line-clamp-2 wrap-anywhere" data-written="">
                  {passage(text, words)}
                </span>
                <code className="text-xs text-muted">L{line}</code>
              </Link>
            </li>
          ))}
          {found.length === 0 && (
            <li className="px-2.5 py-1.5 text-sm text-muted">{l.noRecordMatch}</li>
          )}
          {found.length > shown && (
            <li className="px-2.5 py-1.5 text-xs text-muted">
              {fill(l.firstMatches, { shown, n: found.length })}
            </li>
          )}
        </ul>
      ) : (
        children
      )}
    </>
  );
}
