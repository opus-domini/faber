import { Link } from "@tanstack/react-router";
import { useState } from "react";
import type { Event, Item } from "../api.gen";
import { ClampToggle, useClamp } from "../components/clamp";
import { Icon } from "../components/icons";
import { Inline } from "../components/inline";
import { Mark } from "../components/mark";
import { historyOf } from "../domain/checklist";
import { aboutItem, wordsOf } from "../domain/entries";
import { useLabels } from "../i18n/labels";
import { statusLabel } from "../i18n/status";
import { useNavigation } from "../navigation/place";
import { useSpec } from "./context";
import { EntryLines, EntryText } from "./entry-lines";
import { ExitLabel } from "./exit";
import { LineLink } from "./line-link";
import { Reviewed } from "./marks";

// EntryHistory shows the entries that name an item, the newest first, each by
// its word and its title, so the list tells how the item got where it stands.
// The entry that says where it stands is open, with what came after it, and the
// earlier ones open in their place. Back to a link inside one of them finds it
// open. A brief history shows the first lines of the text of each entry and the
// rest on request, but for a reopening, whose reason is always whole.
export function EntryHistory({
  item,
  entries,
  keeps,
  brief = false,
}: {
  item: Item;
  entries: Event[];
  keeps?: (entry: Event) => boolean;
  brief?: boolean;
}) {
  return (
    <ol className="divide-y divide-line border-t border-line" data-history={item.id}>
      {historyOf(item, entries, keeps).map(({ entry, stands }) => (
        <Entry
          key={entry.id}
          item={item}
          entry={entry}
          brief={brief}
          alone={entries.length === 1}
          stands={stands}
        />
      ))}
    </ol>
  );
}

// Entry is what an entry says of one item: its word, when it was recorded and
// its title, over its lines about the item and its text. A correction names no
// item, so it shows whole.
function Entry({
  item,
  entry,
  brief,
  alone,
  stands,
}: {
  item: Item;
  entry: Event;
  brief: boolean;
  alone: boolean;
  stands: boolean;
}) {
  const l = useLabels();
  const { params } = useSpec();
  const { returnFocus } = useNavigation();
  const origin = `history-${item.id}-${entry.id}`;
  const [open, setOpen] = useState(() => stands || returnFocus.startsWith(`${origin}-`));
  const own = aboutItem(entry, item.id);
  const lines = own.length ? own : entry.outcomes;
  const words = wordsOf({ ...entry, outcomes: lines });
  const clamp = useClamp<HTMLDivElement>(!brief || words.includes("Reopened"));
  const title = <Inline text={entry.title} />;
  return (
    <li className="py-3 text-sm last:pb-0" data-item-entry={entry.line} data-words={words.join()}>
      <div className="relative space-y-1">
        <div className="pointer-events-none relative z-1 flex flex-wrap items-center gap-x-3 gap-y-1 pr-6">
          {words.map((word) => (
            <Mark key={word} token={word} label={statusLabel(l, word)} ground={false} />
          ))}
          <code className="text-xs text-muted" translate="no">
            {entry.id}
          </code>
          <Reviewed evaluation={entry} brief />
        </div>
        <h5
          className={`break-words ${open ? "font-semibold" : ""}`}
          data-written=""
          data-entry-title=""
        >
          {alone ? (
            title
          ) : (
            <button
              type="button"
              onClick={() => setOpen(!open)}
              aria-expanded={open}
              aria-controls={open ? origin : undefined}
              id={`${origin}-toggle`}
              className="min-h-target rounded-control text-left before:absolute before:-inset-x-2 before:-inset-y-1.5 before:rounded-control hover:before:bg-hover desk:min-h-0"
            >
              <span className="relative">{title}</span>
              <span className={`absolute top-0.5 right-0 text-muted ${open ? "rotate-180" : ""}`}>
                <Icon name="chevron-down" />
              </span>
            </button>
          )}
        </h5>
      </div>
      {open && (
        <div className="mt-2 space-y-2.5" id={origin}>
          <EntryLines
            entry={entry}
            lines={lines}
            origin={origin}
            {...(own.length ? { item: item.id } : {})}
          />
          {entry.text && (
            <div className={clamp.className} ref={clamp.ref}>
              <EntryText entry={entry} />
            </div>
          )}
          {clamp.offered && <ClampToggle clamp={clamp} more={l.showWholeEntry} less={l.showLess} />}
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <Link
              to="/specs/$month/$day/evidence"
              params={params}
              search={{ entry: entry.id }}
              id={`${origin}-entry`}
              className="inline-flex min-h-target items-center gap-1 rounded-control font-mono text-xs whitespace-nowrap text-accent hover:underline desk:min-h-0 [&>svg]:size-3"
              translate="no"
            >
              <ExitLabel>{entry.id}</ExitLabel>
            </Link>
            <LineLink id={`${origin}-read`} params={params} record="execution" line={entry.line} />
          </div>
        </div>
      )}
    </li>
  );
}
