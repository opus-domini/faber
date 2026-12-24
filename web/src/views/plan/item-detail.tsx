import { Link, useLocation, useRouter } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Event, Item } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Heading } from "../../components/panel";
import { entriesOf, kindOf, placeOf, stateOf } from "../../domain/checklist";
import { locks, milestoneOf } from "../../domain/facts";
import { count, fill, useLabels } from "../../i18n/labels";
import { BackRow, useScreen } from "../../navigation/screen";
import { planAt, type TraceSearch } from "../../navigation/search";
import { useSpec, type SpecParams } from "../../spec/context";
import { EntryHistory } from "../../spec/entry-history";
import { ExitLabel, exitLink } from "../../spec/exit";
import { ImpactText } from "../../spec/impact";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Phase, StateWord, timesReopened } from "../../spec/marks";
import { ItemContent } from "../../spec/record-content";
import type { Chosen } from "./selection";

// ItemDetail shows the chosen item: its title and its line, what the plan says
// of it, the criteria and the impacts it names, its mark, and the entries that
// name it. The result of
// a criterion belongs to Trace and Review. At 760 px and under it is a screen of its
// own, with the way back to the list, its place and the items around it.
export function ItemDetail({ chosen, item }: { chosen: Chosen; item: Item }) {
  const l = useLabels();
  const router = useRouter();
  const fromList = useLocation({ select: (location) => location.state.fromList });
  const { spec, params, search } = chosen;
  const state = stateOf(item, chosen.rows);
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
  // The same two on a desk, over the item. A faint arrow stands where there is
  // none, so neither moves.
  const around = (id: string | undefined, label: string, which: "previous" | "next") => {
    const icon = <Icon name={which === "previous" ? "chevron-left" : "chevron-right"} />;
    const frame = "flex size-7 items-center justify-center rounded-control";
    return id ? (
      <Link
        to="/specs/$month/$day/plan"
        params={params}
        search={planAt({ m: milestone, item: id, filter: search.filter })}
        resetScroll={false}
        id={`plan-around-${which}`}
        aria-label={fill(label, { id })}
        title={fill(label, { id })}
        className={`${frame} text-accent hover:bg-hover`}
      >
        {icon}
      </Link>
    ) : (
      <span aria-disabled="true" className={`${frame} text-muted opacity-50`}>
        {icon}
      </span>
    );
  };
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
        className="@container overflow-clip rounded-panel border border-line bg-panel"
        aria-labelledby="plan-detail"
        data-panel="plan-detail"
        data-detail={item.id}
      >
        <header className="space-y-2 border-b border-line px-4 py-3">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
            <h3 id="plan-detail" className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <DeclarationPill id={item.id} />
              <span className="caps-middle font-normal text-muted">
                {milestone === "final" ? l.finalChecks : l[`kind${kindOf(item.id)}`]}
              </span>
            </h3>
            {item.phase && <Phase phase={item.phase} />}
            <LineLink params={params} record="plan" line={item.line} id="plan-detail-read" />
            <span className="ml-auto hidden gap-1 desk:flex" data-around="">
              {around(place?.previous, l.previousItem, "previous")}
              {around(place?.next, l.nextItem, "next")}
            </span>
          </div>
          <p
            className="max-w-measure text-lg/snug font-semibold break-words"
            data-item-title=""
            data-written=""
          >
            <Inline text={item.text} />
          </p>
          <ItemContent details={chosen.nested.get(item.line)} className="text-base/relaxed" />
        </header>
        <div className="space-y-5 px-4 py-4">
          <dl className="grid items-baseline gap-x-6 gap-y-3 text-sm @min-[22rem]:grid-cols-[auto_minmax(0,1fr)]">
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
            <dd className="flex flex-wrap items-baseline gap-x-2" data-item-state={state}>
              <StateWord state={state} />
              {item.mark > 0 && (
                <LineLink
                  params={params}
                  record="execution"
                  line={item.mark}
                  id="plan-detail-mark"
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

// History says how many entries name the item, with the way to them in
// Evidence, and how many reopened it, over the entries themselves.
function History({ item, entries, n }: { item: Item; entries: Event[]; n: number }) {
  const l = useLabels();
  const { data: spec, params } = useSpec();
  const named = count(l, "entries", entries.length);
  return (
    <section aria-labelledby="plan-history" className="space-y-2">
      <Heading
        id="plan-history"
        title={l.history}
        aside={
          entries.length > 0 && (
            <span className="flex flex-wrap items-baseline gap-x-1.5">
              {locks(spec).evidence ? (
                named
              ) : (
                <Link
                  to="/specs/$month/$day/evidence"
                  params={params}
                  search={{ item: item.id }}
                  id="plan-detail-evidence"
                  className={exitLink}
                >
                  <ExitLabel id={item.id}>{named}</ExitLabel>
                </Link>
              )}
              {n > 0 && <span>· {timesReopened(l, n)}</span>}
            </span>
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
