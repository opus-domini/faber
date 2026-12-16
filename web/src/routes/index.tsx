import { useSuspenseQuery } from "@tanstack/react-query";
import { Link, createFileRoute, useNavigate } from "@tanstack/react-router";
import { useEffect } from "react";
import { specsQuery } from "../api/queries";
import { useProject } from "../api/project";
import type { SpecRow } from "../api.gen";
import { recordKinds, shortRevision } from "../domain/facts";
import { formatTime } from "../frame";
import { Icon } from "../components/icons";
import { count, fill, useLabels, useLanguage } from "../i18n/labels";
import { useListMemory } from "../navigation/list-memory";
import { recordWord } from "../spec/marks";
import {
  Bar,
  FailureNotice,
  Mark,
  Notice,
  Phrase,
  ReadAgain,
  ReadingFailed,
  page,
  rowText,
  useArrivalNotice,
  useTitle,
} from "../parts";
import { inkClass, lookOf } from "../components/states";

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

// The columns of the list on a desk: the spec, one for each record in the
// order of Read, the plan, the latest verdict and, from 1160 px, its revision,
// as wide as the longest one up to 16rem. Every row lays its cells on these
// columns, so each one reads down the list. The records share one gutter, so a
// record no spec has leaves no gap.
const columns =
  "desk:grid desk:grid-cols-[minmax(16rem,1fr)_repeat(4,max-content)_max-content_max-content] desk:gap-x-3 trio:grid-cols-[minmax(16rem,1fr)_repeat(4,max-content)_max-content_max-content_fit-content(16rem)] trio:gap-x-4";
const shared = "desk:col-span-full desk:grid desk:grid-cols-subgrid";

function Specs() {
  const l = useLabels();
  const language = useLanguage();
  const search = Route.useSearch();
  const navigate = useNavigate({ from: "/" });
  const project = useProject();
  // A reading that fails keeps the rows it read last, under its notice.
  const { data, error, dataUpdatedAt } = useSuspenseQuery(specsQuery);
  const { missing, nowhere } = useArrivalNotice();
  const { rememberFilter, opened } = useListMemory();
  useEffect(() => rememberFilter(search.q), [rememberFilter, search.q]);
  useTitle(l.specs, project.name);
  const shown = data.specs.filter((spec) => matches(spec, search.q));
  return (
    <>
      <Bar
        controls={
          <>
            <p
              className="hidden items-center gap-1 text-sm text-muted desk:flex"
              data-read-at={dataUpdatedAt}
            >
              <Icon name="clock" />
              {fill(l.readAt, { time: formatTime(dataUpdatedAt, language) })}
            </p>
            <ReadAgain label={l.readAgain} />
          </>
        }
      >
        <span className="text-sm text-muted" data-written="">
          {project.name}
        </span>
      </Bar>
      <main className={`${page} space-y-3 px-3 py-3 desk:py-4`}>
        {missing && (
          <Notice data="missing">
            <Phrase label={l.missingSpec} values={{ id: <code translate="no">{missing}</code> }} />
          </Notice>
        )}
        {nowhere && (
          <Notice data="missing">
            <Phrase label={l.noPage} values={{ path: <code translate="no">{nowhere}</code> }} />
          </Notice>
        )}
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
                className="min-h-target w-full min-w-0 rounded-control border border-line bg-panel px-3 desk:w-auto desk:max-w-xl desk:flex-1"
              />
              <span className="text-sm text-muted" aria-live="polite">
                {fill(l.shown, { n: shown.length, total: data.specs.length })}
              </span>
            </>
          )}
        </div>
        {data.specs.length === 0 ? (
          <div className="rounded-panel border border-line bg-panel px-4 py-3" data-empty="">
            <p>{l.noSpecs}</p>
            <p className="mt-1 text-muted">
              <Phrase
                label={l.noSpecsHint}
                values={{ command: <code translate="no">faber spec new &lt;slug&gt;</code> }}
              />
            </p>
          </div>
        ) : shown.length === 0 ? (
          <div
            className="flex flex-wrap items-center gap-x-4 gap-y-1 rounded-panel border border-line bg-panel px-4 py-3"
            data-none=""
          >
            <p className="text-muted">{fill(l.noMatch, { q: search.q ?? "" })}</p>
            <Link
              to="/"
              search={{}}
              replace
              className="inline-flex min-h-target items-center font-medium text-accent hover:underline desk:min-h-0"
              id="clear-filter"
            >
              {l.clearFilter}
            </Link>
          </div>
        ) : (
          <ul
            className={`flex flex-col gap-y-0.5 rounded-panel border border-line bg-panel p-1.5 ${columns}`}
          >
            {shown.map((spec) => (
              <li key={spec.id} className={shared}>
                <Row spec={spec} selected={spec.id === opened} />
              </li>
            ))}
          </ul>
        )}
      </main>
    </>
  );
}

