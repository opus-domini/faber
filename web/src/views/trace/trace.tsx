import { useSearch } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { ListDetail, View } from "../../components/layout";
import { Notice } from "../../components/notice";
import { locks } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Locked } from "../../spec/locks";
import { ChainView } from "./chain";
import { Criteria } from "./criteria";
import { ImpactDetail, Impacts } from "./impacts";
import { Kinds, LinkCounts } from "./kinds";
import { ScopeDetail, ScopeList } from "./scope";
import { kindOf, selectTrace } from "./selection";

interface Shown {
  // What the address names and the requirements do not declare.
  missing?: { label: string; id: string } | undefined;
  choice: string | undefined;
  implicit: boolean;
  list: ReactNode;
  detail: ReactNode;
}

// Trace follows one declaration through the records: a criterion to the items
// that validate it, their entries and its results, and a goal, a risk or an
// impact to what the requirements and the plan link to it. At 760 px and
// under the thread is a screen of its own. On a desk the view opens the first
// criterion that does not pass when the address names none.
export function Trace() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/trace" });
  useTitle(l.trace, spec.title);
  if (locks(spec).trace) {
    return <Locked title={l.trace} />;
  }
  const kind = kindOf(spec, search);
  const { requirements } = spec.records;
  const shown = (): Shown => {
    if (kind === "criteria") {
      const { selected, criterion, opened } = selectTrace(spec, search);
      const chosen = { ...selected, params };
      return {
        missing: search.ac && !criterion ? { label: l.noCriterion, id: search.ac } : undefined,
        choice: opened?.id,
        implicit: !criterion,
        list: <Criteria chosen={chosen} current={opened} implicit={!criterion} />,
        detail: opened && <ChainView key={opened.id} chosen={chosen} criterion={opened} />,
      };
    }
    if (kind === "impacts") {
      const impact = requirements.impacts.find(({ id }) => id === search.impact);
      const opened = search.impact ? impact : requirements.impacts[0];
      return {
        missing: search.impact && !impact ? { label: l.noImpact, id: search.impact } : undefined,
        choice: opened?.id,
        implicit: !impact,
        list: <Impacts opened={opened} implicit={!impact} />,
        detail: opened && <ImpactDetail impact={opened} />,
      };
    }
    const wanted = kind === "goals" ? search.goal : search.risk;
    const items = requirements.scope.filter(
      (item) => item.kind === (kind === "goals" ? "G" : "RISK"),
    );
    const item = items.find(({ id }) => id === wanted);
    const opened = wanted ? item : items[0];
    return {
      missing:
        wanted && !item ? { label: kind === "goals" ? l.noGoal : l.noRisk, id: wanted } : undefined,
      choice: opened?.id,
      implicit: !item,
      list: <ScopeList kind={kind} items={items} opened={opened} implicit={!item} />,
      detail: opened && <ScopeDetail kind={kind} item={opened} />,
    };
  };
  const { missing, choice, implicit, list, detail } = shown();
  return (
    <View title={l.trace}>
      {missing && (
        <Notice data="missing">
          <Phrase label={missing.label} values={{ id: <code>{missing.id}</code> }} />
        </Notice>
      )}
      {!spec.summary.plan && <Notice data="criteria-unavailable">{l.criteriaUnavailable}</Notice>}
      {/* On a phone the thread is a screen of its own, without the counts. */}
      <div className={`space-y-4 ${implicit ? "" : "hidden desk:block"}`}>
        <Kinds spec={spec} params={params} kind={kind} />
        <LinkCounts spec={spec} />
      </div>
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] trio:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
        <ListDetail choice={choice} implicit={implicit} detail={detail}>
          {list}
        </ListDetail>
      </div>
    </View>
  );
}
