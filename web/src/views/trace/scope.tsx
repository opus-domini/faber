import { Link, useLocation, useRouter } from "@tanstack/react-router";
import type { ScopeItem } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText, selectableRow } from "../../components/layout";
import { Panel } from "../../components/panel";
import { criteriaOf, rulesOf } from "../../domain/links";
import { count, useLabels } from "../../i18n/labels";
import { useReveal } from "../../navigation/place";
import { BackRow, useScreen } from "../../navigation/screen";
import { useSpec } from "../../spec/context";
import { LineLink } from "../../spec/line-link";
import { CriterionLinks, Declaration, Links, Part, Thread } from "./parts";

type Kind = "goals" | "risks";

const titles = { goals: "goalsTitle", risks: "risks" } as const;

// ScopeList lists the goals with how many rules support each and how many
// criteria cover those, or the risks with how many rules and criteria answer
// each.
export function ScopeList({
  kind,
  items,
  opened,
  implicit,
}: {
  kind: Kind;
  items: ScopeItem[];
  opened: ScopeItem | undefined;
  implicit: boolean;
}) {
  const l = useLabels();
  const { data: spec, params } = useSpec();
  const fromList = useLocation({ select: (location) => location.state.fromList });
  useReveal(opened && !fromList ? `trace-scope-${opened.id}` : undefined, "center", implicit);
  const linked = (item: ScopeItem) => {
    const rules =
      kind === "goals" ? rulesOf(spec, item.id) : targetsOf(item, (response) => !isCheck(response));
    const criteria =
      kind === "goals"
        ? criteriaOf(spec, rules).length
        : targetsOf(item, (response) => isCheck(response)).length;
    return `${count(l, "rules", rules.length)} · ${count(l, "criteria", criteria)}`;
  };
  return (
    <Panel title={l[titles[kind]]} id="trace-scope">
      {items.length === 0 ? (
        <p className="px-4 py-3 text-sm text-muted" data-none="">
          {kind === "goals" ? l.noGoals : l.noRisks}
        </p>
      ) : (
        <ul className="space-y-0.5 p-1.5">
          {items.map((item) => (
            <li key={item.id}>
              <Link
                to="/specs/$month/$day/trace"
                params={params}
                search={kind === "goals" ? { goal: item.id } : { risk: item.id }}
                state={{ fromList: true }}
                resetScroll={false}
                id={`trace-scope-${item.id}`}
                className={selectableRow}
                data-chosen={item === opened ? (implicit ? "first" : "") : undefined}
                data-scope={item.id}
              >
                <span className="min-w-0 flex-1">
                  <span className="flex flex-wrap items-center justify-between gap-x-3">
                    <code className="text-xs font-semibold" translate="no">
                      {item.id}
                    </code>
                    <span className="text-xs text-muted" data-linked="">
                      {linked(item)}
                    </span>
                  </span>
                  <span className={rowText} data-written="">
                    <Inline text={item.text} />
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

function isCheck(response: ScopeItem["responses"][number]) {
  return response.kind === "Check";
}

function targetsOf(
  item: ScopeItem,
  keeps: (response: ScopeItem["responses"][number]) => boolean,
): string[] {
  return [...new Set(item.responses.filter(keeps).flatMap((response) => response.targets))];
}

// ScopeDetail follows a goal to its rules and on to the criteria that cover
// them, or a risk to its mitigation and its check.
export function ScopeDetail({ kind, item }: { kind: Kind; item: ScopeItem }) {
  const l = useLabels();
  const router = useRouter();
  const { params } = useSpec();
  useScreen("trace-back", item.id);
  return (
    <div className="space-y-3">
      <BackRow
        id="trace-back"
        label={kind === "goals" ? l.backToGoals : l.backToRisks}
        toList={() =>
          void router.navigate({
            to: "/specs/$month/$day/trace",
            params,
            search: { group: kind },
          })
        }
      >
        {l[titles[kind]]}
      </BackRow>
      <Thread
        id={item.id}
        kind={kind === "goals" ? l.familyG : l.familyRISK}
        line={item.line}
        lineId="trace-scope-line"
        data-scope-detail={item.id}
        sections={
          <Part
            record="requirements"
            title={kind === "goals" ? l.fromGoalToCriteria : l.howItIsAnswered}
            step={kind}
          >
            {kind === "goals" ? <GoalRules id={item.id} /> : <Responses item={item} />}
          </Part>
        }
      >
        <p className="max-w-measure text-base leading-relaxed break-words" data-written="">
          <Inline text={item.text} />
        </p>
      </Thread>
    </div>
  );
}

function GoalRules({ id }: { id: string }) {
  const l = useLabels();
  const { data: spec } = useSpec();
  const rules = rulesOf(spec, id);
  if (rules.length === 0) {
    return <p className="text-sm text-muted">{l.noRuleSupports}</p>;
  }
  return (
    <Links title={`${l.scopeSupportedBy} · ${count(l, "rules", rules.length)}`} data="rules">
      {rules.map((rule) => {
        const { line, text } = spec.records.requirements.rules[rule]!;
        const covering = criteriaOf(spec, [rule]).map((criterion) => criterion.id);
        return (
          <Declaration key={rule} id={rule} line={line} text={<Inline text={text} />}>
            {covering.length > 0 ? (
              <CriterionLinks ids={covering} origin={rule} />
            ) : (
              <span className="text-muted">{l.noLinkedAC}</span>
            )}
          </Declaration>
        );
      })}
    </Links>
  );
}

function Responses({ item }: { item: ScopeItem }) {
  const l = useLabels();
  const { data: spec, params } = useSpec();
  const { rules } = spec.records.requirements;
  if (item.responses.length === 0) {
    return <p className="text-sm text-muted">{l.noResponse}</p>;
  }
  return item.responses.map((response) => (
    <div key={response.line} className="space-y-2 text-sm" data-response={response.kind}>
      <div className="flex flex-wrap items-baseline gap-x-3">
        <h5 className="font-semibold">{isCheck(response) ? l.scopeCheck : l.scopeMitigation}</h5>
        <LineLink
          params={params}
          record="requirements"
          line={response.line}
          id={`trace-response-${response.line}`}
          bare
        />
      </div>
      <p className="max-w-measure break-words" data-written="">
        <Inline text={response.text} />
      </p>
      {isCheck(response) ? (
        <CriterionLinks ids={response.targets} origin={item.id} />
      ) : (
        <ul className="space-y-3">
          {response.targets.map((id) => {
            const rule = rules[id];
            return (
              rule && (
                <Declaration key={id} id={id} line={rule.line} text={<Inline text={rule.text} />} />
              )
            );
          })}
        </ul>
      )}
    </div>
  ));
}
