import { Link, useLocation, useRouter } from "@tanstack/react-router";
import type { Impact } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { ListDetail, rowText, selectableRow, View } from "../../components/layout";
import { Notice } from "../../components/notice";
import { Heading, Panel } from "../../components/panel";
import { milestoneOf } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useReveal } from "../../navigation/place";
import { BackRow, useScreen } from "../../navigation/screen";
import type { TraceSearch } from "../../navigation/search";
import { useSpec } from "../../spec/context";
import { ImpactText, responseState } from "../../spec/impact";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill } from "../../spec/marks";

const link =
  "inline-flex min-h-target items-center gap-1 font-medium text-accent hover:underline desk:min-h-6";

export function ImpactTrace({ search }: { search: TraceSearch }) {
  const { data, params } = useSpec();
  const l = useLabels();
  const { impacts, no_impacts } = data.records.requirements;
  const selected = impacts.find(({ id }) => id === search.impact);
  const opened = search.impact ? selected : impacts[0];
  const fromList = useLocation({ select: (location) => location.state.fromList });
  useReveal(opened && !fromList ? `trace-impact-${opened.id}` : undefined, "center", !selected);
  return (
    <View title={l.trace}>
      {search.impact && !selected && (
        <Notice data="missing">
          <Phrase label={l.noImpact} values={{ id: <code>{search.impact}</code> }} />
        </Notice>
      )}
      {!data.summary.plan && <Notice data="criteria-unavailable">{l.criteriaUnavailable}</Notice>}
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
        <ListDetail
          choice={opened?.id}
          implicit={!selected}
          detail={opened && <ImpactDetail impact={opened} />}
        >
          <Panel
            title={l.impacts}
            id="trace-impacts"
            aside={
              data.summary.plan && (
                <Link
                  to="/specs/$month/$day/trace"
                  params={params}
                  search={{}}
                  id="trace-show-criteria"
                  className={link}
                >
                  <Icon name="chevron-left" /> {l.criteria} ·{" "}
                  {data.records.requirements.criteria.length}
                </Link>
              )
            }
          >
            {no_impacts ? (
              <div className="space-y-2 px-4 py-3 text-sm" data-no-impacts="">
                <Heading title={l.noImpacts} />
                <p data-written="">
                  <Inline text={no_impacts.text} />
                </p>
                <LineLink params={params} record="requirements" line={no_impacts.line} />
              </div>
            ) : (
              <ul className="space-y-0.5 p-1.5">
                {impacts.map((impact) => (
                  <li key={impact.id}>
                    <Link
                      to="/specs/$month/$day/trace"
                      params={params}
                      search={{ impact: impact.id }}
                      state={{ fromList: true }}
                      resetScroll={false}
                      id={`trace-impact-${impact.id}`}
                      className={selectableRow}
                      data-chosen={impact === opened ? (selected ? "" : "first") : undefined}
                      data-impact={impact.id}
                    >
                      <code className="shrink-0 pt-0.5 text-xs font-semibold">{impact.id}</code>
                      <span className={`min-w-0 flex-1 ${rowText}`}>
                        <ImpactText impact={impact} />
                      </span>
                      <span className="self-center text-muted desk:hidden">
                        <Icon name="chevron-right" />
                      </span>
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </Panel>
        </ListDetail>
      </div>
    </View>
  );
}

function ImpactDetail({ impact }: { impact: Impact }) {
  const l = useLabels();
  const { data, params } = useSpec();
  const { requirements, plan } = data.records;
  const router = useRouter();
  const state = responseState(l, requirements, impact.id);
  const tasks = plan.items.filter((task) => task.impacts.includes(impact.id));
  useScreen("trace-back", impact.id);
  return (
    <div className="space-y-3">
      <BackRow
        id="trace-back"
        label={l.backToImpacts}
        toList={() =>
          void router.navigate({
            to: "/specs/$month/$day/trace",
            params,
            search: { group: "impacts" },
          })
        }
      >
        {l.impacts}
      </BackRow>
      <Panel
        title={<DeclarationPill id={impact.id} />}
        id="trace-impact"
        aside={
          <Link
            to="/specs/$month/$day/read/$record"
            params={{ ...params, record: "requirements" }}
            id="trace-impact-source"
            search={{ line: impact.line, source: true }}
            className={link}
          >
            {l.source} · L{impact.line}
          </Link>
        }
      >
        <div className="space-y-4 px-4 py-3 text-sm wrap-anywhere" data-impact-detail={impact.id}>
          <p className="text-base leading-relaxed">
            <ImpactText impact={impact} />
          </p>
          <section className="space-y-2" aria-labelledby="impact-sources">
            <Heading title={l.impactSources} id="impact-sources" />
            {impact.sources.length === 0 && <p className="text-muted">{l.impactNoSource}</p>}
            {impact.sources.map((id) => {
              const rule = requirements.rules[id]!;
              return (
                <div
                  className="space-y-1 rounded-control border border-line bg-sunk px-3 py-2"
                  key={id}
                  data-impact-rule={id}
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <DeclarationPill id={id} size="sm" />
                    <LineLink
                      params={params}
                      record="requirements"
                      line={rule.line}
                      id={`trace-rule-${id}`}
                    />
                  </div>
                  <p data-written="">
                    <Inline text={rule.text} />
                  </p>
                  <ImpactBacklinks
                    origin={id}
                    label={l.impactSourceOf}
                    ids={
                      requirements.scope_links[id]
                        ?.filter((link) => link.relation === "Source of")
                        .map((link) => link.id) ?? []
                    }
                  />
                </div>
              );
            })}
          </section>
          {(["requirements", "plan"] as const).flatMap((kind) =>
            data.records[kind].choices.map((choice) => {
              const relation = choice.links.find((link) => link.id === impact.id);
              if (!relation) return null;
              const label =
                relation.relation === "Changes"
                  ? l.choiceAmendedBy
                  : choice.state === "superseded"
                    ? l.choicePrior
                    : l.choiceAffectedBy;
              return (
                <div key={choice.id} data-impact-choice={choice.id}>
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="text-muted">{label}</span>
                    <DeclarationPill id={choice.id} size="sm" />
                    <LineLink
                      params={params}
                      record={kind}
                      line={choice.line}
                      id={`trace-choice-${choice.id}`}
                    />
                  </div>
                  <p data-written="">
                    <Inline text={choice.title} />
                  </p>
                </div>
              );
            }),
          )}
          <section className="space-y-2" aria-labelledby="impact-tasks">
            <Heading title={l.impactAddressedBy} id="impact-tasks" />
            {state && (
              <p className="text-muted" data-response-state={requirements.impact_plan}>
                {state}
              </p>
            )}
            {plan.diagnostics.map((diagnostic, i) => (
              <p key={i} data-plan-diagnostic={diagnostic.line}>
                <span lang="en" translate="no">
                  {diagnostic.message}
                </span>{" "}
                {plan.state !== "unreadable" && (
                  <LineLink params={params} record="plan" line={diagnostic.line} />
                )}
              </p>
            ))}
            {tasks.map((task) => (
              <div
                className="space-y-1 rounded-control border border-line bg-sunk px-3 py-2"
                key={task.id}
                data-impact-task={task.id}
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  {data.summary.plan ? (
                    <Link
                      to="/specs/$month/$day/plan"
                      params={params}
                      search={{ m: milestoneOf(task.id), item: task.id }}
                      id={`trace-task-${task.id}`}
                      className={link}
                    >
                      <code>{task.id}</code> <Icon name="chevron-right" />
                    </Link>
                  ) : (
                    <code>{task.id}</code>
                  )}
                  <LineLink
                    params={params}
                    record="plan"
                    line={task.line}
                    id={`trace-task-line-${task.id}`}
                  />
                </div>
                <p data-written="">
                  <Inline text={task.text} />
                </p>
                <ImpactBacklinks origin={task.id} label={l.impactAddresses} ids={task.impacts} />
              </div>
            ))}
          </section>
        </div>
      </Panel>
    </div>
  );
}

// Show every impact a rule or task links, including siblings without any AC.
function ImpactBacklinks({ origin, label, ids }: { origin: string; label: string; ids: string[] }) {
  const { params } = useSpec();
  return (
    <div className="flex flex-wrap items-center gap-x-2 text-xs">
      <span className="text-muted">{label}</span>
      {ids.map((id) => (
        <Link
          key={id}
          to="/specs/$month/$day/trace"
          params={params}
          search={{ impact: id }}
          id={`trace-${origin}-to-${id}`}
          className={link}
        >
          <code>{id}</code>
        </Link>
      ))}
    </div>
  );
}
