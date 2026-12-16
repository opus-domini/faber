import { Link } from "@tanstack/react-router";
import { Icon } from "../../components/icons";
import { fill, useLabels } from "../../i18n/labels";
import { listSearch, pageSizes, type ListSearch } from "../../navigation/search";

// Keep both ends and a moving window around the current page.
function pageNumbers(page: number, pages: number) {
  const start = Math.max(1, Math.min(page - 1, pages - 3));
  const end = Math.min(pages, Math.max(page + 1, 4));
  const numbers = [1];
  for (let i = start; i <= end; i++) if (i > 1 && i < pages) numbers.push(i);
  if (pages > 1) numbers.push(pages);
  return numbers;
}

export function Pagination({
  search,
  page,
  size,
  pages,
  total,
  onChange,
}: {
  search: ListSearch;
  page: number;
  size: number;
  pages: number;
  total: number;
  onChange: (search: ListSearch) => void;
}) {
  const l = useLabels();
  const at = (n: number) => listSearch({ ...search, page: n });
  const numbers = pageNumbers(page, pages);
  const control =
    "flex size-target items-center justify-center rounded-control text-sm enabled:hover:bg-hover disabled:text-muted disabled:opacity-50 desk:size-8";
  return (
    <footer className="flex flex-wrap items-center justify-between gap-2 border-t border-line px-3 py-2.5 text-sm text-muted desk:px-5">
      <span role="status" aria-live="polite" className="tabular-nums">
        {fill(l.pageRange, {
          first: (page - 1) * size + 1,
          last: Math.min(total, page * size),
          total,
        })}
      </span>
      <div className="contents items-center gap-6 desk:flex">
        <label className="flex items-center gap-2">
          {l.rowsPerPage}
          <select
            id="page-size"
            value={size}
            onChange={(event) =>
              onChange(listSearch({ ...search, page: 1, size: event.currentTarget.value }))
            }
            className="min-h-target cursor-pointer rounded-control border border-line bg-panel px-2 text-ink desk:min-h-8"
          >
            {pageSizes.map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </select>
        </label>
        <nav
          aria-label={l.specPages}
          className="flex w-full items-center justify-center gap-0.5 desk:w-auto"
        >
          <button
            className={control}
            aria-label={l.previousPage}
            disabled={page <= 1}
            onClick={() => onChange(at(page - 1))}
          >
            <Icon name="chevron-left" />
          </button>
          <select
            aria-label={l.goToPage}
            value={page}
            disabled={pages === 1}
            className="min-h-target rounded-control border border-line bg-panel px-2 text-ink desk:hidden"
            onChange={(event) => onChange(at(Number(event.currentTarget.value)))}
          >
            {Array.from({ length: pages }, (_, i) => (
              <option key={i} value={i + 1}>
                {fill(l.pageOf, { n: i + 1, total: pages })}
              </option>
            ))}
          </select>
          {numbers.map((n, i) => (
            <span key={n} className="hidden desk:contents">
              {n > (numbers[i - 1] ?? 0) + 1 && (
                <span className="px-1" aria-hidden="true" translate="no">
                  …
                </span>
              )}
              <Link
                to="/"
                search={at(n)}
                activeOptions={{ exact: true }}
                aria-label={fill(l.pageNumber, { n })}
                aria-current={n === page ? "page" : undefined}
                className={`${control} font-medium ${n === page ? "bg-selected text-accent" : "text-muted hover:bg-hover"}`}
              >
                {n}
              </Link>
            </span>
          ))}
          <button
            className={control}
            aria-label={l.nextPage}
            disabled={page >= pages}
            onClick={() => onChange(at(page + 1))}
          >
            <Icon name="chevron-right" />
          </button>
        </nav>
      </div>
    </footer>
  );
}
