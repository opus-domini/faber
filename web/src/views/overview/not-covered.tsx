import { Panel } from "../../components/panel";
import { standing } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { Limits } from "../../spec/limits";
import { LineLink } from "../../spec/line-link";
import { part } from "./rows";

// NotCovered says what the latest verdict does not cover, in the shape the
// purpose has beside it.
export function NotCovered() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const evaluation = standing(spec)?.evaluation;
  if (!evaluation) return null;
  return (
    <Panel
      title={l.notCovered}
      id="overview-limits"
      frame={part}
      aside={
        <LineLink
          params={params}
          record="review"
          line={evaluation.line}
          id="overview-limits-line"
        />
      }
    >
      <div className="px-4 py-4">
        <Limits evaluation={evaluation} origin="overview" />
      </div>
    </Panel>
  );
}
