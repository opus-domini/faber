import { focusManager, useIsFetching, useQueryClient } from "@tanstack/react-query";
import { Link, useRouter, useRouterState } from "@tanstack/react-router";
import { Fragment, useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { Failed, serveCommand } from "./api";
import { Icon, type IconName } from "./icons";
import { pieces, spans } from "./inline";
import { useLabels } from "./labels";
import type { Nested } from "./nested";
import { inkClass, lookOf, severityOf, toneClass, type Look, type Tone } from "./states";
import { Theme } from "./theme";

// Mark draws a state: its icon and its word, in its tone. The word is the
// token as the record writes it, so the tone is never the only sign.
export function Mark({
  token,
  look = lookOf(token),
  ground = true,
  word = false,
}: {
  token: string;
  look?: Look;
  ground?: boolean;
  // A word of the interface follows the language of the labels; a token is
  // printed as the record writes it, and never translated.
  word?: boolean;
}) {
  return (
    <span
      className={`inline-flex items-baseline gap-1 font-medium whitespace-nowrap ${ground ? `rounded-chip px-1.5 py-0.5 text-sm ${toneClass[look.tone]}` : inkClass[look.tone]}`}
      data-tone={look.tone}
      data-icon-of={look.icon}
      data-grounded={ground ? "" : undefined}
    >
      <span className="flex self-center">
        <Icon name={look.icon} />
      </span>
      <span translate={word ? undefined : "no"}>{token}</span>
    </span>
  );
}

export function Severity({ token }: { token: string }) {
  return <Mark token={token} look={severityOf(token)} />;
}

// Notice says one thing the reader must know about the page, in a live region.
// data names what it is about, for the suite.
export function Notice({
  children,
  tone = "amber",
  icon,
  data = "",
}: {
  children: ReactNode;
  tone?: Tone;
  icon?: IconName;
  data?: string;
}) {
  return (
    <div
      role="status"
      className={`flex items-start gap-2 rounded-panel px-4 py-2.5 ${toneClass[tone]}`}
      data-notice={data}
      data-tone={tone}
    >
      {icon && (
        <span className="mt-1">
          <Icon name={icon} />
        </span>
      )}
      <div className="min-w-0 flex-1">{children}</div>
    </div>
  );
}

// FailureNotice says why a reading failed: the server does not answer, and
// the command that starts it again, or the message of the inspection.
export function FailureNotice({
  error,
  label = "failed",
}: {
  error: Error;
  label?: "failed" | "specFailed";
}) {
  const l = useLabels();
  return (
    <Notice tone="red" icon="circle-x" data="failure">
      {error instanceof Failed && error.unreachable ? (
        <Phrase
          label={l.unreachable}
          values={{
            command: (
              <code translate="no" data-command="">
                {serveCommand(location.port)}
              </code>
            ),
          }}
        />
      ) : (
        <Phrase
          label={l[label]}
          values={{
            message: (
              <span translate="no" lang="en">
                {error.message}
              </span>
            ),
          }}
        />
      )}
    </Notice>
  );
}

// The list remembers its filter for the brand, and the spec the reader opened
// last, whose row it marks as chosen when the reader comes back to it.
let listSearch: { q?: string } = {};
let opened = "";

export function keepListSearch(search: { q?: string }) {
  listSearch = search;
}

export function keepOpened(id: string) {
  opened = id;
}

export function openedSpec(): string {
  return opened;
}

interface Arrival {
  // The ID of a spec that the address named and the project does not have.
  missing?: string | undefined;
  // An address that named no view, and led to the nearest one.
  nowhere?: string | undefined;
}

// useArrivalNotice gives what an address that led elsewhere left in the state
// of the history: the spec it named, or the page. The notice stands while the
// page keeps its address and is gone once the page leaves it, even for a way
// back. The state is taken from the entry at once, so a reload of the page,
// which no longer names anything missing, shows none. Only the address a
// navigation ends at counts: one it passes through on its way, from one guard
// to the next, keeps the state for the next.
export function useArrivalNotice(): Arrival {
  const router = useRouter();
  const href = useRouterState({ select: (s) => s.resolvedLocation?.href });
  const missing = useRouterState({ select: (s) => s.resolvedLocation?.state.missing });
  const nowhere = useRouterState({ select: (s) => s.resolvedLocation?.state.nowhere });
  const [notice, setNotice] = useState<Arrival & { href?: string | undefined }>({
    missing,
    nowhere,
    href,
  });
  useEffect(() => {
    if (missing === undefined && nowhere === undefined) {
      setNotice((shown) => (shown.href === href ? shown : {}));
      return;
    }
    setNotice({ missing, nowhere, href });
    void router.navigate({
      to: ".",
      search: true,
      params: true,
      state: ({ missing: _missing, nowhere: _nowhere, ...rest }) => rest,
      replace: true,
      resetScroll: false,
    });
  }, [missing, nowhere, href, router]);
  return notice.href === href ? notice : {};
}

// Logo is the mark of Faber, the shape of the icon of the page.
function Logo() {
  return (
    <svg viewBox="0 0 64 64" width="22" height="22" aria-hidden="true" focusable="false">
      <path d="M8 6 32 30 56 6" fill="none" stroke="#eea318" strokeWidth="9" />
      <path d="M6 38h52v6L40 50H24L6 44z" fill="#27b9e6" />
      <path d="M28 50h8v6h-8zM18 56h28v6H18z" fill="#27b9e6" />
    </svg>
  );
}

// Brand leads to the list, with the filter it had. At 760 px and under its
// name gives way to the logo alone.
export function Brand() {
  const l = useLabels();
  return (
    <Link
      to="/"
      search={listSearch}
      aria-label={l.brand}
      className="flex min-h-target min-w-target shrink-0 items-center justify-center gap-2 px-1 font-semibold tracking-wide text-ink uppercase"
    >
      <Logo />
      <span className="hidden desk:inline">{l.brand}</span>
    </Link>
  );
}

// useTitle names the page: what it shows, then Faber.
export function useTitle(...parts: string[]) {
  const title = [...parts, "Faber"].join(" · ");
  useEffect(() => {
    document.title = title;
  }, [title]);
}

// Inline draws a text of a record with its code spans as code, and the rest
// as text. A code span is drawn in pieces that hold no break of their own, so
// a line breaks at a space or after a slash, never at a hyphen, and the clamp
// of a row drops a piece whole; only a piece wider than its line breaks inside.
export function Inline({ text }: { text: string }) {
  return (
    <>
      {spans(text).map((span, i) =>
        span.code ? (
          <code
            key={i}
            className="rounded-chip bg-code px-1 text-inline-code box-decoration-clone [overflow-wrap:anywhere]"
          >
            {pieces(span.text).map((piece, j, all) =>
              piece.startsWith(" ") ? (
                piece
              ) : (
                <Fragment key={j}>
                  {j > 0 && !all[j - 1]!.startsWith(" ") && <wbr />}
                  <span className="inline-block max-w-full">{piece}</span>
                </Fragment>
              ),
            )}
          </code>
        ) : (
          <Fragment key={i}>{span.text}</Fragment>
        ),
      )}
    </>
  );
}

// Lists draws the lists that an item of a record holds under its first line,
// as the record renders them.
export function Lists({
  lists,
  className = "",
}: {
  lists: Nested | undefined;
  className?: string;
}) {
  return lists ? (
    <div
      className={`record text-sm ${className}`}
      data-nested=""
      dangerouslySetInnerHTML={{ __html: lists.html }}
    />
  ) : null;
}

// Phrase writes a label with an element in the place of each {name}, so that
// an ID or a revision keeps its own element inside a sentence of the language.
export function Phrase({ label, values }: { label: string; values: Record<string, ReactNode> }) {
  const parts = label.split(/\{(\w+)\}/);
  return (
    <>
      {parts.map((part, i) =>
        i % 2 === 0 ? (
          part
        ) : (
          <Fragment key={i}>{part in values ? values[part] : `{${part}}`}</Fragment>
        ),
      )}
    </>
  );
}

// page is the frame of a page on a desk. The bar and the content of the list
// and of a spec share one width and one gutter, so the brand and the controls
// stand in the same place on every page.
export const page = "mx-auto w-full max-w-page desk:px-8";

// pinned is a column that stays under the tabs while the page scrolls, and
// scrolls on its own when it is taller than the room there, its heads at its
// top. The room ends where the page leaves its margin under the views, so at
// the end of the page the column never slides under the tabs.
export const pinned = "pinned desk:sticky desk:top-content desk:max-h-column desk:overflow-y-auto";

// DetailColumn holds the detail beside a list on a desk: it stays under the
// tabs, scrolls on its own, and starts each choice at its top. A detail that
// the view opened by default shows on a desk alone, for at 760 px and under
// the list stands alone until the reader chooses. The detail is drawn anew
// when the reader chooses the row the view had opened, so on a phone it
// becomes the screen it would be for any other row.
export function DetailColumn({
  choice,
  implicit,
  children,
}: {
  choice: string;
  implicit: boolean;
  children: ReactNode;
}) {
  const column = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    if (column.current) {
      column.current.scrollTop = 0;
    }
  }, [choice]);
  return (
    <div
      ref={column}
      className={`min-w-0 ${pinned} ${implicit ? "hidden desk:block" : ""}`}
      data-detail-column=""
    >
      <Fragment key={implicit ? "opened" : "chosen"}>{children}</Fragment>
    </div>
  );
}

