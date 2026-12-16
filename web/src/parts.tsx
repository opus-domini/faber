import { focusManager, useIsFetching, useQueryClient } from "@tanstack/react-query";
import { Link, useRouter } from "@tanstack/react-router";
import { Fragment, useEffect, type ReactNode } from "react";
import { Failed, serveCommand } from "./api";
import { Icon, type IconName } from "./icons";
import { spans } from "./inline";
import { useLabels } from "./labels";
import { inkClass, lookOf, severityOf, toneClass, type Look, type Tone } from "./states";
import { Theme } from "./theme";

// Mark draws a state: its icon and its word, in its tone. The word is the
// token as the record writes it, so the tone is never the only sign.
export function Mark({
  token,
  look = lookOf(token),
  ground = true,
}: {
  token: string;
  look?: Look;
  ground?: boolean;
}) {
  return (
    <span
      className={`inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-sm font-medium whitespace-nowrap ${ground ? toneClass[look.tone] : inkClass[look.tone]}`}
      data-tone={look.tone}
      data-icon-of={look.icon}
    >
      <Icon name={look.icon} />
      <span translate="no">{token}</span>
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
      className={`flex items-start gap-2 rounded-lg px-4 py-2.5 ${toneClass[tone]}`}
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
      className="flex min-h-11 min-w-11 shrink-0 items-center justify-center gap-2 px-1 font-semibold tracking-wide text-ink uppercase"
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
// as text.
export function Inline({ text }: { text: string }) {
  return (
    <>
      {spans(text).map((span, i) =>
        span.code ? (
          <code key={i} className="rounded bg-sunk px-1 text-[0.9em]">
            {span.text}
          </code>
        ) : (
          <Fragment key={i}>{span.text}</Fragment>
        ),
      )}
    </>
  );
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

// Panel is one part of a view: a heading, what it says aside, and its body.
export function Panel({
  title,
  aside,
  children,
  id,
  head = "flex",
  frame = "overflow-hidden rounded-lg border border-line bg-panel",
}: {
  title: ReactNode;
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
        className={`${head} min-h-11 items-center justify-between gap-3 border-b border-line px-4 py-2`}
      >
        <h3 id={id} className="text-xs font-semibold tracking-wider text-grey-ink uppercase">
          {title}
        </h3>
        {aside && <span className="text-xs text-grey-ink">{aside}</span>}
      </div>
      {children}
    </section>
  );
}

// Bar is the bar of a page: the brand, what the page shows, and its controls.
export function Bar({ children, controls }: { children?: ReactNode; controls?: ReactNode }) {
  return (
    <header className="flex min-h-12 items-center gap-3 border-b border-line bg-panel px-3 desk:h-12">
      <Brand />
      <div className="min-w-0 flex-1">{children}</div>
      {controls}
      <Theme />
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
      className="flex size-11 shrink-0 items-center justify-center rounded-md text-ink hover:bg-sunk aria-busy:opacity-60"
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
      <main className="mx-auto max-w-5xl p-3 desk:p-4">
        <FailureNotice error={error instanceof Error ? error : new Error(String(error))} />
      </main>
    </>
  );
}
