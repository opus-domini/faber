import { Link, useRouter } from "@tanstack/react-router";
import { useState } from "react";
import type { Event } from "../../api.gen";
import { moreButton } from "../../components/clamp";
import { Inline } from "../../components/inline";
import { Heading } from "../../components/panel";
import { milestoneOf } from "../../domain/facts";
import { earlierOn } from "../../domain/log";
import { raisedIn } from "../../domain/verdicts";
import { count, fill, useLabels } from "../../i18n/labels";
import { useNavigation } from "../../navigation/place";
import { BackRow, useScreen } from "../../navigation/screen";
import { evidenceAt } from "../../navigation/search";
import { EntryLinks } from "../../spec/entry-links";
import { EntryText } from "../../spec/entry-text";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Phase, Status } from "../../spec/marks";
import type { Chosen } from "./selection";

const target = "inline-flex min-h-target items-center rounded-control hover:underline desk:min-h-0";

// EntryDetail shows one entry whole: what it did, when and at which revision,
// the section, the items and the findings it names, what it says, and the
// entries before it on those items.
export function EntryDetail({ chosen, entry }: { chosen: Chosen; entry: Event }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, search, rows } = chosen;
  const { plan, execution } = spec.records;
  const related = execution.events.filter(
    (event) => event.id === entry.corrects || event.corrects === entry.id,
  );
  const sections = entry.milestones.length ? entry.milestones : [entry.group];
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
        <header className="space-y-3 border-b border-line px-4 py-3 text-sm">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <h3 id="evidence-entry" className="flex items-center gap-x-3">
              <DeclarationPill id={entry.id} />
              <Status token={entry.action} ground={false} />
            </h3>
            {related.map((event) => (
              <Link
                key={event.id}
                id={`evidence-related-${entry.id}-${event.id}`}
                to="/specs/$month/$day/evidence"
                params={params}
                search={{ entry: event.id }}
                className={`${target} text-accent`}
              >
                {fill(event.id === entry.corrects ? l.correctsEntry : l.correctedBy, {
                  id: event.id,
                })}
              </Link>
            ))}
            <span className="ml-auto">
              <LineLink
                params={params}
                record="execution"
                line={entry.line}
                id="evidence-entry-read"
              />
            </span>
          </div>
          <dl className="grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-6 gap-y-2">
            <dt className="text-muted">{l.date}</dt>
            <dd translate="no">{entry.date}</dd>
            <dt className="text-muted">{l.phase}</dt>
            <dd className="flex">
              <Phase phase={entry.phase} />
            </dd>
            <dt className="text-muted">{l.revision}</dt>
            <dd>
              <code className="text-xs break-words" translate="no" data-revision={entry.revision}>
                {entry.revision}
              </code>
            </dd>
            <dt className="text-muted">{l.section}</dt>
            <dd>
              <ul className="space-y-1">
                {sections.map((section) => {
                  const milestone = plan.milestones.find((m) => m.id === section);
                  return (
                    <li key={section}>
                      <Link
                        id={`evidence-group-${entry.id}-${section}`}
                        to="/specs/$month/$day/plan"
                        params={params}
                        search={{ m: section === "FINAL" ? "final" : section }}
                        className={`${target} text-ink`}
                        data-event-group={section}
                      >
                        {milestone ? (
                          <span data-written="">
                            {milestone.id} · <Inline text={milestone.text} />
                          </span>
                        ) : (
                          l.finalChecks
                        )}
                      </Link>
                    </li>
                  );
                })}
              </ul>
            </dd>
            <dt className="text-muted">{l.items}</dt>
            <dd>
              {entry.ids.length === 0 ? (
                <span className="text-muted" data-no-item="">
                  {l.entryNamesNoItem}
                </span>
              ) : (
                <ul className="flex flex-wrap gap-x-2 gap-y-1.5" data-entry-items="">
                  {entry.ids.map((id) => (
                    <li key={id}>
                      <Link
                        to="/specs/$month/$day/plan"
                        params={params}
                        search={{ m: milestoneOf(id), item: id }}
                        id={`evidence-item-${id}`}
                        className={target}
                        title={plan.items.concat(plan.final).find((each) => each.id === id)?.text}
                        data-entry-item={id}
                        data-written=""
                      >
                        <DeclarationPill id={id} size="sm" />
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
            </dd>
            {entry.findings.length > 0 && (
              <>
                <dt className="text-muted">{l.findingsTitle}</dt>
                <dd>
                  <ul className="flex flex-wrap gap-x-2 gap-y-1.5" data-entry-findings="">
                    {entry.findings.map((id) => {
                      const raised = raisedIn(spec, id);
                      const pill = <DeclarationPill id={id} size="sm" />;
                      return (
                        <li key={id}>
                          {raised ? (
                            <Link
                              id={`evidence-finding-${entry.id}-${id}`}
                              to="/specs/$month/$day/review"
                              params={params}
                              search={{ rv: raised.evaluation.id, finding: id }}
                              className={target}
                            >
                              {pill}
                            </Link>
                          ) : (
                            pill
                          )}
                        </li>
                      );
                    })}
                  </ul>
                </dd>
              </>
            )}
          </dl>
        </header>
        <div className="space-y-5 px-4 py-4">
          <section aria-labelledby="evidence-text" className="space-y-2">
            <Heading id="evidence-text" title={l.whatTheEntrySays} />
            {entry.action === "Archived" && (
              <p className="text-sm text-muted" data-archive-notice="">
                {l.archiveNotice}
              </p>
            )}
            <EntryText entry={entry} />
          </section>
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