function Row({ spec, selected }: { spec: SpecRow; selected: boolean }) {
  const l = useLabels();
  const [month = "", day = ""] = spec.id.split("/");
  const { summary } = spec;
  const states = new Map(spec.records.map((record) => [record.kind, record.state]));
  const present = spec.records.filter((record) => record.state !== "absent");
  const unread = present.length > 0 && present.every((record) => record.state === "unrecognized");
  return (
    <Link
      to="/specs/$month/$day"
      params={{ month, day }}
      id={`spec-${spec.id}`}
      className={`flex flex-col gap-1.5 rounded-control px-2.5 py-2.5 text-ink hover:bg-hover desk:items-center desk:gap-y-0 desk:[column-gap:normal] ${shared}`}
      data-spec={spec.id}
      data-chosen={selected ? "" : undefined}
    >
      <span className="min-w-0">
        <span className={`font-medium ${rowText}`} data-written="">
          {spec.title}
        </span>
        <code className="block truncate text-sm text-muted" title={spec.id}>
          {spec.id}
        </code>
      </span>
      <span className="flex flex-wrap items-center gap-x-3 gap-y-1 desk:col-span-4 desk:grid desk:grid-cols-subgrid desk:gap-x-0">
        <span className="sr-only">{l.records}:</span>
        {unread ? (
          <span
            className="inline-flex items-center gap-1 text-sm whitespace-nowrap text-muted desk:col-span-4"
            data-unread=""
          >
            <Icon name="lock" />
            {l.notRecognized}
          </span>
        ) : (
          recordKinds.map((kind) => {
            const state = states.get(kind) ?? "absent";
            return state === "absent" ? (
              <span key={kind} className="hidden desk:block" />
            ) : (
              <RecordChip key={kind} kind={kind} state={state} />
            );
          })
        )}
      </span>
      {summary.plan ? (
        <span
          className="flex items-center gap-2 text-sm whitespace-nowrap tabular-nums desk:justify-between"
          title={fill(count(l, "itemsMarkedOf", summary.items.total), {
            marked: summary.items.marked,
          })}
        >
          <progress
            className="meter w-10"
            max={summary.items.total || 1}
            value={summary.items.marked}
            aria-hidden="true"
          />
          <span data-count="">
            {fill(l.itemsMarked, { marked: summary.items.marked, total: summary.items.total })}
          </span>
        </span>
      ) : (
        <span className="hidden desk:block" />
      )}
      {summary.latest >= 0 ? (
        <span
          className="flex min-w-0 items-center gap-2 trio:contents"
          title={fill(l.latestVerdict, { revision: summary.revision })}
          data-verdict=""
        >
          <Mark token={summary.verdict} />
          <code
            className="min-w-0 truncate text-sm text-muted desk:hidden trio:block"
            title={summary.revision}
          >
            {shortRevision(summary.revision)}
          </code>
        </span>
      ) : (
        <span className="hidden desk:block" />
      )}
    </Link>
  );
}

// RecordChip names a record with the icon of its state, and the word of the
// state unless the record is recognized.
function RecordChip({ kind, state }: { kind: string; state: string }) {
  const l = useLabels();
  const look = lookOf(state);
  return (
    <span
      className={`inline-flex items-center gap-1 text-sm whitespace-nowrap desk:pr-3 ${inkClass[look.tone]}`}
      data-record={kind}
      data-record-state={state}
      data-tone={look.tone}
    >
      <Icon name={look.icon} />
      <span translate="no">{kind}</span>
      {/* A recognized record, the usual case, says so to a reader that does not see its icon. */}
      <span className={state === "recognized" ? "sr-only" : ""}>{recordWord(l, state)}</span>
    </span>
  );
}