// rowText is the text of a record in a row of a list: up to three lines,
// whole, and never cut sideways. The detail of the row shows all of it.
export const rowText = "line-clamp-3 break-words";

// useClamp shows the first three lines of a text that a detail holds beside
// its main one, an entry of a history or a criterion, and the rest on
// request: the request is offered only when the text, at the width it has,
// needs more. A text that is always whole is never clamped.
export function useClamp<T extends HTMLElement>(always = false) {
  const [whole, setWhole] = useState(false);
  const [overflows, setOverflows] = useState(false);
  const ref = useRef<T>(null);
  const clamped = !always && !whole;
  useLayoutEffect(() => {
    const text = ref.current;
    if (!text || !clamped) return;
    const measure = () => setOverflows(text.scrollHeight > text.clientHeight + 1);
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(text);
    return () => observer.disconnect();
  }, [clamped]);
  return {
    ref,
    className: clamped ? "line-clamp-3" : "",
    offered: whole || (clamped && overflows),
    whole,
    toggle: () => setWhole(!whole),
  };
}

// ClampToggle asks for the rest of a clamped text, or for less of it again.
export function ClampToggle({
  clamp,
  more,
}: {
  clamp: { whole: boolean; toggle: () => void };
  more: string;
}) {
  const l = useLabels();
  return (
    <button
      type="button"
      onClick={clamp.toggle}
      aria-expanded={clamp.whole}
      className="min-h-target rounded-control border border-line px-2 text-xs font-medium text-accent hover:bg-hover desk:min-h-7"
    >
      {clamp.whole ? l.showLess : more}
    </button>
  );
}

