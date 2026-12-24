import { View } from "../../components/layout";
import { useLabels } from "../../i18n/labels";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Indicators } from "../../spec/indicators";
import { LockNotice } from "../../spec/locks";
import { Evaluations } from "./evaluations";
import { Goals } from "./goals";
import { NotCovered } from "./not-covered";
import { Purpose } from "./purpose";
import { Records } from "./records";
import { Remaining } from "./remaining";
import { Standing } from "./standing";

// Overview is the entry of a spec: where its review stands, its records, its
// evaluations, what it is for beside what is left and what the review does
// not cover, and its goals. It holds no detail of its own: every part leads to the view that has it.
// Each part takes the whole width, so none leaves a gap under a shorter one.
export function Overview() {
  const { data: spec } = useSpec();
  const l = useLabels();
  useTitle(l.overview, spec.title);
  return (
    <View title={l.overview}>
      <LockNotice spec={spec} />
      <div className="desk:hidden">
        <Indicators spec={spec} place="overview" />
      </div>
      <Standing />
      <Records />
      <Evaluations />
      <div className="@container">
        {/* In two columns an odd first part takes a line of its own. */}
        <div className="grid gap-px overflow-clip rounded-panel border border-line bg-line empty:hidden @4xl:@max-7xl:grid-cols-2 @4xl:@max-7xl:*:first:nth-last-[odd]:col-span-full @7xl:auto-cols-fr @7xl:grid-flow-col">
          <Purpose />
          <Remaining />
          <NotCovered />
        </div>
      </div>
      <Goals />
    </View>
  );
}
