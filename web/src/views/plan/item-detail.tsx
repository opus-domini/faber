import { Link, useLocation, useRouter } from "@tanstack/react-router";
import type { Event, Item, Spec } from "../../api.gen";
import { CriterionDetails } from "../../spec/criterion";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Heading, Panel } from "../../components/panel";
import { entriesOf, kindOf, latestResult, placeOf, stateOf } from "../../domain/checklist";
import { milestoneOf, shortRevision } from "../../domain/facts";
import { fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { BackRow, useScreen } from "../../navigation/screen";
import { planAt } from "../../navigation/search";
import type { SpecParams } from "../../spec/context";
import { ImpactText } from "../../spec/impact";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Phase, StateChip, Status } from "../../spec/marks";
import { ItemContent } from "../../spec/record-content";
import { Timeline } from "../../spec/timeline";
import type { Chosen } from "./selection";

// ItemDetail shows the chosen item: its mark, its text and its line, each
// criterion it declares with its latest result and a way to its trace, and its
// evidence entries in record order. At 760 px and under it is a screen of its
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
  const nested = chosen.nested.get(item.line);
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
      <Panel
        title={
          <>
            <span translate="no">{item.id}</span> ·{" "}
            <Phrase
              label={milestone === "final" ? l.finalChecks : l[`kind${kindOf(item.id)}`]}
              values={{ milestone: <span translate="no">{milestone}</span> }}
            />
            {item.phase && (
              <>
                {" "}
                <Phase phase={item.phase} />
              </>
            )}
          </>
        }
        id="plan-detail"
        aside={
          <span className="flex items-center gap-2 whitespace-nowrap">
            <StateChip state={state} />
            <LineLink params={params} record="plan" line={item.line} id="plan-detail-read" />
          </span>
        }
      >
        <div className="space-y-4 px-4 py-3" data-detail={item.id}>
          <div className="space-y-2">
            <p className="max-w-measure leading-relaxed break-words" data-written="">
              <Inline text={item.text} />
            </p>
            <ItemContent details={nested} />
          </div>
          {item.impacts.map((id) => {
            const impact = spec.records.requirements.impacts.find((impact) => impact.id === id);
            return (
              impact && (
                <div
                  key={id}
                  className="space-y-1.5 rounded-control border border-line bg-sunk px-3 py-2.5 text-sm"
                  data-addresses={id}
                >
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="text-muted">{l.impactAddresses}</span>
                    <DeclarationPill size="sm" id={id} />
                    <LineLink params={params} record="requirements" line={impact.line} />
                  </div>
                  <p className="wrap-anywhere">
                    <ImpactText impact={impact} />
                  </p>
                  <TraceLink params={params} id={id} />
                </div>
              )
            );
          })}
          {item.criteria.length === 0 && item.impacts.length === 0 ? (
            <p className="text-sm text-muted" data-no-criterion="">
              {l.noCriterionDeclared}
            </p>
          ) : (
            item.criteria.map((id) => <Proves key={id} spec={spec} params={params} id={id} />)
          )}
          <History item={item} entries={entries} params={params} />
        </div>
      </Panel>
      <div className="flex gap-2 desk:hidden" data-steps="">
        {step(place?.previous, l.previousItem, "previous")}
        {step(place?.next, l.nextItem, "next")}
      </div>
    </div>
  );
}

// Proves shows a criterion an item declares: its text, the result the latest
// completed evaluation gave it with the revision of that evaluation, and the
// way to its trace.
function Proves({ spec, params, id }: { spec: Spec; params: SpecParams; id: string }) {
  const l = useLabels();
  const passage = spec.records.requirements.criteria.find((criterion) => criterion.id === id);
  const result = latestResult(spec, id);
  return (
    <div
      className="space-y-1.5 rounded-control border border-line bg-sunk px-3 py-2.5"
      data-proves={id}
    >
      <div className="flex flex-wrap items-center gap-2 text-sm">
        <span className="text-muted">{l.proves}</span>
        <DeclarationPill size="sm" id={id} />
        {result ? (
          <span className="ml-auto flex items-center gap-1.5" data-result={result.status}>
            <Status token={result.status} />
            <span className="text-muted">
              <Phrase
                label={l.atRevision}
                values={{
                  revision: (
                    <code className="text-xs" translate="no" title={result.revision}>
                      {shortRevision(result.revision)}
                    </code>
                  ),
                }}
              />
            </span>
          </span>
        ) : null}
      </div>
      {!result && (
        <p className="text-sm text-muted" data-result="">
          {l.noResult}
        </p>
      )}
      {passage ? (
        <CriterionDetails key={passage.id} criterion={passage} />
      ) : (
        <p className="text-sm text-muted">{l.notDeclared}</p>
      )}
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
        <TraceLink params={params} id={id} />
      </div>
    </div>
  );
}

function TraceLink({ params, id }: { params: SpecParams; id: string }) {
  const l = useLabels();
  return (
    <Link
      to="/specs/$month/$day/trace"
      params={params}
      search={id.startsWith("IMP-") ? { impact: id } : { ac: id }}
      id={`plan-trace-${id}`}
      className="inline-flex min-h-target items-center gap-1 text-sm font-semibold text-accent hover:underline desk:min-h-6"
    >
      <Phrase label={l.followInTrace} values={{ id: <span translate="no">{id}</span> }} />
      <Icon name="chevron-right" />
    </Link>
  );
}

// History lists the entries that name an item on a line of time, oldest first.
// The reason of a reopening is shown in full; a longer entry opens on request.
function History({ item, entries, params }: { item: Item; entries: Event[]; params: SpecParams }) {
  const l = useLabels();
  return (
    <section aria-labelledby="plan-history">
      <Heading
        id="plan-history"
        title={l.history}
        aside={
          entries.length === 0
            ? undefined
            : entries.length === 1
              ? l.oneEntry
              : fill(l.entriesOldestFirst, { n: entries.length })
        }
      />
      {entries.length === 0 ? (
        <p className="pt-1 text-sm text-muted" data-no-entry="">
          {l.noEntryForItem}
        </p>
      ) : (
        <div className="pt-2">
          <Timeline entries={entries} item={item.id} params={params} />
        </div>
      )}
    </section>
  );
}
