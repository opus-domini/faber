import { useSearch } from "@tanstack/react-router";
import { ListDetail, View } from "../../components/layout";
import { Notice } from "../../components/notice";
import { locks } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Locked } from "../../spec/locks";
import { EvaluationDetail, Judged, OnlyEvaluation } from "./evaluation";
import { Evaluations } from "./evaluations";
import { FindingDetail } from "./finding-detail";
import { Findings } from "./findings";
import { ReviewPanel } from "./review-panel";
import { selectReview } from "./selection";

const columns =
  "grid grid-cols-1 items-start gap-4 desk:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] trio:grid-cols-[minmax(24rem,1fr)_minmax(0,2fr)]";

// Review lists the evaluations, or all that they found, and shows one of them
// whole beside the list. At 760 px and under the detail is a screen of its own.
// On a desk the view opens the latest evaluation, or the first finding of the
// list, when the address names none. The only evaluation of a review stands
// where its list would, beside what it judged.
export function Review() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/review" });
  useTitle(l.review, spec.title);
  if (locks(spec).review) {
    return <Locked title={l.review} />;
  }
  const { selected, opened, implicit, missingEvaluation, missingFinding } = selectReview(
    spec,
    search,
  );
  const chosen = { ...selected, params };
  const { evaluation, evaluations } = chosen;
  const alone = !opened && evaluations.length === 1;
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
      <div className={columns}>
        <ListDetail
          choice={opened?.id ?? evaluation.id}
          implicit={implicit}
          together={alone}
          detail={
            opened ? (
              <FindingDetail chosen={chosen} finding={opened} />
            ) : alone ? (
              <section
                className="overflow-clip rounded-panel border border-line bg-panel pt-3"
                aria-label={l.resultsTitle}
                data-panel="review-judged"
              >
                <Judged chosen={chosen} />
              </section>
            ) : (
              <EvaluationDetail chosen={chosen} />
            )
          }
        >
          <ReviewPanel chosen={chosen} list={opened ? "findings" : "evaluations"}>
            {opened ? (
              <Findings chosen={chosen} current={opened} implicit={implicit} />
            ) : alone ? (
              <OnlyEvaluation chosen={chosen} />
            ) : (
              <Evaluations chosen={chosen} implicit={implicit} />
            )}
          </ReviewPanel>
        </ListDetail>
      </div>
    </View>
  );
}
