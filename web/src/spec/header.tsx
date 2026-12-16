import type { Spec } from "../api.gen";
import { Brand } from "../app/bar";
import { ReadAgain } from "../app/read-again";
import { Theme } from "../app/theme";
import { Icon } from "../components/icons";
import { page } from "../components/layout";
import { fill, useLabels, useLanguage } from "../i18n/labels";
import { formatTime } from "../i18n/time";
import { openSources } from "./sources";

// SpecBar is the bar of a spec: the brand, the dated ID, the time of the last
// reading with the control to read again, Sources and Theme. At 760 px and
// under it holds the title in place of the ID, and the time under the rest.
export function SpecBar({ spec, readAt }: { spec: Spec; readAt: number }) {
  const l = useLabels();
  const language = useLanguage();
  return (
    <header className="border-b border-line bg-panel">
      <div
        className={`${page} flex flex-wrap items-center gap-1 px-2 desk:h-header desk:flex-nowrap desk:gap-3`}
      >
        <Brand />
        <code className="hidden truncate text-xs text-muted desk:block">{spec.id}</code>
        <h1
          className="line-clamp-2 min-w-0 flex-1 text-sm leading-title font-semibold desk:hidden"
          data-written=""
        >
          {spec.title}
        </h1>
        <p
          className="order-last flex basis-full items-center gap-1 px-1 pb-1.5 text-xs text-muted desk:order-none desk:ml-auto desk:basis-auto desk:p-0 desk:text-sm"
          data-read-at={readAt}
        >
          <Icon name="clock" />
          {fill(l.readAt, { time: formatTime(readAt, language) })}
        </p>
        <ReadAgain label={l.readAgain} />
        <button
          type="button"
          onClick={openSources}
          aria-label={l.sources}
          aria-haspopup="dialog"
          className="flex h-target min-w-target shrink-0 items-center justify-center gap-2 rounded-control px-2 text-sm font-medium text-ink hover:bg-hover"
          id="sources-button"
        >
          <Icon name="file-text" />
          <span className="hidden desk:inline">{l.sources}</span>
        </button>
        <Theme />
      </div>
    </header>
  );
}
