import { Panel } from "../../components/panel";
import { useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { LineLink } from "../../spec/line-link";
import { RecordContent } from "../../spec/record-content";
import { part } from "./rows";

// Purpose is what the requirements say the work is for: the first paragraph
// of their summary, as the record writes it.
export function Purpose() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { purpose } = spec;
  if (purpose.line === 0) return null;
  return (
    <Panel
      title={l.purpose}
      id="overview-purpose"
      frame={part}
      aside={
        <LineLink
          params={params}
          record="requirements"
          line={purpose.line}
          id="overview-purpose-line"
          data={{ "data-purpose-line": purpose.line }}
        />
      }
    >
      <div className="px-4 py-4">
        <RecordContent content={purpose} data-written="" />
      </div>
    </Panel>
  );
}
