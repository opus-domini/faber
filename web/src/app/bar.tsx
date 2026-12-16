import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { page } from "../components/layout";
import { useLabels } from "../i18n/labels";
import { useListMemory } from "../navigation/list-memory";
import { Theme } from "./theme";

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
  const { filter } = useListMemory();
  const l = useLabels();
  return (
    <Link
      to="/"
      search={filter ? { q: filter } : {}}
      aria-label={l.brand}
      className="flex min-h-target min-w-target shrink-0 items-center justify-center gap-2 px-1 font-semibold tracking-wide text-ink uppercase"
    >
      <Logo />
      <span className="hidden desk:inline">{l.brand}</span>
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
