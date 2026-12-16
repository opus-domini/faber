import { Link, useSearch } from "@tanstack/react-router";
import { locks } from "../facts";
import { Locked, useSpec } from "../frame";
import { useLabels } from "../labels";
import { Mark, Notice, Panel, Phrase, useTitle } from "../parts";

// Evidence shows the entries of the plan in record order, and the chosen one.
export function Evidence() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/evidence" });
  useTitle(l.evidence, spec.title);
  if (locks(spec).evidence) {
    return <Locked title={l.evidence} />;
  }
  const events = spec.records.plan.events;
  const chosen = search.entry ? events.find((e) => e.line === search.entry) : undefined;
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.evidence}
      </h2>
      {search.entry && !chosen && (
        <Notice data="missing">{fillLine(l.noEntry, search.entry)}</Notice>
      )}
      <Panel title={l.evidence} id="evidence-entries">
        <ul className="p-1.5">
          {events.map((event) => (
            <li key={event.line}>
              <Link
                to="/specs/$month/$day/evidence"
                params={params}
                search={{ entry: event.line }}
                resetScroll={false}
                id={`evidence-entry-${event.line}`}
                className="flex min-h-11 items-center gap-2 rounded-md px-2.5 text-sm text-ink hover:bg-sunk"
                data-chosen={event === chosen ? "" : undefined}
                data-entry={event.line}
              >
                <code className="text-blue-ink">L{event.line}</code>
                <Mark token={event.action} ground={false} />
                <span className="min-w-0 flex-1 truncate" data-written="">
                  {event.text}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      </Panel>
    </main>
  );
}

function fillLine(label: string, line: number) {
  return <Phrase label={label} values={{ line }} />;
}
