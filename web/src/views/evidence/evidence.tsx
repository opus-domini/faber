import { useSearch } from "@tanstack/react-router";
import { View, ListDetail } from "../../components/layout";
import { Notice } from "../../components/notice";
import { locks } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { evidenceSearch } from "../../navigation/search";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Locked } from "../../spec/locks";
import { EntryDetail } from "./entry-detail";
import { Log } from "./log";
import { selectEvidence } from "./selection";

// Evidence lists the entries of the execution under the filters of its head,
// the newest first, and shows the chosen one whole beside them. At 760 px and
// under the entry is a screen of its own. On a desk the view opens the first
// entry of the list when the address names none. The only entry of a record
// stands without a list, about as wide as beside one.
export function Evidence() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  // The router keeps in the query the values that no choice has.
  const search = evidenceSearch({ ...useSearch({ from: "/specs/$month/$day/evidence" }) });
  useTitle(l.evidence, spec.title);
  if (locks(spec).evidence) {
    return <Locked title={l.evidence} />;
  }
  const { selected, opened, filtered } = selectEvidence(spec, search);
  const { entry } = selected;
  const chosen = { ...selected, params };
  const { plan } = spec.records;
  const noMilestone =
    search.group !== undefined &&
    search.group !== "FINAL" &&
    !plan.milestones.some(({ id }) => id === search.group);
  const noItem =
    search.item !== undefined &&
    ![...plan.items, ...plan.final].some(({ id }) => id === search.item);
  const alone = spec.records.execution.events.length === 1 ? opened : undefined;
  return (
    <View title={l.evidence}>
      {search.entry && !entry && (
        <Notice data="missing">
          <Phrase label={filtered ? l.entryFiltered : l.noEntry} values={{ id: search.entry }} />
        </Notice>
      )}
      {noMilestone && (
        <Notice data="missing">
          <Phrase label={l.noMilestone} values={{ id: <code>{search.group}</code> }} />
        </Notice>
      )}
      {noItem && (
        <Notice data="missing">
          <Phrase label={l.noItem} values={{ id: <code>{search.item}</code> }} />
        </Notice>
      )}
      {alone ? (
        <div className="max-w-4xl">
          <EntryDetail chosen={chosen} entry={alone} />
        </div>
      ) : (
        <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-2 trio:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
          <ListDetail
            choice={opened?.line}
            implicit={!entry}
            detail={opened && <EntryDetail chosen={chosen} entry={opened} />}
            wide={false}
          >
            <Log chosen={chosen} current={opened} implicit={!entry} />
          </ListDetail>
        </div>
      )}
    </View>
  );
}