// Panel is one part of a view: a heading, what it is about as the record
// writes it, what it says aside, and its body. What it says aside goes under a
// heading that does not fit beside it whole, and what the panel is about is cut
// instead, whole on hover.
export function Panel({
  title,
  subject,
  aside,
  children,
  id,
  head = "flex",
  frame = "overflow-clip rounded-panel border border-line bg-panel",
}: {
  title: ReactNode;
  subject?: string | undefined;
  aside?: ReactNode;
  children: ReactNode;
  id?: string;
  // The display of the head, for a panel whose head another part repeats at
  // some widths.
  head?: string;
  // The frame of the panel, for a panel that gives way to a screen of its own
  // at some widths.
  frame?: string;
}) {
  return (
    <section className={frame} aria-labelledby={id} data-panel={id}>
      <div
        className={`${head} min-h-target flex-wrap items-center justify-between gap-x-3 gap-y-1 border-b border-line bg-panel px-4 py-2`}
        data-head=""
      >
        <h3
          id={id}
          className={`flex min-w-0 items-baseline gap-2 ${subject ? "flex-[1_1_0%]" : "flex-auto"}`}
        >
          <span
            className={`${subject ? "shrink-0" : "min-w-0 break-words"} text-xs font-semibold tracking-wider text-muted uppercase`}
          >
            {title}
          </span>
          {subject && (
            <span
              className="min-w-0 truncate text-sm font-medium"
              title={subject.replaceAll("`", "")}
              data-written=""
            >
              <Inline text={subject} />
            </span>
          )}
        </h3>
        {aside && <span className="shrink-0 text-xs text-muted">{aside}</span>}
      </div>
      {children}
    </section>
  );
}

