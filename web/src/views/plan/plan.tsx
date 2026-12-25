import { useSearch } from "@tanstack/react-router";
import { View, ListDetail, pinned } from "../../components/layout";
import { Notice } from "../../components/notice";
import { locks } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Locked } from "../../spec/locks";
import { nestedContent } from "../../spec/nested";
import { Checklist } from "./checklist";
import { ItemDetail } from "./item-detail";
import { MilestoneHead } from "./milestone-head";
import { MilestoneIndex, milestoneRows } from "./milestones";
import { selectPlan, type Chosen } from "./selection";

// Plan shows the index of the milestones and, beside it, the chosen one: its
// head over its checklist and the detail of an item, with the most room for the
// detail. Under 69.5rem the head also chooses the milestone in place of the
// index, and at 760 px and under the item is a screen of its own. Each choice is
// an entry of the history. On a desk, a milestone opens its first open item when
// the address names none, or its first item when all are marked, including in
// the final checks.
export function Plan() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/plan" });
  useTitle(l.plan, spec.title);
  if (locks(spec).plan) {
    return <Locked title={l.plan} />;
  }
  const { selected, opened, implicit, missingItem, missingMilestone } = selectPlan(spec, search);
  const chosen: Chosen = { ...selected, params, nested: nestedContent(spec.records.plan.html) };
  const milestones = milestoneRows(spec, l);
  return (
    <View title={l.plan}>
      {missingItem && (
        <Notice data="missing">
          <Phrase label={l.noItem} values={{ id: <code>{missingItem}</code> }} />
        </Notice>
      )}
      {missingMilestone && (
        <Notice data="missing">
          <Phrase label={l.noMilestone} values={{ id: <code>{missingMilestone}</code> }} />
        </Notice>
      )}
      <div className="@container/view">
        <div className="grid grid-cols-1 items-start gap-x-4 gap-y-3 desk:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] @plan/view:grid-cols-[16rem_minmax(20rem,2fr)_minmax(0,3fr)] @plan/view:grid-rows-[auto_1fr]">
          <div className={`row-span-2 hidden @plan/view:block ${pinned}`}>
            <MilestoneIndex rows={milestones} chosen={chosen} />
          </div>
          <div
            className={`@container/head min-w-0 desk:col-span-2 ${implicit ? "" : "hidden desk:block"}`}
          >
            <MilestoneHead rows={milestones} chosen={chosen} />
          </div>
          <ListDetail
            choice={opened?.id}
            implicit={implicit}
            stays
            detail={opened && <ItemDetail chosen={chosen} item={opened} />}
          >
            <Checklist chosen={chosen} item={opened} implicit={implicit} />
          </ListDetail>
        </div>
      </div>
    </View>
  );
}
