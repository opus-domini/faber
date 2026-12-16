import { useSuspenseQuery } from "@tanstack/react-query";
import { Link, createFileRoute, useNavigate, useRouterState } from "@tanstack/react-router";
import { useEffect } from "react";
import { projectQuery, specsQuery } from "../api";
import type { SpecRow } from "../api.gen";
import { Icon } from "../icons";
import { fill, useLabels } from "../labels";
import {
  Bar,
  FailureNotice,
  Mark,
  Notice,
  ReadAgain,
  ReadingFailed,
  keepListSearch,
  openedSpec,
} from "../parts";
import { inkClass, lookOf } from "../states";

interface ListSearch {
  q?: string;
}

export const Route = createFileRoute("/")({
  validateSearch: (search: Record<string, unknown>): ListSearch =>
    typeof search.q === "string" && search.q !== "" ? { q: search.q } : {},
  loader: ({ context }) => context.queryClient.ensureQueryData(specsQuery),
  component: Specs,
  errorComponent: ReadingFailed,
});

// matches tells whether a spec answers the filter, by its ID or its title.
export function matches(spec: SpecRow, q: string | undefined): boolean {
  if (!q) {
    return true;
  }
  const wanted = q.toLocaleLowerCase();
  return (
    spec.id.toLocaleLowerCase().includes(wanted) || spec.title.toLocaleLowerCase().includes(wanted)
  );
}

function Specs() {
  const l = useLabels();
  const search = Route.useSearch();
  const navigate = useNavigate({ from: "/" });
  const { data: project } = useSuspenseQuery(projectQuery);
  // A reading that fails keeps the rows it read last, under its notice.
  const { data, error } = useSuspenseQuery(specsQuery);
  const { missing, nowhere } = useRouterState({ select: (s) => s.location.state });
  useEffect(() => {
    keepListSearch(search);
    document.title = `${l.specs} · ${project.name} · ${l.brand}`;
  }, [search, l, project.name]);
  const shown = data.specs.filter((spec) => matches(spec, search.q));
  return (
    <>
      <Bar controls={<ReadAgain label={l.readAgain} />}>
        <span className="text-sm text-grey-ink" data-written="">
          {project.name}
        </span>
      </Bar>
      <main className="mx-auto max-w-5xl space-y-3 p-3 desk:p-4">
        {missing && <Notice data="missing">{fill(l.missingSpec, { id: missing })}</Notice>}
        {nowhere && <Notice data="missing">{fill(l.noPage, { path: nowhere })}</Notice>}
        {error && <FailureNotice error={error} />}
        <div className="flex flex-wrap items-center gap-3">
          <h1 id="view-title" tabIndex={-1} className="text-xl font-semibold">
            {l.specs}
          </h1>
          {data.specs.length > 0 && (
            <>
              <input
                type="search"
                value={search.q ?? ""}
                onChange={(event) =>
                  void navigate({
                    search: event.target.value ? { q: event.target.value } : {},
                    replace: true,
                  })
                }
                placeholder={l.filterSpecs}
                aria-label={l.filterSpecs}
                className="min-h-11 min-w-0 flex-1 rounded-md border border-line bg-panel px-3"
              />
              <span className="text-sm text-grey-ink" aria-live="polite">
                {fill(l.shown, { n: shown.length, total: data.specs.length })}
              </span>
            </>
          )}
        </div>
        {data.specs.length === 0 ? (
          <div className="rounded-md border border-line bg-panel p-4" data-empty="">
            <p>{l.noSpecs}</p>
            <p className="mt-1 text-grey-ink">
              <code>{l.noSpecsHint}</code>
            </p>
          </div>
        ) : shown.length === 0 ? (
          <p className="text-grey-ink">{fill(l.noMatch, { q: search.q ?? "" })}</p>
        ) : (
          <ul className="divide-y divide-line overflow-hidden rounded-md border border-line bg-panel">
            {shown.map((spec) => (
              <li key={spec.id}>
                <Row spec={spec} />
              </li>
            ))}
          </ul>
        )}
      </main>
    </>
  );
}

function Row({ spec }: { spec: SpecRow }) {
  const l = useLabels();
  const [month = "", day = ""] = spec.id.split("/");
  const { summary } = spec;
  return (
    <Link
      to="/specs/$month/$day"
      params={{ month, day }}
      id={`spec-${spec.id}`}
      className="flex flex-col gap-1 px-3 py-2 text-ink hover:bg-sunk desk:flex-row desk:items-center desk:gap-4"
      data-spec={spec.id}
      data-chosen={spec.id === openedSpec() ? "" : undefined}
    >
      <span className="min-w-0 flex-1">
        <span className="block font-medium" data-written="">
          {spec.title}
        </span>
        <code className="block text-sm text-grey-ink">{spec.id}</code>
      </span>
      <span className="flex flex-wrap items-center gap-2" aria-label={l.records}>
        {spec.records
          .filter((record) => record.state !== "absent")
          .map((record) => (
            <RecordChip key={record.kind} kind={record.kind} state={record.state} />
          ))}
      </span>
      {summary.plan && (
        <span className="text-sm whitespace-nowrap" data-count="">
          {fill(l.itemsMarked, { marked: summary.items.marked, total: summary.items.total })}
        </span>
      )}
      {summary.latest >= 0 && (
        <span className="flex items-center gap-1" title={l.latestVerdict} data-verdict="">
          <Mark token={summary.verdict} />
          <code className="text-sm text-grey-ink">{summary.revision}</code>
        </span>
      )}
    </Link>
  );
}

// RecordChip names a record with the icon of its state, and the state as the
// inspection writes it unless the record is recognized.
function RecordChip({ kind, state }: { kind: string; state: string }) {
  const look = lookOf(state);
  return (
    <span
      className={`inline-flex items-center gap-1 text-sm ${inkClass[look.tone]}`}
      data-record={kind}
      data-record-state={state}
      data-tone={look.tone}
    >
      <Icon name={look.icon} />
      <span translate="no">{kind}</span>
      {/* A recognized record, the usual case, says so to a reader that does not see its icon. */}
      <span translate="no" className={state === "recognized" ? "sr-only" : ""}>
        {state}
      </span>
    </span>
  );
}
