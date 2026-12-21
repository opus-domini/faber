import { Link, useLocation, useRouter } from "@tanstack/react-router";
import type { Impact, Item } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText, selectableRow } from "../../components/layout";
import { Heading, Panel } from "../../components/panel";
import { linkedBy } from "../../domain/attention";
import { milestoneOf } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { useReveal } from "../../navigation/place";
import { BackRow, useScreen } from "../../navigation/screen";
import { useSpec } from "../../spec/context";
import { ImpactText, responseState } from "../../spec/impact";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill } from "../../spec/marks";
import { Declaration, Links, Part, Thread } from "./parts";

// Impacts lists the expected impacts, or says why the requirements declare
// that there is none.
export function Impacts({ opened, implicit }: { opened: Impact | undefined; implicit: boolean }) {
  const { data, params } = useSpec();
  const l = useLabels();
  const { impacts, no_impacts } = data.records.requirements;
  const fromList = useLocation({ select: (location) => location.state.fromList });
  useReveal(opened && !fromList ? `trace-impact-${opened.id}` : undefined, "center", implicit);
  return (
    <Panel title={l.impacts} id="trace-impacts">
      {no_impacts ? (
        <div className="space-y-2 px-4 py-3 text-sm" data-no-impacts="">
          <Heading title={l.noImpacts} />
          <p data-written="">
            <Inline text={no_impacts.text} />
          </p>
          <LineLink params={params} record="requirements" line={no_impacts.line} />
        </div>
      ) : impacts.length === 0 ? (
        <p className="px-4 py-3 text-sm text-muted" data-none="">
          {l.noImpactDeclared}
        </p>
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
                data-chosen={impact === opened ? (implicit ? "first" : "") : undefined}
                data-impact={impact.id}
              >
                <span className="min-w-0 flex-1">
                  <code className="text-xs font-semibold" translate="no">
                    {impact.id}
                  </code>
                  <span className={rowText}>
                    <ImpactText impact={impact} />
                  </span>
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
  );
}

// ImpactDetail follows an impact to the rules it comes from, the decisions
// that touch it and the items of the plan that answer it.
export function ImpactDetail({ impact }: { impact: Impact }) {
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
      <Thread
        id={impact.id}
        kind={l.familyIMP}
        line={impact.line}
        lineId="trace-impact-source"
        data-impact-detail={impact.id}
        sections={
          <>
            <Part record="requirements" title={l.whereItComesFrom} step="sources">
              {impact.sources.length === 0 ? (
                <p className="text-sm text-muted">{l.impactNoSource}</p>
              ) : (
                <Links title={l.impactSources} data="sources">
                  {impact.sources.map((id) => {
                    const rule = requirements.rules[id]!;
                    const others = linkedBy(data, id, "Source of").filter(
                      (other) => other !== impact.id,
                    );
                    return (
                      <Declaration
                        key={id}
                        id={id}
                        line={rule.line}
                        text={<Inline text={rule.text} />}
                      >
                        <Backlinks origin={id} label={l.alsoSourceOf} ids={others} />
                      </Declaration>
                    );
                  })}
                </Links>
              )}
              <Choices impact={impact} record="requirements" />
            </Part>
            <Part record="plan" title={l.impactAddressedBy} step="tasks">
              {state && (
                <p className="text-sm text-muted" data-response-state={requirements.impact_plan}>
                  {state}
                </p>
              )}
              {plan.diagnostics.map((diagnostic, i) => (
                <p key={i} className="text-sm" data-plan-diagnostic={diagnostic.line}>
                  <span lang="en" translate="no">
                    {diagnostic.message}
                  </span>{" "}
                  {plan.state !== "unreadable" && (
                    <LineLink params={params} record="plan" line={diagnostic.line} bare />
                  )}
                </p>
              ))}
              {tasks.map((task) => (
                <Task key={task.id} task={task} impact={impact.id} />
              ))}
              <Choices impact={impact} record="plan" />
            </Part>
          </>
        }
      >
        <p className="max-w-measure text-base leading-relaxed break-words">
          <ImpactText impact={impact} />
        </p>
      </Thread>
    </div>
  );
}

// Choices are the decisions of a record that touch the impact.
function Choices({ impact, record }: { impact: Impact; record: "requirements" | "plan" }) {
  const l = useLabels();
  const { data, params } = useSpec();
  return data.records[record].choices.map((choice) => {
    const relation = choice.links.find((link) => link.id === impact.id);
    if (!relation) return null;
    const label =
      relation.relation === "Changes"
        ? l.choiceAmendedBy
        : choice.state === "superseded"
          ? l.choicePrior
          : l.choiceAffectedBy;
    return (
      <div key={choice.id} className="space-y-1 text-sm" data-impact-choice={choice.id}>
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <h5 className="font-semibold">{label}</h5>
          <DeclarationPill id={choice.id} size="sm" />
          <LineLink
            params={params}
            record={record}
            line={choice.line}
            id={`trace-choice-${choice.id}`}
            bare
          />
        </div>
        <p className="break-words" data-written="">
          <Inline text={choice.title} />
        </p>
      </div>
    );
  });
}

// Task is an item of the plan that answers the impact, with the other impacts
// it answers.
function Task({ task, impact }: { task: Item; impact: string }) {
  const l = useLabels();
  const { data, params } = useSpec();
  const pill = <DeclarationPill id={task.id} size="sm" />;
  return (
    <article
      className="space-y-1.5 rounded-control border border-line px-3 py-2.5 text-sm"
      data-impact-task={task.id}
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        {data.summary.plan ? (
          <Link
            to="/specs/$month/$day/plan"
            params={params}
            search={{ m: milestoneOf(task.id), item: task.id }}
            id={`trace-task-${task.id}`}
            className="inline-flex min-h-target items-center rounded-control hover:underline desk:min-h-0"
          >
            {pill}
          </Link>
        ) : (
          pill
        )}
        <LineLink
          params={params}
          record="plan"
          line={task.line}
          id={`trace-task-line-${task.id}`}
          bare
        />
      </div>
      <p className="max-w-measure leading-relaxed break-words" data-written="">
        <Inline text={task.text} />
      </p>
      <Backlinks
        origin={task.id}
        label={l.alsoAddresses}
        ids={task.impacts.filter((id) => id !== impact)}
      />
    </article>
  );
}

// Backlinks lead to the other impacts that a rule or an item links, including
// those without any criterion.
function Backlinks({ origin, label, ids }: { origin: string; label: string; ids: string[] }) {
  const { params } = useSpec();
  return (
    ids.length > 0 && (
      <p className="flex flex-wrap items-center gap-x-2 text-xs text-muted">
        <span>{label}</span>
        {ids.map((id) => (
          <Link
            key={id}
            to="/specs/$month/$day/trace"
            params={params}
            search={{ impact: id }}
            id={`trace-${origin}-to-${id}`}
            className="inline-flex min-h-target items-center font-mono text-accent hover:underline desk:min-h-0"
            translate="no"
          >
            {id}
          </Link>
        ))}
      </p>
    )
  );
}
