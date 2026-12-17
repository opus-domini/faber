import { Link, useRouter } from "@tanstack/react-router";
import type { Event } from "../../api.gen";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { Heading, Panel } from "../../components/panel";
import { kindOf, stateOf } from "../../domain/checklist";
import { milestoneOf } from "../../domain/facts";
import { earlierOn } from "../../domain/log";
import { fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { BackRow, useScreen } from "../../navigation/screen";
import { evidenceAt } from "../../navigation/search";
import { LineLink } from "../../spec/line-link";
import { Status, Phase, StateIcon } from "../../spec/marks";
import type { Chosen } from "./selection";

// EntryDetail shows one entry whole, with the items it names, each leading to
// the Plan, and the entries before it on those items.
export function EntryDetail({ chosen, entry }: { chosen: Chosen; entry: Event }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, search, rows } = chosen;
  const plan = spec.records.plan;
  const related = spec.records.execution.events.filter(
    (event) => event.id === entry.corrects || event.corrects === entry.id,
  );
  const groups = entry.milestones.length ? entry.milestones : [entry.group];
  const heading: Record<string, string> = {
    Archived: l.archiveNotice,
    Reopened: l.reopenReason,
    Observed: l.observation,
    Corrected: l.correction,
  };
  const at = rows.indexOf(entry);
  const earlier = earlierOn(entry, spec.records.execution.events);
  useScreen("evidence-back", entry.id);
  const toList = () =>
    void router.navigate({
      to: "/specs/$month/$day/evidence",
      params,
      search: evidenceAt({ entry: undefined, phase: search.phase, action: search.action }),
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
      <Panel
        title={fill(l.entry, { id: entry.id })}
        id="evidence-entry"
        aside={
          <LineLink params={params} record="execution" line={entry.line} id="evidence-entry-read" />
        }
      >
        <div className="space-y-4 px-4 py-3" data-entry-detail={entry.line}>
          <div className="space-y-2">
            <Status token={entry.action} />
            {related.map((event) => (
              <Link
                key={event.id}
                id={`evidence-related-${entry.id}-${event.id}`}
                to="/specs/$month/$day/evidence"
                params={params}
                search={{ entry: event.id }}
                className="ml-2 text-accent hover:underline"
              >
                {fill(event.id === entry.corrects ? l.correctsEntry : l.correctedBy, {
                  id: event.id,
                })}
              </Link>
            ))}
            <dl className="grid grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-4 gap-y-1 text-sm">
              {entry.findings.length > 0 && (
                <>
                  <dt className="text-muted">{l.review}</dt>
                  <dd className="flex flex-wrap gap-2">
                    {entry.findings.map((id) => {
                      const raised = spec.records.review.evaluations.find((e) =>
                        e.open.includes(id),
                      );
                      return raised ? (
                        <Link
                          key={id}
                          id={`evidence-finding-${entry.id}-${id}`}
                          to="/specs/$month/$day/review"
                          params={params}
                          search={{ rv: raised.id, finding: id }}
                          className="font-mono text-accent hover:underline"
                        >
                          {id}
                        </Link>
                      ) : (
                        <code key={id}>{id}</code>
                      );
                    })}
                  </dd>
                </>
              )}
              <dt className="text-muted">{l.date}</dt>
              <dd translate="no">{entry.date}</dd>
              <dt className="text-muted">{l.phase}</dt>
              <dd className="flex">
                <Phase phase={entry.phase} />
              </dd>
              <dt className="text-muted">{l.revision}</dt>
              <dd>
                <code className="text-xs break-words" data-revision={entry.revision}>
                  {entry.revision}
                </code>
              </dd>
            </dl>
          </div>
          <section aria-labelledby="evidence-text" className="space-y-2">
            <Heading id="evidence-text" title={heading[entry.action] ?? l.whatWasVerified} />
            <p
              className="max-w-measure leading-relaxed break-words whitespace-pre-line"
              data-written=""
              data-entry-whole=""
            >
              <Inline text={entry.text} />
            </p>
          </section>
          <section aria-labelledby="evidence-items" className="space-y-2">
            <Heading
              id="evidence-items"
              title={entry.ids.length > 0 ? l.itemsItNames : l.eventScope}
              aside={entry.ids.length > 0 ? entry.ids.length : undefined}
            />
            {entry.ids.length === 0 ? (
              <ul className="space-y-1">
                {groups.map((group) => {
                  const milestone = plan.milestones.find((m) => m.id === group);
                  return (
                    <li key={group}>
                      <Link
                        id={`evidence-group-${entry.id}-${group}`}
                        to="/specs/$month/$day/plan"
                        params={params}
                        search={{ m: group === "FINAL" ? "final" : group }}
                        className="text-sm text-accent hover:underline"
                        data-event-group={group}
                      >
                        {milestone ? (
                          <span data-written="">
                            {milestone.id} · {milestone.text}
                          </span>
                        ) : (
                          l.finalChecks
                        )}
                      </Link>
                    </li>
                  );
                })}
              </ul>
            ) : (
              <ul className="flex flex-wrap gap-1.5" data-entry-items="">
                {entry.ids.map((id) => {
                  const item = plan.items.concat(plan.final).find((each) => each.id === id);
                  return (
                    <li key={id}>
                      <Link
                        to="/specs/$month/$day/plan"
                        params={params}
                        search={{ m: milestoneOf(id), item: id }}
                        id={`evidence-item-${id}`}
                        className="inline-flex min-h-target items-center gap-1.5 rounded-control border border-line px-2 text-sm text-ink hover:bg-hover desk:min-h-8"
                        data-entry-item={id}
                      >
                        {item && (
                          <StateIcon state={stateOf(item, plan.items, spec.summary.reopenings)} />
                        )}
                        <code className="font-semibold text-accent" title={item?.text}>
                          {id}
                        </code>
                        <span className="sr-only">
                          <Phrase
                            label={
                              milestoneOf(id) === "final" ? l.finalChecks : l[`kind${kindOf(id)}`]
                            }
                            values={{ milestone: <span translate="no">{milestoneOf(id)}</span> }}
                          />
                        </span>
                      </Link>
                    </li>
                  );
                })}
              </ul>
            )}
          </section>
          {earlier.length > 0 && (
            <section
              aria-labelledby="evidence-earlier"
              className="space-y-1 border-t border-line pt-3"
            >
              <Heading id="evidence-earlier" title={l.earlierOnItems} aside={earlier.length} />
              <ul data-earlier="">
                {earlier.map((event) => (
                  <li key={event.id}>
                    <Link
                      to="/specs/$month/$day/evidence"
                      params={params}
                      search={evidenceAt(
                        // An entry the filters leave out leads to the whole log.
                        rows.includes(event)
                          ? { entry: event.id, phase: search.phase, action: search.action }
                          : { entry: event.id, phase: undefined, action: undefined },
                      )}
                      resetScroll={false}
                      className="-mx-2 flex min-h-target items-start gap-2 rounded-control px-2 py-1.5 text-sm text-ink hover:bg-hover desk:min-h-9"
                      id={`evidence-earlier-${entry.id}-${event.id}`}
                      data-earlier-entry={event.line}
                    >
                      <span className="flex shrink-0">
                        <Status token={event.action} />
                      </span>
                      <span className={`min-w-0 flex-1 text-muted ${rowText}`} data-written="">
                        <Inline text={event.text} />
                      </span>
                      <code className="shrink-0 pt-0.5 text-xs text-accent" translate="no">
                        L{event.line}
                      </code>
                    </Link>
                  </li>
                ))}
              </ul>
            </section>
          )}
        </div>
      </Panel>
    </div>
  );
}
