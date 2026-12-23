import { Link } from "@tanstack/react-router";
import { useState } from "react";
import type { Event, Item } from "../api.gen";
import { ClampToggle, moreButton, useClamp } from "../components/clamp";
import { Inline } from "../components/inline";
import { historyOf } from "../domain/checklist";
import { aboutItem, wordsOf } from "../domain/entries";
import { shortRevision } from "../domain/facts";
import { count, useLabels } from "../i18n/labels";
import { useNavigation } from "../navigation/place";
import { useSpec } from "./context";
import { EntryLines, EntryText } from "./entry-lines";
import { LineLink } from "./line-link";
import { DeclarationPill } from "./marks";

// EntryHistory shows the entries that name an item. The one that says where
// the item stands is whole, with what came after it. The earlier ones wait
// behind their count, and Back to a link of one of them finds it open. A brief
// history shows the first lines of the text of each entry and the rest on
// request, but for a reopening, whose reason is always whole.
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
  const l = useLabels();
  const { returnFocus } = useNavigation();
  const { now, earlier } = historyOf(item, entries, keeps);
  const [all, setAll] = useState(() =>
    earlier.some((entry) => returnFocus.startsWith(`${originOf(item, entry)}-`)),
  );
  const list = `history-${item.id}`;
  return (
    <div className="space-y-2.5" data-history={item.id}>
      <ol className="space-y-2.5" data-history-now="">
        {now.map((entry) => (
          <EntryCard key={entry.id} item={item} entry={entry} brief={brief} />
        ))}
      </ol>
      {earlier.length > 0 && (
        <button
          type="button"
          onClick={() => setAll(!all)}
          aria-expanded={all}
          aria-controls={list}
          id={`${list}-toggle`}
          className={moreButton}
        >
          {all ? l.hideEarlierEntries : count(l, "showEarlierEntries", earlier.length)}
        </button>
      )}
      <ol id={list} className="space-y-2.5" hidden={!all} data-history-earlier="">
        {all &&
          earlier.map((entry) => (
            <EntryCard key={entry.id} item={item} entry={entry} brief={brief} />
          ))}
      </ol>
    </div>
  );
}

function originOf(item: Item, entry: Event) {
  return `history-${item.id}-${entry.id}`;
}

// EntryCard is what an entry says of one item: its title, when it was recorded
// and its lines about the item. A correction names no item, so it shows whole.
function EntryCard({ item, entry, brief }: { item: Item; entry: Event; brief: boolean }) {
  const l = useLabels();
  const own = aboutItem(entry, item.id);
  const lines = own.length ? own : entry.outcomes;
  const clamp = useClamp<HTMLDivElement>(!brief || wordsOf(entry).includes("Reopened"));
  const { params } = useSpec();
  const origin = originOf(item, entry);
  return (
    <li className="overflow-clip rounded-control border border-line" data-item-entry={entry.line}>
      <div className="border-b border-line px-3 py-2 text-sm">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <Link
            to="/specs/$month/$day/evidence"
            params={params}
            search={{ entry: entry.id }}
            id={`${origin}-entry`}
            className="inline-flex min-h-target items-center rounded-control hover:underline desk:min-h-0"
          >
            <DeclarationPill id={entry.id} size="sm" />
          </Link>
          <EntryDate entry={entry} />
          <LineLink id={`${origin}-read`} params={params} record="execution" line={entry.line} />
        </div>
        <p className="mt-1 font-semibold break-words" data-written="" data-entry-title="">
          <Inline text={entry.title} />
        </p>
      </div>
      <div className="space-y-2 px-3 py-2.5">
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
      </div>
    </li>
  );
}

// EntryDate says when an entry was recorded and the commit the project held.
export function EntryDate({ entry }: { entry: Event }) {
  return (
    <>
      <span className="text-muted" translate="no">
        {entry.date}
      </span>
      {entry.revision && (
        <code
          className="min-w-0 flex-[1_1_8rem] truncate text-xs text-muted"
          title={entry.revision}
          translate="no"
          data-revision={entry.revision}
        >
          {shortRevision(entry.revision)}
        </code>
      )}
    </>
  );
}
