import { Link, useSearch } from "@tanstack/react-router";
import { locks } from "../facts";
import { Locked, useSpec } from "../frame";
import { fill, useLabels } from "../labels";
import { Mark, Notice, Panel, Phrase, Severity, useTitle } from "../parts";

// Review shows the evaluations in record order, one at a time, with its
// findings.
export function Review() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/review" });
  useTitle(l.review, spec.title);
  if (locks(spec).review) {
    return <Locked title={l.review} />;
  }
  const { evaluations, findings } = spec.records.review;
  const named = search.rv ? evaluations.find((e) => e.line === search.rv) : undefined;
  const shown = named ?? evaluations[spec.summary.latest] ?? evaluations.at(-1);
  const finding = search.finding ? findings.find((f) => f.id === search.finding) : undefined;
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.review}
      </h2>
      {search.rv && !named && (
        <Notice data="missing">
          <Phrase label={l.noEvaluationAt} values={{ line: search.rv }} />
        </Notice>
      )}
      {search.finding && !finding && (
        <Notice data="missing">
          <Phrase label={l.noFinding} values={{ id: <code>{search.finding}</code> }} />
        </Notice>
      )}
      <Panel title={l.review} id="review-evaluations">
        <ul className="p-1.5">
          {evaluations.map((evaluation, i) => (
            <li key={evaluation.line}>
              <Link
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: evaluation.line }}
                resetScroll={false}
                id={`review-rv-${evaluation.line}`}
                className="flex min-h-11 items-center gap-2 rounded-md px-2.5 text-sm text-ink hover:bg-sunk"
                data-chosen={evaluation === shown ? "" : undefined}
                data-evaluation-line={evaluation.line}
              >
                {fill(l.evaluation, { n: i + 1 })}
                <Mark token={evaluation.verdict} />
                <code>{evaluation.revision}</code>
              </Link>
            </li>
          ))}
        </ul>
      </Panel>
      {shown && (
        <Panel title={fill(l.openCount, { n: shown.open.length })} id="review-findings">
          <ul className="p-1.5">
            {shown.open.map((id) => {
              const each = findings.find((f) => f.id === id);
              return (
                <li key={id}>
                  <Link
                    to="/specs/$month/$day/review"
                    params={params}
                    search={{ rv: shown.line, finding: id }}
                    resetScroll={false}
                    id={`review-finding-${id}`}
                    className="flex min-h-11 items-center gap-2 rounded-md px-2.5 text-sm text-ink hover:bg-sunk"
                    data-chosen={finding?.id === id ? "" : undefined}
                    data-finding={id}
                  >
                    <code className="text-blue-ink">{id}</code>
                    {each && <Severity token={each.severity} />}
                    <span className="min-w-0 flex-1 truncate" data-written="">
                      {each?.title}
                    </span>
                  </Link>
                </li>
              );
            })}
          </ul>
        </Panel>
      )}
      {finding && (
        <Panel title={finding.id} id="review-passage">
          <div
            className="record px-4 py-3"
            data-written=""
            dangerouslySetInnerHTML={{ __html: finding.passage.html }}
          />
        </Panel>
      )}
    </main>
  );
}
