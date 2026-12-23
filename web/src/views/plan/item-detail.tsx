import { Link, useLocation, useRouter } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Event, Item } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Heading } from "../../components/panel";
import { entriesOf, kindOf, placeOf, stateOf } from "../../domain/checklist";
import { locks, milestoneOf } from "../../domain/facts";
import { count, fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { BackRow, useScreen } from "../../navigation/screen";
import { planAt, type TraceSearch } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";
import { EntryHistory } from "../../spec/entry-history";
import { ExitLabel, exitLink } from "../../spec/exit";
import { ImpactText } from "../../spec/impact";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Phase, ReopenedChip, StateWord } from "../../spec/marks";
import { ItemContent } from "../../spec/record-content";
import type { Chosen } from "./selection";

// ItemDetail shows the chosen item: its text and its line, the criteria and
// the impacts it names, its mark, and the entries that name it. The result of
// a criterion belongs to Trace and Review. At 760 px and under it is a screen of its
// own, with the way back to the list, its place and the items around it.
export function ItemDetail({ chosen, item }: { chosen: Chosen; item: Item }) {
  const l = useLabels();
  const router = useRouter();
  const fromList = useLocation({ select: (location) => location.state.fromList });
  const { spec, params, search } = chosen;
  const state = stateOf(item, chosen.rows, chosen.reopenings);
  const place = placeOf(chosen.visible, item.id);
  const milestone = milestoneOf(item.id);
  const text =
    milestone === "final"
      ? l.finalChecks
      : (spec.records.plan.milestones.find((m) => m.id === milestone)?.text ?? "");
  const entries = entriesOf(item.id, spec.records.execution.events);
  const { requirements } = spec.records;
  useScreen("plan-back", item.id);
  const toList = () =>
    void router.navigate({
      to: "/specs/$month/$day/plan",
      params,
      search: planAt({ m: milestone, item: undefined, filter: search.filter }),
    });
  const step = (id: string | undefined, label: string, which: "previous" | "next") =>
    id ? (
      <Link
        to="/specs/$month/$day/plan"
        params={params}
        search={planAt({ m: milestone, item: id, filter: search.filter })}
        state={{ fromList: fromList === true }}
        replace
        id={`plan-${which}`}
        aria-label={fill(label, { id })}
        className="flex min-h-target flex-1 items-center justify-center gap-1 rounded-control border border-line bg-panel font-mono text-sm hover:bg-hover"
      >
        {which === "previous" && <Icon name="chevron-left" />}
        <span translate="no">{id}</span>
        {which === "next" && <Icon name="chevron-right" />}
      </Link>
    ) : (
      <span className="flex-1" />
    );
  return (
    <div className="space-y-3">
      <BackRow
        id="plan-back"
        label={l.backToList}
        toList={toList}
        place={
          place && {
            index: place.index,
            text: fill(l.itemPlace, { n: place.index, total: place.total }),
          }
        }
      >
        <code>{milestone}</code>
        <span className="truncate" data-written="">
          · {text}
        </span>
      </BackRow>
      <article
        className="overflow-clip rounded-panel border border-line bg-panel"
        aria-labelledby="plan-detail"
        data-panel="plan-detail"
        data-detail={item.id}
      >
        <header className="space-y-2.5 border-b border-line px-4 py-3">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
            <h3 id="plan-detail" className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <DeclarationPill id={item.id} />
              <span className="caps-middle font-normal text-muted">
                <Phrase
                  label={milestone === "final" ? l.finalChecks : l[`kind${kindOf(item.id)}`]}
                  values={{ milestone: <span translate="no">{milestone}</span> }}
                />
              </span>
            </h3>
            {item.phase && <Phase phase={item.phase} />}
            <LineLink params={params} record="plan" line={item.line} id="plan-detail-read" />
            {entries.length > 0 && !locks(spec).evidence && (
              <Link
                to="/specs/$month/$day/evidence"
                params={params}
                search={{ item: item.id }}
                id="plan-detail-evidence"
                className={`${exitLink} ml-auto`}
              >
                <ExitLabel id={item.id}>{l.evidence}</ExitLabel>
              </Link>
            )}
          </div>
          <p className="max-w-measure text-base leading-relaxed break-words" data-written="">
            <Inline text={item.text} />
          </p>
          <ItemContent details={chosen.nested.get(item.line)} />
        </header>
        <div className="space-y-5 px-4 py-4">
          <dl className="grid gap-x-6 gap-y-3 text-sm desk:grid-cols-[auto_minmax(0,1fr)]">
            {item.criteria.length > 0 && (
              <>
                <dt className="text-muted">{l.validates}</dt>
                <dd>
                  <ul className="space-y-1.5" data-proves="">
                    {item.criteria.map((id) => {
                      const text = requirements.criteria.find((each) => each.id === id)?.text;
                      return (
                        <li key={id}>
                          <Target params={params} id={id} search={{ ac: id }}>
                            {text === undefined ? l.notDeclared : <Inline text={text} />}
                          </Target>
                        </li>
                      );
                    })}
                  </ul>
                </dd>
              </>
            )}
            {item.impacts.length > 0 && (
              <>
                <dt className="text-muted">{l.impactAddresses}</dt>
                <dd>
                  <ul className="space-y-1.5" data-addresses="">
                    {item.impacts.map((id) => {
                      const impact = requirements.impacts.find((each) => each.id === id);
                      return (
                        <li key={id}>
                          <Target params={params} id={id} search={{ impact: id }}>
                            {impact && <ImpactText impact={impact} />}
                          </Target>
                        </li>
                      );
                    })}
                  </ul>
                </dd>
              </>
            )}
            <dt className="text-muted">{l.mark}</dt>
            <dd className="flex flex-wrap items-center gap-x-2" data-item-state={state}>
              <StateWord state={state} />
              {item.mark > 0 && (
                <Phrase
                  label={l.markIn}
                  values={{
                    box: (
                      <code className="text-xs" translate="no">
                        {item.checked ? "[x]" : "[ ]"}
                      </code>
                    ),
                    line: (
                      <LineLink
                        params={params}
                        record="execution"
                        line={item.mark}
                        id="plan-detail-mark"
                      />
                    ),
                  }}
                />
              )}
            </dd>
          </dl>
          <History item={item} entries={entries} n={chosen.reopenings[item.id] ?? 0} />
        </div>
      </article>
      <div className="flex gap-2 desk:hidden" data-steps="">
        {step(place?.previous, l.previousItem, "previous")}
        {step(place?.next, l.nextItem, "next")}
      </div>
    </div>
  );
}

