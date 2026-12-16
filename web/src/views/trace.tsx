import { Link, useSearch } from "@tanstack/react-router";
import { locks } from "../facts";
import { Locked, useSpec } from "../frame";
import { useLabels } from "../labels";
import { Notice, Panel, Phrase, useTitle } from "../parts";

// Trace shows the criteria and the chain of the chosen one.
export function Trace() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/trace" });
  useTitle(l.trace, spec.title);
  if (locks(spec).trace) {
    return <Locked title={l.trace} />;
  }
  const criteria = spec.records.requirements.criteria;
  const chosen = search.ac ? criteria.find((c) => c.id === search.ac) : criteria[0];
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.trace}
      </h2>
      {search.ac && !chosen && (
        <Notice data="missing">
          <Phrase label={l.noCriterion} values={{ id: <code>{search.ac}</code> }} />
        </Notice>
      )}
      <Panel title={l.criteria} id="trace-criteria">
        <ul className="p-1.5">
          {criteria.map((criterion) => (
            <li key={criterion.id}>
              <Link
                to="/specs/$month/$day/trace"
                params={params}
                search={{ ac: criterion.id }}
                resetScroll={false}
                id={`trace-ac-${criterion.id}`}
                className="flex min-h-11 items-center gap-2 rounded-md px-2.5 text-sm text-ink hover:bg-sunk"
                data-chosen={criterion === chosen ? "" : undefined}
                data-criterion={criterion.id}
              >
                <code className="text-blue-ink">{criterion.id}</code>
                <span className="min-w-0 flex-1 truncate" data-written="">
                  {criterion.text}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      </Panel>
    </main>
  );
}
