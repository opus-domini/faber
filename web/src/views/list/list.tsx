import { useSuspenseQuery } from "@tanstack/react-query";
import { Link, useNavigate, useSearch } from "@tanstack/react-router";
import { useEffect } from "react";
import type { SpecRow } from "../../api.gen";
import { useProject } from "../../api/project";
import { specsQuery } from "../../api/queries";
import { Bar } from "../../app/bar";
import { ReadAgain } from "../../app/read-again";
import { FailureNotice } from "../../app/reading-failed";
import { Icon } from "../../components/icons";
import { page, subgridRow } from "../../components/layout";
import { Notice } from "../../components/notice";
import { fill, useLabels, useLanguage } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { formatTime } from "../../i18n/time";
import { useArrivalNotice } from "../../navigation/arrival";
import { useListMemory } from "../../navigation/list-memory";
import { useTitle } from "../../navigation/title";
import { SpecRowLink } from "./spec-row";

// matches tells whether a spec answers the filter, by its ID or its title.
function matches(spec: SpecRow, q: string | undefined): boolean {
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

export function Specs() {
  const l = useLabels();
  const language = useLanguage();
  const search = useSearch({ from: "/" });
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
              <li key={spec.id} className={subgridRow}>
                <SpecRowLink spec={spec} selected={spec.id === opened} />
              </li>
            ))}
          </ul>
        )}
      </main>
    </>
  );
}
