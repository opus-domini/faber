import { useSearch } from "@tanstack/react-router";
import { ListDetail, pinned } from "../../components/layout";
import { Notice } from "../../components/notice";
import { locks } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Locked } from "../../spec/locks";
import { nestedLists } from "../../spec/nested";
import { Checklist } from "./checklist";
import { ItemDetail } from "./item-detail";
import { MilestoneSelector } from "./milestone-selector";
import { MilestoneIndex, milestoneRows } from "./milestones";
import { selectPlan, type Chosen } from "./selection";

// Plan shows the index of the milestones, the checklist of the chosen one and
// the detail of an item, side by side when the view has 69.5rem: the index
// takes 15rem, and the checklist and the detail 420 px each. With less room
// the index is a selector above the checklist, and at 760 px and under the
// item is a screen of its own. Each choice is an entry of the history. On a
// desk, a milestone opens its first open item when the address names none,
// or its first item when all are marked; the final checks open none, for
// they have no detail, and take the whole width.
export function Plan() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/plan" });
  useTitle(l.plan, spec.title);
  if (locks(spec).plan) {
    return <Locked title={l.plan} />;
  }
  const { selected, opened, implicit, missingItem, missingMilestone } = selectPlan(spec, search);
  const chosen: Chosen = { ...selected, params, nested: nestedLists(spec.records.plan.html) };
  const milestones = milestoneRows(spec, l);
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.plan}
      </h2>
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
      <div className="@container">
        <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-2 @plan:grid-cols-[15rem_minmax(0,1fr)_minmax(0,1fr)]">
          <div className={`hidden @plan:block ${pinned}`}>
            <MilestoneIndex rows={milestones} chosen={chosen} />
          </div>
          <ListDetail
            choice={opened?.id}
            implicit={implicit}
            detail={opened && <ItemDetail chosen={chosen} item={opened} />}
          >
            <MilestoneSelector rows={milestones} chosen={chosen} />
            <Checklist chosen={chosen} item={opened} implicit={implicit} />
          </ListDetail>
        </div>
      </div>
    </main>
  );
}