// Heading names a part of the body of a panel, with what it holds beside it.
export function Heading({ id, title, aside }: { id?: string; title: string; aside?: ReactNode }) {
  return (
    <div className="flex items-baseline gap-2">
      <h4 id={id} className="text-sm font-semibold">
        {title}
      </h4>
      {aside !== undefined && <span className="text-sm text-muted">{aside}</span>}
    </div>
  );
}

// Segments is a filter of a list: one choice of a few, each a link that the
// address carries, with the count it holds. A bar under the head of the panel
// holds the filters of a list.
export const filterBar =
  "flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-line px-4 py-2";

export const segment =
  "flex min-h-target items-center gap-1.5 rounded-chip px-3 text-sm font-medium whitespace-nowrap text-ink hover:bg-panel desk:min-h-8";

export function Segments({
  label,
  labelledBy,
  data,
  children,
}: {
  label?: string;
  labelledBy?: string;
  data?: string;
  children: ReactNode;
}) {
  return (
    <span
      role="group"
      aria-label={label}
      aria-labelledby={labelledBy}
      className="inline-flex flex-wrap gap-0.5 rounded-control border border-line bg-sunk p-0.5"
      data-segments={data}
    >
      {children}
    </span>
  );
}

// LineLink leads to a line of a record in Read: the file and the line, or the
// line alone where the record goes without saying.
export function LineLink({
  params,
  record,
  line,
  bare = false,
  id,
  data,
}: {
  params: { month: string; day: string };
  record: "requirements" | "research" | "plan" | "review";
  line: number;
  bare?: boolean;
  id?: string;
  data?: Record<`data-${string}`, string | number>;
}) {
  return (
    <Link
      to="/specs/$month/$day/read/$record"
      params={{ ...params, record }}
      search={{ line }}
      id={id}
      {...data}
      className="inline-flex min-h-target min-w-target shrink-0 items-center justify-end font-mono text-xs whitespace-nowrap text-accent hover:underline desk:min-h-0 desk:min-w-0"
      translate="no"
    >
      {bare ? `L${line}` : `${record}.md L${line}`}
    </Link>
  );
}

// Bar is the bar of a page: the brand, what the page shows, and its controls.
export function Bar({ children, controls }: { children?: ReactNode; controls?: ReactNode }) {
  return (
    <header className="flex min-h-header border-b border-line bg-panel desk:h-header">
      <div className={`${page} flex items-center gap-3 px-3`}>
        <Brand />
        <div className="min-w-0 flex-1">{children}</div>
        {controls}
        <Theme />
      </div>
    </header>
  );
}

// ReadAgain is the one control that reads the page again. A page that has its
// facts reads its queries again, as the window does when it gets the attention
// back: the view, the selection and the address stay, and a view the new facts
// lock says so in place. A page whose first reading failed has no query to
// read again, so it runs the readings of its routes, on the control and when
// the window gets the attention back. When the page draws again in place of
// the one pressed, the focus goes to the control of the new page.
export function ReadAgain({ label, failed = false }: { label: string; failed?: boolean }) {
  const router = useRouter();
  const client = useQueryClient();
  const fetching = useIsFetching() > 0;
  useEffect(
    () =>
      failed
        ? focusManager.subscribe((focused) => {
            if (focused) {
              void router.invalidate();
            }
          })
        : undefined,
    [failed, router],
  );
  const readAgain = async () => {
    await (failed ? router.invalidate() : client.invalidateQueries());
    requestAnimationFrame(() => {
      if (document.activeElement === document.body) {
        document.getElementById("read-again")?.focus({ preventScroll: true });
      }
    });
  };
  return (
    <button
      type="button"
      onClick={() => void readAgain()}
      aria-label={label}
      title={label}
      aria-busy={fetching}
      className="flex size-target shrink-0 items-center justify-center rounded-control text-ink hover:bg-hover aria-busy:opacity-60"
      id="read-again"
    >
      <Icon name="refresh-cw" />
    </button>
  );
}

// ReadingFailed is a page whose first reading failed: its bar, why, and the
// control to read again.
export function ReadingFailed({ error }: { error: unknown }) {
  const l = useLabels();
  return (
    <>
      <Bar controls={<ReadAgain label={l.readAgain} failed />} />
      <main className={`${page} p-3 desk:py-4`}>
        <FailureNotice error={error instanceof Error ? error : new Error(String(error))} />
      </main>
    </>
  );
}
