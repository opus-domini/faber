import { View } from "../../components/layout";
import { locks } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Indicators } from "../../spec/indicators";
import { LockNotice } from "../../spec/locks";
import { Evaluations, LatestEvidence } from "./activity";
import { Milestones } from "./milestones";
import { Purpose, Records } from "./records";
import { OpenFindings, Standing } from "./standing";

// Overview is the entry of a spec: where its review stands, its purpose, its
// milestones and final checks, its records, its evaluations and its latest
// evidence, in that order. Every part leads to the view that holds its detail.
export function Overview() {
  const { data: spec } = useSpec();
  const l = useLabels();
  useTitle(l.overview, spec.title);
  const lock = locks(spec);
  return (
    <View title={l.overview}>
      <LockNotice spec={spec} />
      <div className="desk:hidden">
        <Indicators spec={spec} place="overview" />
      </div>
      <Standing />
      <div className="@container">
        <div className="grid grid-cols-1 items-start gap-4 @4xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
          <div className="space-y-4">
            <OpenFindings />
            <Purpose />
            {!lock.plan && <Milestones />}
            <Records />
          </div>
          <div className="space-y-4">
            {spec.records.review.evaluations.length > 0 && <Evaluations />}
            {!lock.plan && <LatestEvidence />}
          </div>
        </div>
      </div>
    </View>
  );
}
