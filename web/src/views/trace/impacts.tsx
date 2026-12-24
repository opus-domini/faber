import { Link, useRouter } from "@tanstack/react-router";
import type { Impact, Item } from "../../api.gen";
import { Inline } from "../../components/inline";
import { Heading } from "../../components/panel";
import { linkedBy } from "../../domain/attention";
import { stateOf } from "../../domain/checklist";
import { milestoneOf } from "../../domain/facts";
import { count, useLabels } from "../../i18n/labels";
import { BackRow, useScreen } from "../../navigation/screen";
import { useSpec } from "../../spec/context";
import { ImpactText, responseState } from "../../spec/impact";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, StateIcon } from "../../spec/marks";
import { Linked } from "./kinds";
import { Part } from "../../spec/part";
import { Declaration, Row, Rows, Thread } from "./parts";

// Impacts lists the expected impacts, or says why the requirements declare
// that there is none.
export function Impacts({ opened, implicit }: { opened: Impact | undefined; implicit: boolean }) {
  const { data, params } = useSpec();
  const l = useLabels();
  const { impacts, no_impacts } = data.records.requirements;
  return (
    <>
      <Linked spec={data} kind="impacts" />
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
        <Rows opened={opened && `trace-impact-${opened.id}`} implicit={implicit}>
          {impacts.map((impact) => (
            <Row
              key={impact.id}
              id={impact.id}
              dom={`trace-impact-${impact.id}`}
              search={{ impact: impact.id }}
              chosenAs={impact === opened ? (implicit ? "first" : "") : undefined}
              note={<ImpactNote impact={impact} />}
              data-impact={impact.id}
            >
              <ImpactText impact={impact} />
            </Row>
          ))}
        </Rows>
      )}
    </>
  );
}

// ImpactNote is how many rules an impact comes from and how many items of the
// plan answer it, or what keeps either from being known.
function ImpactNote({ impact }: { impact: Impact }) {
  const l = useLabels();
  const { requirements, plan } = useSpec().data.records;
  const { length } = impact.sources;
  const items = plan.items.filter((item) => item.impacts.includes(impact.id)).length;
  return (
    <span data-linked="">
      {length > 0 ? count(l, "rules", length) : l.noSourceRule} ·{" "}
      {responseState(l, requirements, impact.id) ?? count(l, "items", items)}
    </span>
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
        ids={requirements.impacts.map(({ id }) => id)}
        searchOf={(id) => ({ impact: id })}
        data-impact-detail={impact.id}
        parts={
          <>
            <Part
              icon="file-text"
              title={l.whereItComesFrom}
              aside={impact.sources.length > 0 && count(l, "rules", impact.sources.length)}
              records={["requirements"]}
              step="sources"
            >
              {impact.sources.length === 0 ? (
                <p className="text-sm text-muted">{l.impactNoSource}</p>
              ) : (
                <ul className="space-y-3" data-relation="sources">
                  {impact.sources.map((id) => (
                    <Declaration key={id} id={id} {...requirements.rules[id]!}>
                      <Backlinks
                        origin={id}
                        label={l.alsoSourceOf}
                        ids={linkedBy(data, id, "Source of").filter((other) => other !== impact.id)}
                      />
                    </Declaration>
                  ))}
                </ul>
              )}
              <Choices impact={impact} record="requirements" />
            </Part>
            <Part
              icon="list-checks"
              title={l.impactAddressedBy}
              aside={tasks.length > 0 && count(l, "items", tasks.length)}
              records={["plan"]}
              step="tasks"
            >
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
              {tasks.length > 0 && (
                <ul className="divide-y divide-line">
                  {tasks.map((task) => (
                    <Task key={task.id} task={task} impact={impact.id} />
                  ))}
                </ul>
              )}
              <Choices impact={impact} record="plan" />
            </Part>
          </>
        }
      >
        <p className="max-w-measure text-base leading-relaxed font-medium break-words">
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
    const label = choice.state === "superseded" ? l.choicePrior : l.choiceAffectedBy;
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

// Task is an item of the plan that answers the impact, with its state and the
// other impacts it answers.
function Task({ task, impact }: { task: Item; impact: string }) {
  const l = useLabels();
  const { data, params } = useSpec();
  const pill = <DeclarationPill id={task.id} size="sm" />;
  return (
    <li
      className="flex items-start gap-2.5 py-2.5 text-sm first:pt-0 last:pb-0"
      data-impact-task={task.id}
    >
      {data.summary.plan && (
        <span className="flex min-h-target items-center desk:min-h-5">
          <StateIcon state={stateOf(task, data.records.plan.items)} />
        </span>
      )}
      <div className="grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)_auto] items-baseline gap-x-3 gap-y-1 @xl:grid-cols-[5.5rem_minmax(0,1fr)_auto]">
        {data.summary.plan ? (
          <Link
            to="/specs/$month/$day/plan"
            params={params}
            search={{ m: milestoneOf(task.id), item: task.id }}
            id={`trace-task-${task.id}`}
            className="inline-flex min-h-target items-center justify-self-start rounded-control hover:underline desk:min-h-0"
          >
            {pill}
          </Link>
        ) : (
          <span>{pill}</span>
        )}
        <div className="col-span-2 row-start-2 min-w-0 space-y-1 @xl:col-span-1 @xl:col-start-2 @xl:row-start-1">
          <p className="break-words" data-written="">
            <Inline text={task.text} />
          </p>
          <Backlinks
            origin={task.id}
            label={l.alsoAddresses}
            ids={task.impacts.filter((id) => id !== impact)}
          />
        </div>
        <LineLink
          params={params}
          record="plan"
          line={task.line}
          id={`trace-task-line-${task.id}`}
          bare
        />
      </div>
    </li>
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
