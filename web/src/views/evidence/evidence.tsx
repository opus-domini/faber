import { useSearch } from "@tanstack/react-router";
import { View, ListDetail } from "../../components/layout";
import { Notice } from "../../components/notice";
import { locks } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Locked } from "../../spec/locks";
import { EntryDetail } from "./entry-detail";
import { Log } from "./log";
import { selectEvidence } from "./selection";

// Evidence shows the entries of the plan in record order, under a filter of
// phase and one of action, and the chosen entry beside it. At 760 px and under
// the entry is a screen of its own. On a desk the view opens the latest entry
// the filters keep when the address names none.
export function Evidence() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/evidence" });
  useTitle(l.evidence, spec.title);
  if (locks(spec).evidence) {
    return <Locked title={l.evidence} />;
  }
  const { selected, opened, filtered } = selectEvidence(spec, search);
  const { entry } = selected;
  const chosen = { ...selected, params };
  return (
    <View title={l.evidence}>
      {search.entry && !entry && (
        <Notice data="missing">
          <Phrase label={filtered ? l.entryFiltered : l.noEntry} values={{ id: search.entry }} />
        </Notice>
      )}
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-2 trio:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
        <ListDetail
          choice={opened?.line}
          implicit={!entry}
          detail={opened && <EntryDetail chosen={chosen} entry={opened} />}
        >
          <Log chosen={chosen} current={opened} implicit={!entry} />
        </ListDetail>
      </div>
    </View>
  );
}
