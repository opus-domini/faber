import { useRouter } from "@tanstack/react-router";
import { Fragment } from "react";
import type { ScopeItem } from "../../api.gen";
import { Inline } from "../../components/inline";
import { passes } from "../../domain/chain";
import { criteriaOf, rulesOf } from "../../domain/links";
import { runsOf } from "../../domain/verdicts";
import { count, fill, useLabels } from "../../i18n/labels";
import { BackRow, useScreen } from "../../navigation/screen";
import { useSpec } from "../../spec/context";
import { LineLink } from "../../spec/line-link";
import { Linked } from "./kinds";
import { Part } from "../../spec/part";
import { CriterionLinks, Declaration, Row, Rows, Thread } from "./parts";

type Kind = "goals" | "risks";

// ScopeList lists the goals with how many rules support each and how many
// criteria cover those, or the risks with the rules that mitigate each and the
// criteria that check it.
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
  const { data: spec } = useSpec();
  return (
    <>
      <Linked spec={spec} kind={kind} />
      {items.length === 0 ? (
        <p className="px-4 py-3 text-sm text-muted" data-none="">
          {kind === "goals" ? l.noGoals : l.noRisks}
        </p>
      ) : (
        <Rows opened={opened && `trace-scope-${opened.id}`} implicit={implicit}>
          {items.map((item) => (
            <Row
              key={item.id}
              id={item.id}
              dom={`trace-scope-${item.id}`}
              search={searchFor(kind, item.id)}
              chosenAs={item === opened ? (implicit ? "first" : "") : undefined}
              note={kind === "goals" ? <GoalNote id={item.id} /> : <RiskNote risk={item} />}
              data-scope={item.id}
            >
              <span data-written="">
                <Inline text={item.text} />
              </span>
            </Row>
          ))}
        </Rows>
      )}
    </>
  );
}

function searchFor(kind: Kind, id: string) {
  return kind === "goals" ? { goal: id } : { risk: id };
}

function GoalNote({ id }: { id: string }) {
  const l = useLabels();
  const { data: spec } = useSpec();
  const rules = rulesOf(spec, id);
  const criteria = criteriaOf(spec, rules);
  return (
    <span data-linked="">
      {count(l, "rules", rules.length)} ·{" "}
      {spec.summary.latest >= 0 && criteria.length > 0
        ? fill(count(l, "criteriaPassingOf", criteria.length), {
            n: criteria.filter((criterion) => passes(spec, criterion.id)).length,
            total: criteria.length,
          })
        : count(l, "criteria", criteria.length)}
    </span>
  );
}

// RiskNote names what answers a risk. A response that names no rule and no
// criterion is still one, and only a missing one reads as a gap.
function RiskNote({ risk }: { risk: ScopeItem }) {
  const l = useLabels();
  const answer = (check: boolean, title: string, by: string, none: string) => {
    if (!risk.responses.some((response) => isCheck(response) === check)) {
      return <span className="font-medium text-ink">{none}</span>;
    }
    const ids = targetsOf(risk, (response) => isCheck(response) === check);
    if (ids.length === 0) return title;
    return (
      <>
        {by}
        {runsOf(ids).map((run) => (
          <Fragment key={run}>
            {" "}
            <code className="whitespace-nowrap" translate="no">
              {run}
            </code>
          </Fragment>
        ))}
      </>
    );
  };
  return (
    <span data-linked="">
      {answer(false, l.scopeMitigation, l.scopeMitigatedBy, l.noMitigation)} ·{" "}
      {answer(true, l.scopeCheck, l.scopeCheckedBy, l.noRiskCheck)}
    </span>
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
export function ScopeDetail({
  kind,
  items,
  item,
}: {
  kind: Kind;
  items: ScopeItem[];
  item: ScopeItem;
}) {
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
        {kind === "goals" ? l.goalsTitle : l.risks}
      </BackRow>
      <Thread
        id={item.id}
        kind={kind === "goals" ? l.familyG : l.familyRISK}
        line={item.line}
        lineId="trace-scope-line"
        ids={items.map(({ id }) => id)}
        searchOf={(id) => searchFor(kind, id)}
        data-scope-detail={item.id}
        parts={kind === "goals" ? <GoalRules id={item.id} /> : <Responses item={item} />}
      >
        <p
          className="max-w-measure text-base leading-relaxed font-medium break-words"
          data-written=""
        >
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
  return (
    <Part
      icon="file-text"
      title={l.scopeSupportedBy}
      aside={rules.length > 0 && count(l, "rules", rules.length)}
      records={["requirements"]}
      step="goals"
    >
      {rules.length === 0 ? (
        <p className="text-sm text-muted">{l.noRuleSupports}</p>
      ) : (
        <ul className="space-y-4" data-relation="rules">
          {rules.map((rule) => {
            const covering = criteriaOf(spec, [rule]).map((criterion) => criterion.id);
            return (
              <Declaration key={rule} id={rule} {...spec.records.requirements.rules[rule]!}>
                {covering.length > 0 ? (
                  <CriterionLinks ids={covering} origin={rule} />
                ) : (
                  <span className="text-muted">{l.noLinkedAC}</span>
                )}
              </Declaration>
            );
          })}
        </ul>
      )}
    </Part>
  );
}

// Responses are the mitigation and the check of a risk, each a part of its own,
// so the one that is missing is seen.
function Responses({ item }: { item: ScopeItem }) {
  const l = useLabels();
  const { data: spec, params } = useSpec();
  const { rules } = spec.records.requirements;
  const part = (check: boolean, title: string, none: string) => {
    const responses = item.responses.filter((response) => isCheck(response) === check);
    return (
      <Part
        icon={check ? "clipboard-check" : "file-text"}
        title={title}
        records={["requirements"]}
        step={check ? "check" : "mitigation"}
      >
        {responses.length === 0 && (
          <p className="text-sm text-muted" data-no-response="">
            {none}
          </p>
        )}
        {responses.map((response) => (
          <div key={response.line} className="space-y-2.5 text-sm" data-response={response.kind}>
            <p className="flex items-baseline justify-between gap-x-3">
              <span className="max-w-measure min-w-0 break-words" data-written="">
                <Inline text={response.text} />
              </span>
              <LineLink
                params={params}
                record="requirements"
                line={response.line}
                id={`trace-response-${response.line}`}
                bare
              />
            </p>
            {check ? (
              <CriterionLinks ids={response.targets} origin={item.id} />
            ) : (
              <ul className="space-y-3">
                {response.targets.map((id) => {
                  const rule = rules[id];
                  return rule && <Declaration key={id} id={id} {...rule} />;
                })}
              </ul>
            )}
          </div>
        ))}
      </Part>
    );
  };
  return (
    <>
      {part(false, l.scopeMitigation, l.noMitigationDeclared)}
      {part(true, l.scopeCheck, l.noRiskCheckDeclared)}
    </>
  );
}
