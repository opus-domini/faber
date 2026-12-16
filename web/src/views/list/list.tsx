import { useSuspenseQuery } from "@tanstack/react-query";
import { Link, Navigate, useNavigate, useSearch } from "@tanstack/react-router";
import { useEffect, useMemo } from "react";
import { useProject } from "../../api/project";
import { specsQuery } from "../../api/queries";
import { Bar } from "../../app/bar";
import { ReadAgain } from "../../app/read-again";
import { FailureNotice } from "../../app/reading-failed";
import { Icon } from "../../components/icons";
import { page } from "../../components/layout";
import { Notice } from "../../components/notice";
import { fill, useLabels, useLanguage } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { formatTime } from "../../i18n/time";
import { useArrivalNotice } from "../../navigation/arrival";
import { useListMemory } from "../../navigation/list-memory";
import { useTitle } from "../../navigation/title";
import { listSearch, type ListSearch } from "../../navigation/search";
import { Filters } from "./filters";
import { SpecTable } from "./spec-table";
import { Pagination } from "./pagination";
import { useSpecTable } from "./use-spec-table";

export function Specs() {
  const l = useLabels();
  const language = useLanguage();
  const search = useSearch({ from: "/" });
  const navigate = useNavigate({ from: "/" });
  const project = useProject();
  // A reading that fails keeps the rows it read last, under its notice.
  const { data, error, dataUpdatedAt } = useSuspenseQuery(specsQuery);
  const { missing, nowhere } = useArrivalNotice();
  const { rememberSearch, opened } = useListMemory();
  useEffect(() => rememberSearch(search), [rememberSearch, search]);
  useTitle(l.specs, project.name);
  const table = useSpecTable(data.specs, search, language);
  const { page: current, pages, total, rows, desc, sort, size } = table;
  const filtered = Boolean(search.q || search.plan || search.month || search.review);
  const months = useMemo(() => {
    const all = new Set(data.specs.map((spec) => spec.id.slice(0, 7)));
    if (search.month) all.add(search.month);
    return Array.from(all).sort().reverse();
  }, [data.specs, search.month]);
  const dateFormat = useMemo(
    () =>
      new Intl.DateTimeFormat(language, {
        day: "numeric",
        month: language === "pt-BR" ? "2-digit" : "short",
        year: "numeric",
        timeZone: "UTC",
      }),
    [language],
  );
  const monthFormat = useMemo(
    () => new Intl.DateTimeFormat(language, { month: "long", year: "numeric", timeZone: "UTC" }),
    [language],
  );
  const change = (next: ListSearch) =>
    void navigate({
      search: next,
      resetScroll: next.page !== search.page || next.size !== search.size,
    });
  const cleared = listSearch({ sort: search.sort, dir: search.dir, size: search.size });
  if (current > pages)
    return <Navigate to="/" search={listSearch({ ...search, page: pages })} replace />;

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
      <main className={`${page} space-y-4 px-3 py-4 desk:space-y-4 desk:py-6`}>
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

        <div className="flex min-h-9 flex-wrap items-center gap-3">
          <h1
            id="view-title"
            tabIndex={-1}
            className="text-2xl font-semibold tracking-tight desk:text-page-title"
          >
            {l.specifications}
          </h1>
          <span
            className="rounded-control bg-muted-ground px-2 py-0.5 text-sm font-medium text-muted tabular-nums"
            aria-live="polite"
          >
            {filtered ? fill(l.shown, { n: total, total: data.specs.length }) : data.specs.length}
          </span>
          {filtered && total > 0 && (
            <Link
              to="/"
              search={cleared}
              replace
              className="ml-auto inline-flex min-h-9 items-center gap-1 text-sm text-accent hover:underline"
            >
              <Icon name="x" />
              {l.resetFilters}
            </Link>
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
        ) : (
          <>
            <Filters search={search} months={months} monthFormat={monthFormat} />
            <div className="rounded-panel border border-line bg-panel">
              {total === 0 ? (
                <div className="flex flex-col items-center gap-2 px-4 py-14" data-none="">
                  <p className="text-muted [overflow-wrap:anywhere]">
                    {search.q && !search.plan && !search.month && !search.review
                      ? fill(l.noMatch, { q: search.q })
                      : l.noFilterMatch}
                  </p>
                  <Link
                    to="/"
                    search={cleared}
                    replace
                    className="inline-flex min-h-target items-center font-medium text-accent hover:underline"
                    id="clear-filter"
                  >
                    {l.resetFilters}
                  </Link>
                </div>
              ) : (
                <>
                  <SpecTable
                    search={search}
                    rows={rows}
                    sort={sort}
                    desc={desc}
                    opened={opened}
                    dateFormat={dateFormat}
                    onChange={change}
                  />
                  <Pagination
                    search={search}
                    page={current}
                    size={size}
                    pages={pages}
                    total={total}
                    onChange={change}
                  />
                </>
              )}
            </div>
          </>
        )}
      </main>
    </>
  );
}
