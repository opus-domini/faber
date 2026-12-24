import { Link, useRouter } from "@tanstack/react-router";
import { Fragment, useState } from "react";
import type { Event } from "../../api.gen";
import { Inline } from "../../components/inline";
import { Heading } from "../../components/panel";
import { correctsOf, wordsOf } from "../../domain/entries";
import { earlierOn } from "../../domain/log";
import { count, fill, useLabels } from "../../i18n/labels";
import { useNavigation } from "../../navigation/place";
import { BackRow, useScreen } from "../../navigation/screen";
import { evidenceAt } from "../../navigation/search";
import { EntryLines, EntryText } from "../../spec/entry-lines";
import { EntryLinks } from "../../spec/entry-links";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Reviewed } from "../../spec/marks";
import type { Chosen } from "./selection";

const target = "inline-flex min-h-target items-center rounded-control hover:underline desk:min-h-0";

// moreButton asks for the entries or the rows that a part keeps behind their
// count.
const moreButton =
  "inline-flex min-h-target items-center rounded-control text-sm font-medium text-accent underline underline-offset-4 desk:min-h-6";

// EntryDetail shows one entry whole: its title, when and at which revision it
// was recorded, the entries it answers or that answer it, its lines, its text
// and the entries before it on the same items.
export function EntryDetail({ chosen, entry }: { chosen: Chosen; entry: Event }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, search, rows } = chosen;
  const { execution } = spec.records;
  const repairedBy = execution.events.filter(({ repairs }) => repairs.includes(entry.id));
  const correctedBy = execution.events.filter((event) => correctsOf(event).includes(entry.id));
  const others = [
    { label: l.repairs, ids: entry.repairs },
    { label: l.repairedBy, ids: repairedBy.map(({ id }) => id) },
    { label: l.correctedByEntry, ids: correctedBy.map(({ id }) => id) },
  ].filter(({ ids }) => ids.length > 0);
  const at = rows.indexOf(entry);
  const earlier = earlierOn(entry, execution.events);
  useScreen("evidence-back", entry.id);
  const toList = () =>
    void router.navigate({
      to: "/specs/$month/$day/evidence",
      params,
      search: evidenceAt(search, { entry: undefined }),
    });
  return (
    <div className="space-y-3">
      <BackRow
        id="evidence-back"
        label={l.backToEvidence}
        toList={toList}
        place={
          at >= 0
            ? { index: at + 1, text: fill(l.entryPlace, { n: at + 1, total: rows.length }) }
            : undefined
        }
      >
        {l.evidence}
      </BackRow>
      <article
        className="overflow-clip rounded-panel border border-line bg-panel"
        aria-labelledby="evidence-entry"
        data-panel="evidence-entry"
        data-entry-detail={entry.line}
      >
        <header className="space-y-2.5 border-b border-line px-4 py-3 text-sm">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <DeclarationPill id={entry.id} />
            <Reviewed evaluation={entry} />
            <LineLink
              params={params}
              record="execution"
              line={entry.line}
              id="evidence-entry-read"
            />
          </div>
          <h3
            id="evidence-entry"
            className="max-w-measure text-base/snug font-semibold break-words"
            data-written=""
          >
            <Inline text={entry.title} />
          </h3>
          {others.length > 0 && (
            <dl className="grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-6 gap-y-1.5">
              {others.map(({ label, ids }) => (
                <Fragment key={label}>
                  <dt className="text-muted">{label}</dt>
                  <dd className="flex flex-wrap gap-1.5">
                    {ids.map((id) => (
                      <Link
                        key={id}
                        id={`evidence-related-${entry.id}-${id}`}
                        to="/specs/$month/$day/evidence"
                        params={params}
                        search={{ entry: id }}
                        className={target}
                      >
                        <DeclarationPill id={id} size="sm" />
                      </Link>
                    ))}
                  </dd>
                </Fragment>
              ))}
            </dl>
          )}
        </header>
        <div className="space-y-5 px-4 py-4">
          <div className="space-y-4">
            {wordsOf(entry).includes("Archived") && (
              <p className="text-sm text-muted" data-archive-notice="">
                {l.archiveNotice}
              </p>
            )}
            <EntryLines entry={entry} origin={`evidence-${entry.id}`} />
            <EntryText entry={entry} />
          </div>
          {earlier.length > 0 && <Earlier key={entry.id} entry={entry} entries={earlier} />}
        </div>
      </article>
    </div>
  );
}

const nearest = 3;

// Earlier lists the entries before this one on its items. The nearest ones
// say what it followed, and the others wait behind their count.
function Earlier({ entry, entries }: { entry: Event; entries: Event[] }) {
  const l = useLabels();
  const { returnFocus } = useNavigation();
  const origin = `earlier-${entry.id}`;
  const others = entries.slice(nearest);
  const [all, setAll] = useState(() =>
    others.some((each) => returnFocus === `entry-${origin}-${each.id}`),
  );
  return (
    <section aria-labelledby="evidence-earlier" className="space-y-2" data-earlier="">
      <Heading id="evidence-earlier" title={l.earlierOnItems} aside={entries.length} />
      <EntryLinks origin={origin} entries={all ? entries : entries.slice(0, nearest)} />
      {others.length > 0 && (
        <button
          type="button"
          onClick={() => setAll(!all)}
          aria-expanded={all}
          id="evidence-earlier-toggle"
          className={moreButton}
        >
          {all ? l.hideEarlierEntries : count(l, "showEarlierEntries", others.length)}
        </button>
      )}
    </section>
  );
}
