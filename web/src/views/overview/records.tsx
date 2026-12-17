import { Link } from "@tanstack/react-router";
import { Icon } from "../../components/icons";
import { Panel } from "../../components/panel";
import { counted, recordKinds, type Counted } from "../../domain/facts";
import { count, fill, useLabels, useLanguage } from "../../i18n/labels";
import { formatTime } from "../../i18n/time";
import { useSpec } from "../../spec/context";
import { LineLink } from "../../spec/line-link";
import { RecordState } from "../../spec/marks";
import { RecordContent } from "../../spec/record-content";
import { overviewRow } from "./rows";

// Purpose is the first paragraph of the summary of the requirements, with the
// line it comes from.
export function Purpose() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  if (spec.purpose.line === 0) {
    return null;
  }
  const params2 = { ...params, record: "requirements" };
  return (
    <Panel
      title={l.purpose}
      id="overview-purpose"
      aside={
        <LineLink
          params={params}
          record="requirements"
          line={spec.purpose.line}
          id="overview-purpose-line"
          data={{ "data-purpose-line": spec.purpose.line }}
        />
      }
    >
      <div className="space-y-3 px-4 py-3">
        <RecordContent content={spec.purpose} data-written="" />
        <Link
          to="/specs/$month/$day/read/$record"
          params={params2}
          id="overview-read-requirements"
          className="inline-flex min-h-target items-center font-medium text-accent desk:min-h-6"
        >
          {l.readTheRequirements}
        </Link>
      </div>
    </Panel>
  );
}

const countKeys: (keyof Counted)[] = [
  "criteria",
  "milestones",
  "items",
  "entries",
  "evaluations",
  "findings",
];

// Records lists each record with its path and what the inspection counted.
export function Records() {
  const { data: spec, params, dataUpdatedAt: readAt } = useSpec();
  const l = useLabels();
  const language = useLanguage();
  return (
    <Panel
      title={l.records}
      id="overview-records"
      aside={fill(l.asReadAt, { time: formatTime(readAt, language) })}
    >
      <ul className="divide-y divide-line">
        {recordKinds
          .filter((kind) => spec.records[kind].state !== "absent")
          .map((kind) => {
            const record = spec.records[kind];
            const what = counted(record);
            return (
              <li key={kind}>
                <Link
                  to="/specs/$month/$day/read/$record"
                  params={{ ...params, record: kind }}
                  id={`overview-record-${kind}`}
                  className={`${overviewRow} flex-wrap gap-y-1`}
                  data-overview-record={kind}
                >
                  <Icon name="file-text" />
                  <code className="font-semibold">{kind}.md</code>
                  {record.state !== "recognized" && <RecordState state={record.state} />}
                  <span
                    className="min-w-0 flex-1 text-sm text-muted empty:hidden @max-md:order-last @max-md:basis-full @max-md:pl-7"
                    data-counted=""
                  >
                    {countKeys
                      .filter((key) => what[key] !== undefined)
                      .map((key) => count(l, key, what[key]!))
                      .join(" · ")}
                  </span>
                  <span className="ml-auto text-xs whitespace-nowrap text-muted">
                    {count(l, "lines", record.lines)}
                  </span>
                </Link>
              </li>
            );
          })}
      </ul>
    </Panel>
  );
}
