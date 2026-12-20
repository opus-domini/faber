import { useSearch } from "@tanstack/react-router";
import { View, ListDetail } from "../../components/layout";
import { Notice } from "../../components/notice";
import { locks } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Locked } from "../../spec/locks";
import { ChainView } from "./chain";
import { Criteria } from "./criteria";
import { ImpactTrace } from "./impacts";
import { selectTrace } from "./selection";

// Trace keeps impact declarations independent of criterion coverage and
// progress. The chain of the chosen criterion has four steps: the
// criterion, the items of the plan that declare it, their evidence entries,
// and the result each evaluation gave it. The results stand apart from the
// entries: no line joins them. At 760 px and under the chain is a screen of
// its own. On a desk the view opens the first criterion that does not pass
// when the address names none, or the first one when all pass.
export function Trace() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/trace" });
  useTitle(l.trace, spec.title);
  if (locks(spec).trace) {
    return <Locked title={l.trace} />;
  }
  if (search.impact || search.group === "impacts" || !spec.summary.plan) {
    return <ImpactTrace search={search} />;
  }
  const { selected, criterion, opened } = selectTrace(spec, search);
  const chosen = { ...selected, params };
  return (
    <View title={l.trace}>
      {search.ac && !criterion && (
        <Notice data="missing">
          <Phrase label={l.noCriterion} values={{ id: <code>{search.ac}</code> }} />
        </Notice>
      )}
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
        <ListDetail
          choice={opened?.id}
          implicit={!criterion}
          detail={opened && <ChainView chosen={chosen} criterion={opened} />}
        >
          <Criteria chosen={chosen} current={opened} implicit={!criterion} />
        </ListDetail>
      </div>
    </View>
  );
}