// Target is a criterion or an impact that the item names, by its ID and its
// text. It leads to its trace, which holds what became of it.
function Target({
  params,
  id,
  search,
  children,
}: {
  params: SpecParams;
  id: string;
  search: TraceSearch;
  children: ReactNode;
}) {
  return (
    <Link
      to="/specs/$month/$day/trace"
      params={params}
      search={search}
      id={`plan-trace-${id}`}
      className="group flex min-h-target flex-wrap items-baseline gap-x-2 gap-y-1 rounded-control text-ink desk:min-h-0"
    >
      <DeclarationPill id={id} size="sm" />
      <span className="min-w-0 flex-[1_1_12rem] break-words group-hover:underline" data-written="">
        {children}
      </span>
    </Link>
  );
}

// History says how many entries name the item and how many reopened it, over
// the entries themselves.
function History({ item, entries, n }: { item: Item; entries: Event[]; n: number }) {
  const l = useLabels();
  return (
    <section aria-labelledby="plan-history" className="space-y-2.5">
      <Heading
        id="plan-history"
        title={l.history}
        aside={
          entries.length > 0 && (
            <>
              {count(l, "entries", entries.length)}
              {n > 0 && (
                <>
                  {" "}
                  · <ReopenedChip n={n} />
                </>
              )}
            </>
          )
        }
      />
      {entries.length === 0 ? (
        <p className="text-sm text-muted" data-no-entry="">
          {l.noEntryForItem}
        </p>
      ) : (
        <EntryHistory key={item.id} item={item} entries={entries} />
      )}
    </section>
  );
}
