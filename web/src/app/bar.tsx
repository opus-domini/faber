import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Spec } from "../api.gen";
import { useProject } from "../api/project";
import { Icon } from "../components/icons";
import { page } from "../components/layout";
import { fill, useLabels, useLanguage } from "../i18n/labels";
import { formatTime } from "../i18n/time";
import { useListMemory } from "../navigation/list-memory";
import { AutoRefresh } from "./auto-refresh";
import { ReadAgain } from "./read-again";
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

// Brand leads to the list, with its previous filters, order and page. At 760 px and under its
// name gives way to the logo alone.
function Brand() {
  const { search } = useListMemory();
  const l = useLabels();
  return (
    <Link
      to="/"
      search={search}
      aria-label={l.brand}
      className="flex min-h-target min-w-target shrink-0 items-center justify-center gap-2 px-1 font-semibold tracking-wide text-ink uppercase"
    >
      <Logo />
      <span className="hidden desk:inline">{l.brand}</span>
    </Link>
  );
}

// Git describes the checkout the server reads. Its name and the spec ID can
// both be long, so each keeps its full text on hover.
function Project({ id }: { id: string | undefined }) {
  const { name, branch, detached } = useProject();
  const l = useLabels();
  return (
    <div className="bar-project">
      <span
        className="max-w-full truncate text-sm font-semibold"
        data-written=""
        title={fill(l.projectName, { name })}
      >
        {name}
      </span>
      {(branch || detached) && (
        <span
          className="flex max-w-full min-w-0 items-center gap-1 text-xs text-muted desk:gap-1.5 desk:rounded-control desk:bg-muted-ground desk:px-2 desk:py-1"
          title={branch ? fill(l.branch, { name: branch }) : fill(l.detached, { commit: detached })}
          data-git-head=""
        >
          <Icon name={branch ? "git-branch" : "git-commit"} />
          <bdi translate="no" className="truncate font-mono">
            {branch || `HEAD · ${detached}`}
          </bdi>
        </span>
      )}
      {id && (
        <code
          title={id}
          className="hidden max-w-full min-w-0 truncate text-xs text-muted desk:col-span-full desk:block trio:col-span-1"
        >
          {id}
        </code>
      )}
    </div>
  );
}

interface BarProps {
  readAt?: number;
  spec?: Pick<Spec, "id" | "title">;
  children?: ReactNode;
}

// The list and each spec keep the same project and actions. The first failed
// reading only has a retry button until there is data to refresh.
export function Bar({ readAt, spec, children }: BarProps) {
  const l = useLabels();
  const language = useLanguage();
  const time = readAt === undefined ? "" : formatTime(readAt, language);
  return (
    <header className="grid min-h-header border-b border-line bg-panel">
      <div
        className={`${page} grid grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-1 px-2 desk:grid-cols-[auto_minmax(0,1fr)_auto_auto] desk:gap-x-4`}
      >
        <Brand />
        <Project id={spec?.id} />
        {readAt !== undefined && (
          <div className="col-span-full row-start-2 flex items-center gap-3 px-1 pb-1.5 desk:contents">
            {spec && (
              <h1
                className="line-clamp-2 min-w-0 flex-1 text-sm leading-title font-semibold desk:hidden"
                data-written=""
              >
                {spec.title}
              </h1>
            )}
            <time
              dateTime={new Date(readAt).toISOString()}
              className="flex shrink-0 items-center gap-1.5 text-xs whitespace-nowrap text-muted tabular-nums desk:text-sm"
              data-read-at={readAt}
            >
              <Icon name="clock" />
              <span className="desk:max-trio:sr-only">{fill(l.readAt, { time })}</span>
              <span aria-hidden="true" translate="no" className="hidden desk:max-trio:inline">
                {time}
              </span>
            </time>
          </div>
        )}
        <div className="col-start-3 row-start-1 flex items-center gap-1 desk:col-start-4 desk:gap-2">
          {readAt === undefined ? (
            <ReadAgain label={l.readAgain} failed />
          ) : (
            <div className="bar-refresh flex items-center">
              <ReadAgain label={l.readAgain} />
              <span aria-hidden="true" className="h-4 w-px bg-line" />
              <AutoRefresh />
            </div>
          )}
          {children}
          <Theme />
        </div>
      </div>
    </header>
  );
}
