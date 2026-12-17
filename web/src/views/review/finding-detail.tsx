import { useRouter } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Decision } from "../../api.gen";
import { Inline } from "../../components/inline";
import type { FindingAt } from "../../domain/verdicts";
import { fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { BackRow, useScreen } from "../../navigation/screen";
import type { SpecParams } from "../../spec/context";
import { LineLink } from "../../spec/line-link";
import { Severity, Status } from "../../spec/marks";
import { RecordContent } from "../../spec/record-content";
import { Proof } from "../../spec/proof";
import type { Chosen } from "./selection";

// FindingDetail opens a finding: its passage as the review wrote it, and the
// decision of this evaluation or what a later one decided.
export function FindingDetail({
  chosen,
  row,
  fate,
  place,
}: {
  chosen: Chosen;
  row: FindingAt;
  fate: ReactNode;
  place: { index: number; total: number };
}) {
  const l = useLabels();
  const router = useRouter();
  const { params, evaluation, index } = chosen;
  const { finding } = row;
  useScreen("review-back", row.id);
  const toList = () =>
    void router.navigate({
      to: "/specs/$month/$day/review",
      params,
      search: { rv: evaluation.id },
    });
  return (
    <div className="space-y-3 desk:col-span-full desk:space-y-0" data-finding-detail={row.id}>
      <BackRow
        id="review-back"
        label={fill(l.backToEvaluation, { n: index + 1 })}
        toList={toList}
        place={{
          index: place.index,
          text: fill(l.findingPlace, { n: place.index, total: place.total }),
        }}
      >
        {fill(l.evaluation, { n: index + 1 })}
      </BackRow>
      <div className="space-y-4 rounded-panel border border-line bg-panel px-4 py-3 desk:col-span-full desk:rounded-none desk:border-0 desk:border-t desk:bg-sunk desk:px-3">
        <div className="flex flex-wrap items-center gap-2 desk:hidden">
          <code className="font-semibold">{row.id}</code>
          {finding && <Severity token={finding.severity} />}
          {fate}
        </div>
        {finding && (
          <p className="font-semibold desk:hidden" data-written="">
            <Inline text={finding.title} />
          </p>
        )}
        {finding ? (
          <section aria-labelledby="review-passage" className="space-y-1.5">
            <div className="flex items-center gap-2">
              <h5 id="review-passage" className="text-sm font-semibold">
                {l.finding}
              </h5>
              <span className="ml-auto">
                <LineLink
                  id={`review-finding-source-${finding.line}`}
                  params={params}
                  record="review"
                  line={finding.line}
                />
              </span>
            </div>
            <RecordContent
              content={finding.passage}
              className="max-w-measure text-sm/record"
              data-written=""
              data-passage=""
            />
          </section>
        ) : (
          <p className="text-sm text-muted">
            <Phrase label={l.undescribed} values={{ id: <code>{row.id}</code> }} />
          </p>
        )}
        {row.decision && (
          <DecisionPart
            id="review-decision"
            title={l.decisionHere}
            decision={row.decision}
            params={params}
            data="here"
          />
        )}
        {row.after && (
          <DecisionPart
            id="review-decision-after"
            title={fill(l.decisionIn, { n: row.after.number })}
            decision={row.after.decision}
            params={params}
            data="after"
          />
        )}
      </div>
    </div>
  );
}

// DecisionPart is a decision written of a finding: its status, its line and
// its reason.
function DecisionPart({
  id,
  title,
  decision,
  params,
  data,
}: {
  id: string;
  title: string;
  decision: Decision;
  params: SpecParams;
  data: "here" | "after";
}) {
  return (
    <section aria-labelledby={id} className="space-y-1.5" data-decision={data}>
      <div className="flex flex-wrap items-center gap-2">
        <h5 id={id} className="text-sm font-semibold">
          {title}
        </h5>
        <Status token={decision.status} />
        <span className="ml-auto">
          <LineLink
            id={`review-decision-source-${decision.line}`}
            params={params}
            record="review"
            line={decision.line}
          />
        </span>
      </div>
      {decision.text && (
        <p className="max-w-measure text-sm/record break-words" data-written="">
          <Proof
            origin={`decision-${decision.line}`}
            text={decision.text}
            sources={decision.sources}
            params={params}
          />
        </p>
      )}
    </section>
  );
}
