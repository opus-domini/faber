import { Link } from "@tanstack/react-router";
import { useState } from "react";
import type { Event, Item } from "../api.gen";
import { ClampToggle, moreButton, useClamp } from "../components/clamp";
import { historyOf } from "../domain/checklist";
import { milestoneOf, shortRevision } from "../domain/facts";
import { raisedIn } from "../domain/verdicts";
import { count, useLabels } from "../i18n/labels";
import { useNavigation } from "../navigation/place";
import { useSpec } from "./context";
import { EntryText } from "./entry-text";
import { LineLink } from "./line-link";
import { DeclarationPill, Phase, Status } from "./marks";

// EntryHistory shows the entries that name an item. The one that says where
// the item stands is whole, with what came after it. The earlier ones wait
// behind their count, and Back to a link of one of them finds it open. A brief
// history shows the first lines of each entry and the rest on request, but for
// a reopening, whose reason is always whole, and leaves out the other items the
// entry names.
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

// EntryCard is an entry: what it did and when, its text, and the other items
// and the findings it names.
function EntryCard({ item, entry, brief }: { item: Item; entry: Event; brief: boolean }) {
  const l = useLabels();
  const clamp = useClamp<HTMLDivElement>(!brief || entry.action === "Reopened");
  const { data: spec, params } = useSpec();
  const origin = originOf(item, entry);
  const others = brief ? [] : entry.ids.filter((id) => id !== item.id);
  return (
    <li className="overflow-clip rounded-control border border-line" data-item-entry={entry.line}>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 border-b border-line px-3 py-2 text-sm">
        <Link
          to="/specs/$month/$day/evidence"
          params={params}
          search={{ entry: entry.id }}
          id={`${origin}-entry`}
          className="inline-flex min-h-target items-center rounded-control hover:underline desk:min-h-0"
        >
          <DeclarationPill id={entry.id} size="sm" />
        </Link>
        <Status token={entry.action} ground={false} />
        {entry.corrects && <code translate="no">{entry.corrects}</code>}
        <span className="text-muted" translate="no">
          {entry.date}
        </span>
        <Phase phase={entry.phase} />
        <code
          className="min-w-0 flex-[1_1_8rem] truncate text-xs text-muted"
          title={entry.revision}
          translate="no"
          data-revision={entry.revision}
        >
          {shortRevision(entry.revision)}
        </code>
        <LineLink id={`${origin}-read`} params={params} record="execution" line={entry.line} />
      </div>
      <div className="space-y-2 px-3 py-2.5">
        <div className={clamp.className} ref={clamp.ref}>
          <EntryText entry={entry} />
        </div>
        {clamp.offered && <ClampToggle clamp={clamp} more={l.showWholeEntry} less={l.showLess} />}
      </div>
      {(others.length > 0 || entry.findings.length > 0) && (
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1.5 border-t border-line px-3 py-2 text-xs text-muted">
          <span>{l.entryAlsoNames}</span>
          {others.map((id) => (
            <Link
              key={id}
              to="/specs/$month/$day/plan"
              params={params}
              search={{ m: milestoneOf(id), item: id }}
              id={`${origin}-${id}`}
              className="inline-flex min-h-target items-center hover:underline desk:min-h-0"
            >
              <DeclarationPill id={id} size="sm" />
            </Link>
          ))}
          {entry.findings.map((id) => {
            const raised = raisedIn(spec, id);
            const pill = <DeclarationPill id={id} size="sm" />;
            return raised ? (
              <Link
                key={id}
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: raised.evaluation.id, finding: id }}
                id={`${origin}-${id}`}
                className="inline-flex min-h-target items-center hover:underline desk:min-h-0"
              >
                {pill}
              </Link>
            ) : (
              <span key={id}>{pill}</span>
            );
          })}
        </div>
      )}
    </li>
  );
}
