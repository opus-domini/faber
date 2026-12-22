import { Panel } from "../../components/panel";
import { standing } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { LineLink } from "../../spec/line-link";
import { RecordContent } from "../../spec/record-content";
import { part } from "./rows";

// NextStep quotes the start of the next step that the latest complete
// evaluation recommends, in the shape the purpose has beside it.
export function NextStep() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const next = standing(spec).latest?.evaluation.next;
  if (!next || next.line === 0) return null;
  return (
    <Panel
      title={l.nextStep}
      id="overview-next"
      frame={part}
      aside={<LineLink params={params} record="review" line={next.line} id="overview-next-step" />}
    >
      <div className="px-4 py-4">
        <blockquote className="line-clamp-4" data-next-step="">
          <RecordContent content={next} data-written="" />
        </blockquote>
      </div>
    </Panel>
  );
}
