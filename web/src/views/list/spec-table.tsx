import type { SpecRow } from "../../api.gen";
import { Icon } from "../../components/icons";
import { useLabels } from "../../i18n/labels";
import { listSearch, specColumns, type ListSearch, type SpecColumn } from "../../navigation/search";
import { columnLabels } from "./filters";
import { SpecificationRow } from "./spec-row";

export function SpecTable({
  rows,
  sort,
  desc,
  search,
  opened,
  dateFormat,
  onChange,
}: {
  rows: { original: SpecRow }[];
  sort: SpecColumn;
  desc: boolean;
  search: ListSearch;
  opened: string | undefined;
  dateFormat: Intl.DateTimeFormat;
  onChange: (search: ListSearch) => void;
}) {
  const l = useLabels();
  return (
    <table aria-label={l.specifications} className="spec-table w-full text-left text-sm">
      <thead className="bg-sunk text-muted">
        <tr>
          {specColumns.map((column) => {
            const active = sort === column;
            return (
              <th
                key={column}
                scope="col"
                aria-sort={active ? (desc ? "descending" : "ascending") : undefined}
              >
                <button
                  type="button"
                  id={`sort-${column}`}
                  className={`flex min-h-target items-center gap-1.5 text-left text-sm font-semibold hover:text-ink ${active ? "text-accent" : ""}`}
                  onClick={() =>
                    onChange(
                      listSearch({
                        ...search,
                        sort: column,
                        dir: active ? (desc ? "asc" : "desc") : undefined,
                        page: 1,
                      }),
                    )
                  }
                >
                  <span className="caps-middle">{l[columnLabels[column]]}</span>
                  <Icon name={active ? (desc ? "arrow-down" : "arrow-up") : "arrow-up-down"} />
                </button>
              </th>
            );
          })}
          <th scope="col">
            <span className="sr-only">{l.records}</span>
          </th>
        </tr>
      </thead>
      <tbody>
        {rows.map(({ original: spec }) => (
          <SpecificationRow
            key={spec.id}
            spec={spec}
            selected={opened === spec.id}
            dateFormat={dateFormat}
          />
        ))}
      </tbody>
    </table>
  );
}
