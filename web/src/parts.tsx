import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Failed } from "./api";
import { Icon } from "./icons";
import { fill, useLabels } from "./labels";
import { inkClass, lookOf, severityOf, toneClass, type Look } from "./states";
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
      <span>{token}</span>
    </span>
  );
}

export function Severity({ token }: { token: string }) {
  return <Mark token={token} look={severityOf(token)} />;
}

// Notice says one thing the reader must know about the page, in a live region.
export function Notice({
  children,
  tone = "amber",
}: {
  children: ReactNode;
  tone?: "amber" | "red";
}) {
  return (
    <div role="status" className={`rounded-md px-3 py-2 ${toneClass[tone]}`} data-notice="">
      {children}
    </div>
  );
}

// FailureNotice says why a reading failed: no server, or the message of the
// inspection.
export function FailureNotice({ error }: { error: Error }) {
  const l = useLabels();
  const text =
    error instanceof Failed && error.unreachable
      ? l.unreachable
      : fill(l.failed, { message: error.message });
  return <Notice tone="red">{text}</Notice>;
}

// The brand leads to the list, with the filter it had.
let listSearch: { q?: string } = {};

export function keepListSearch(search: { q?: string }) {
  listSearch = search;
}

export function Brand() {
  const l = useLabels();
  return (
    <Link
      to="/"
      search={listSearch}
      className="flex min-h-11 items-center px-1 font-semibold text-ink"
    >
      {l.brand}
    </Link>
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

// ReadingFailed is a page whose first reading failed: its bar, and why.
export function ReadingFailed({ error }: { error: unknown }) {
  return (
    <>
      <Bar />
      <main className="mx-auto max-w-5xl p-3 desk:p-4">
        <FailureNotice error={error instanceof Error ? error : new Error(String(error))} />
      </main>
    </>
  );
}
