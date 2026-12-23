import { Link } from "@tanstack/react-router";
import { useMemo, useRef, useState, type ReactNode } from "react";
import { flushSync } from "react-dom";
import type { Document } from "../../api.gen";
import { Icon } from "../../components/icons";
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

// useSearch finds an ID or words in the record on screen.
function useSearch(html: string) {
  const [query, setQuery] = useState("");
  const words = query.trim().toLowerCase();
  const searching = words !== "";
  const blocks = useMemo(() => (searching ? blocksOf(html) : []), [html, searching]);
  const found = blocks.filter(({ text }) => text.toLowerCase().includes(words));
  return { query, setQuery, words, searching, found };
}

type Search = ReturnType<typeof useSearch>;

// Results take the place of the outline until the reader clears the field.
function Results({
  search: { words, searching, found },
  kind,
  place,
  children,
}: {
  search: Search;
  kind: string;
  place: "phone" | "desk";
  children: ReactNode;
}) {
  const l = useLabels();
  return (
    <>
      <p className="sr-only" role="status">
        {searching && count(l, "matches", found.length)}
      </p>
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

// On a phone the reader has already opened the sections, so the field is there.
export function PhoneSearch({ document, children }: { document: Document; children: ReactNode }) {
  const l = useLabels();
  const search = useSearch(document.html);
  return (
    <>
      <div className="px-1.5 pt-1.5">
        <input
          type="search"
          id="read-find-phone"
          value={search.query}
          onChange={(event) => search.setQuery(event.target.value)}
          placeholder={l.findInRecord}
          aria-label={l.findInRecord}
          className="h-target w-full rounded-control border border-line bg-sunk px-3 text-sm text-ink placeholder:text-muted"
        />
      </div>
      <Results search={search} kind={document.kind} place="phone">
        {children}
      </Results>
    </>
  );
}

const headButton =
  "flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-control text-muted hover:bg-hover hover:text-accent";

// On a desk the outline always shows and a search is rare, so the head of the
// panel holds it: the lens turns the head into the field, at the same height.
export function DeskSearch({
  document,
  title,
  total,
  children,
}: {
  document: Document;
  title: string;
  total: number;
  children: ReactNode;
}) {
  const l = useLabels();
  const search = useSearch(document.html);
  const [open, setOpen] = useState(false);
  const field = useRef<HTMLInputElement>(null);
  const lens = useRef<HTMLButtonElement>(null);
  const begin = () => {
    flushSync(() => setOpen(true));
    field.current?.focus();
  };
  const end = () => {
    flushSync(() => {
      search.setQuery("");
      setOpen(false);
    });
    lens.current?.focus();
  };
  return (
    <>
      <div
        className="flex min-h-target shrink-0 items-center gap-2 border-b border-line bg-panel px-4 has-[input:focus]:border-accent has-[input:focus]:shadow-[inset_0_-1px_0_var(--color-accent)]"
        data-head=""
      >
        <h3
          className={
            open
              ? "sr-only"
              : "caps-middle min-w-0 flex-1 text-xs font-semibold tracking-wider text-muted uppercase"
          }
        >
          {title}
        </h3>
        {open ? (
          <>
            <span className="text-muted">
              <Icon name="search" />
            </span>
            <input
              ref={field}
              type="search"
              id="read-find-desk"
              value={search.query}
              onChange={(event) => search.setQuery(event.target.value)}
              onKeyDown={(event) => event.key === "Escape" && end()}
              onBlur={(event) => {
                // An empty field left for something else has nothing to keep open.
                if (search.query === "" && event.relatedTarget?.id !== "read-find-close")
                  setOpen(false);
              }}
              placeholder={l.findInRecord}
              aria-label={l.findInRecord}
              className="min-w-0 flex-1 bg-transparent text-sm text-ink outline-hidden placeholder:text-muted [&::-webkit-search-cancel-button]:hidden"
            />
            <button
              type="button"
              id="read-find-close"
              aria-label={l.close}
              title={l.close}
              onClick={end}
              className={`-mr-2 ${headButton}`}
            >
              <Icon name="x" />
            </button>
          </>
        ) : (
          <>
            <button
              ref={lens}
              type="button"
              id="read-find-open"
              aria-label={l.findInRecord}
              title={l.findInRecord}
              onClick={begin}
              className={headButton}
            >
              <Icon name="search" />
            </button>
            <span className="caps-middle text-xs font-semibold tracking-wider text-muted">
              {total}
            </span>
          </>
        )}
      </div>
      <Results search={search} kind={document.kind} place="desk">
        {children}
      </Results>
    </>
  );
}
