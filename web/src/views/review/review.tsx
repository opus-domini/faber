import { useSearch } from "@tanstack/react-router";
import { ListDetail, View, pinned } from "../../components/layout";
import { Notice } from "../../components/notice";
import { locks } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Locked } from "../../spec/locks";
import { EvaluationView } from "./evaluation";
import { Evaluations, Selector } from "./evaluations";
import { FindingDetail } from "./finding-detail";
import { FindingIndex } from "./findings";
import { selectReview } from "./selection";

// Review lists the evaluations and every finding, shows one evaluation at a
// time, and follows one finding beside it. In a narrow window the lists give
// way to the arrows of the evaluation, and on a phone the finding is a screen
// of its own.
export function Review() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/review" });
  useTitle(l.review, spec.title);
  if (locks(spec).review) {
    return <Locked title={l.review} />;
  }
  const { selected, opened, missingEvaluation, missingFinding } = selectReview(spec, search);
  const chosen = { ...selected, params };
  return (
    <View title={l.review}>
      {missingEvaluation !== undefined && (
        <Notice data="missing">
          <Phrase label={l.noEvaluationAt} values={{ id: missingEvaluation }} />
        </Notice>
      )}
      {missingFinding && (
        <Notice data="missing">
          <Phrase label={l.noFinding} values={{ id: <code>{missingFinding}</code> }} />
        </Notice>
      )}
      <div className="grid grid-cols-1 items-start gap-4 desk:grid-cols-[minmax(0,1.35fr)_minmax(0,1fr)] trio:grid-cols-[15.5rem_minmax(0,1.5fr)_minmax(0,1fr)]">
        <div className={`hidden min-w-0 space-y-4 trio:block ${pinned}`}>
          <Evaluations chosen={chosen} />
          <FindingIndex chosen={chosen} opened={opened} />
        </div>
        <ListDetail
          choice={opened}
          implicit={!selected.finding}
          detail={opened && <FindingDetail chosen={chosen} id={opened} />}
        >
          <Selector chosen={chosen} />
          <EvaluationView chosen={chosen} opened={opened} />
        </ListDetail>
      </div>
    </View>
  );
}
