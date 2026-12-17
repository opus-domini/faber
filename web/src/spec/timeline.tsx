import type { Event } from "../api.gen";
import { ClampToggle, useClamp } from "../components/clamp";
import { Icon } from "../components/icons";
import { Inline } from "../components/inline";
import { inkClass, lookOf } from "../components/states";
import { shortRevision } from "../domain/facts";
import { fill, useLabels } from "../i18n/labels";
import { Phrase } from "../i18n/phrase";
import { statusLabel } from "../i18n/status";
import type { SpecParams } from "./context";
import { LineLink } from "./line-link";
import { Phase } from "./marks";

// Timeline lists the entries that name an item on a line of time, oldest
// first. Each shows its action, date, phase, revision and line. The reason of
// a reopening is always whole; another entry shows three lines and offers the
// rest only when its text, at the width it has, needs more.
export function Timeline({
  entries,
  item,
  params,
}: {
  entries: Event[];
  item: string;
  params: SpecParams;
}) {
  return (
    <ol data-history={item}>
      {entries.map((entry, i) => (
        <Entry
          key={entry.id}
          entry={entry}
          item={item}
          params={params}
          last={i === entries.length - 1}
        />
      ))}
    </ol>
  );
}

function Entry({
  entry,
  item,
  params,
  last,
}: {
  entry: Event;
  item: string;
  params: SpecParams;
  last: boolean;
}) {
  const l = useLabels();
  const look = lookOf(entry.action);
  const others = entry.ids.filter((id) => id !== item);
  const clamp = useClamp<HTMLParagraphElement>(entry.action === "Reopened");
  return (
    <li className="flex gap-2.5" data-item-entry={entry.line}>
      <span className={`flex flex-col items-center ${inkClass[look.tone]}`}>
        {/* Level with the first line, which a phone makes 44 px tall for the touch. */}
        <span className="flex h-target items-center desk:h-6">
          <Icon name={look.icon} />
        </span>
        {!last && <span className="mt-1 w-px flex-1 bg-line" />}
      </span>
      <div className={`min-w-0 flex-1 space-y-1 ${last ? "" : "pb-2.5"}`}>
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
          <b
            className={inkClass[look.tone]}
            data-token={entry.action}
            title={fill(l.recordedValue, { value: entry.action })}
          >
            {statusLabel(l, entry.action)}
          </b>
          {entry.corrects && <code translate="no">{entry.corrects}</code>}
          <span className="text-muted" translate="no">
            {entry.date}
          </span>
          {/* On a phone the phase and the revision take a line of their own. */}
          <span className="order-last flex min-w-0 basis-full items-center gap-2 desk:order-none desk:basis-auto">
            <Phase phase={entry.phase} />
            <code className="min-w-0 truncate text-xs text-muted" title={entry.revision}>
              {shortRevision(entry.revision)}
            </code>
          </span>
          <span className="ml-auto">
            <LineLink
              id={`timeline-${item}-${entry.id}`}
              params={params}
              record="execution"
              line={entry.line}
              bare
            />
          </span>
        </div>
        <p
          className={`text-sm break-words whitespace-pre-line ${clamp.className}`}
          data-written=""
          data-entry-text=""
          ref={clamp.ref}
        >
          <Inline text={entry.text} />
        </p>
        <div className="flex flex-wrap items-center gap-x-3 text-xs text-muted">
          {clamp.offered && <ClampToggle clamp={clamp} less={l.showLess} more={l.showWholeEntry} />}
          {others.length > 0 && (
            <span>
              {others.length > 3 ? (
                fill(l.recordedWithMany, { n: others.length })
              ) : (
                <Phrase
                  label={l.recordedWith}
                  values={{ ids: <code translate="no">{others.join(", ")}</code> }}
                />
              )}
            </span>
          )}
        </div>
      </div>
    </li>
  );
}
