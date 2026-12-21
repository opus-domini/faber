import { View } from "../../components/layout";
import { useLabels } from "../../i18n/labels";
import { useTitle } from "../../navigation/title";
import { useSpec } from "../../spec/context";
import { Indicators } from "../../spec/indicators";
import { LockNotice } from "../../spec/locks";
import { Attention } from "./attention";
import { History } from "./history";
import { Purpose } from "./purpose";
import { Records } from "./records";
import { Standing } from "./standing";

// Overview is the entry of a spec: where its review stands, its records, what
// it is for, what still needs attention and how it got here. It holds no
// detail of its own: every part leads to the view that has it.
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
      <div className="@container">
        <div className="grid grid-cols-1 items-start gap-4 @4xl:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
          <Purpose />
          <div className="space-y-4">
            <Attention />
            <History />
          </div>
        </div>
      </div>
    </View>
  );
}
