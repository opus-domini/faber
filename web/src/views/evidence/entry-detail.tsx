import { useRouter } from "@tanstack/react-router";
import { Fragment } from "react";
import type { Event } from "../../api.gen";
import { Inline } from "../../components/inline";
import { correctsOf, namedBy, sinceThen, wordsOf } from "../../domain/entries";
import { fill, useLabels } from "../../i18n/labels";
import { BackRow, useScreen } from "../../navigation/screen";
import { evidenceAt } from "../../navigation/search";
import { Around } from "../../spec/around";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Reviewed } from "../../spec/marks";
import { About } from "./about";
import { EntryLink } from "./entry-link";
import { EntryWords } from "./entry-words";
import { headLeft } from "./left";
import { Neighbors } from "./neighbors";
import { Says, passageOf } from "./says";
import type { Chosen } from "./selection";

// EntryDetail shows one entry as a thread: what it did and what is left of it
// under its title, then the items it names, what it says, and the other
// entries on the same items.
export function EntryDetail({ chosen, entry }: { chosen: Chosen; entry: Event }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, search, rows } = chosen;
  const { plan, execution } = spec.records;
  const at = rows.indexOf(entry);
  const written = wordsOf(entry);
  // The entry a correction is about stands on a line of its own.
  const words = written.filter((word) => word !== "Corrects");
  const items = [...plan.items, ...plan.final];
  const since = sinceThen(entry, execution.events, items);
  const named = namedBy(entry, items);
  const passage = passageOf(entry, execution.html);
  // A milestone named without an item is the subject of the text.
  const lone =
    passage && named.length === 1 && !named[0]!.items.length ? named[0]!.group : undefined;
  const others = [
    { by: "corrects", label: l.wordCorrects, ids: correctsOf(entry) },
    { by: "corrected", label: l.correctedByEntry, ids: since.correctedBy },
    { by: "repairs", label: l.repairs, ids: entry.repairs },
    { by: "repaired", label: l.repairedBy, ids: since.repairedBy },
    { by: "superseded", label: l.supersededBy, ids: since.replacedBy },
  ].filter(({ ids }) => ids.length > 0);
  const left = headLeft(l, written, since);
  useScreen("evidence-back", entry.id);

  const around = (screen: boolean) => (
    <Around
      origin={screen ? "evidence-screen" : "evidence"}
      ids={rows.map(({ id }) => id)}
      id={entry.id}
      screen={screen}
      linkTo={(id) => ({
        to: "/specs/$month/$day/evidence",
        params,
        search: evidenceAt(search, { entry: id }),
        ...(screen && { state: true, replace: true }),
      })}
    />
  );
  return (
    <div className="space-y-3">
      {execution.events.length > 1 && (
        <BackRow
          id="evidence-back"
          label={l.backToEvidence}
          toList={() =>
            void router.navigate({
              to: "/specs/$month/$day/evidence",
              params,
              search: evidenceAt(search, { entry: undefined }),
            })
          }
          place={
            at >= 0
              ? { index: at + 1, text: fill(l.entryPlace, { n: at + 1, total: rows.length }) }
              : undefined
          }
          around={around(true)}
        >
          {l.evidence}
        </BackRow>
      )}
      <article
        className="@container overflow-clip rounded-panel border border-line bg-panel"
        aria-labelledby="evidence-entry"
        data-panel="evidence-entry"
        data-entry-detail={entry.line}
      >
        <header className="space-y-2 border-b border-line px-4 py-3 text-sm">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 desk:min-h-7">
            <DeclarationPill id={entry.id} />
            <span className="order-last basis-full @md:order-none @md:basis-auto">
              <Reviewed evaluation={entry} />
            </span>
            <LineLink
              params={params}
              record="execution"
              line={entry.line}
              id="evidence-entry-read"
              bare
            />
            {around(false)}
          </div>
          <h3
            id="evidence-entry"
            className="max-w-measure text-lg/snug font-semibold break-words"
            data-written=""
          >
            <Inline text={entry.title} />
          </h3>
          {words.length > 0 && (
            <p className="flex flex-wrap items-baseline gap-x-4 gap-y-1" data-standing="">
              <span className="font-semibold">
                <EntryWords words={words} open={since.open.n > 0} />
              </span>
              {left && <span className="text-muted">{left}</span>}
            </p>
          )}
          {others.length > 0 && (
            <dl className="grid items-baseline gap-x-3 gap-y-1 @sm:grid-cols-[auto_minmax(0,1fr)]">
              {others.map(({ by, label, ids }) => (
                <Fragment key={by}>
                  <dt className="text-muted">{label}</dt>
                  <dd className="space-y-1">
                    {ids.map((id) => (
                      <EntryLink
                        key={id}
                        entry={id}
                        id={`evidence-${by}-${entry.id}-${id}`}
                        className="group flex min-h-target items-baseline gap-x-2.5 rounded-control text-ink desk:min-h-0"
                      >
                        <code className="shrink-0 text-xs text-accent" translate="no">
                          {id}
                        </code>
                        <span className="min-w-0 break-words group-hover:underline" data-written="">
                          <Inline
                            text={execution.events.find((each) => each.id === id)?.title ?? ""}
                          />
                        </span>
                      </EntryLink>
                    ))}
                  </dd>
                </Fragment>
              ))}
            </dl>
          )}
        </header>
        {/* The parts start afresh with each entry, and the head keeps the focus
            of the arrow that led to it. */}
        <div key={entry.id} className="px-4 pt-4">
          {named.length > 0 && !lone && <About entry={entry} named={named} since={since} />}
          <Says entry={entry} passage={passage} milestone={lone} />
          <Neighbors entry={entry} items={items} told={others.flatMap(({ ids }) => ids)} />
        </div>
      </article>
    </div>
  );
}
