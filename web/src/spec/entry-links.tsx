import { Link } from "@tanstack/react-router";
import type { Event } from "../api.gen";
import { locks } from "../domain/facts";
import { useSpec } from "./context";
import { DeclarationPill, Status } from "./marks";

// EntryLinks lists entries of the execution in one line each: the ID, the
// action, what the entry applies to and its line. Each leads to the entry in
// Evidence.
export function EntryLinks({ origin, entries }: { origin: string; entries: Event[] }) {
  const { data: spec, params } = useSpec();
  const locked = locks(spec).evidence;
  const row = "flex min-h-target flex-wrap items-center gap-x-3 px-3 py-1.5 text-sm desk:min-h-9";
  return (
    <ul className="divide-y divide-line rounded-control border border-line" data-entries={origin}>
      {entries.map((entry) => {
        const cells = (
          <>
            <DeclarationPill id={entry.id} size="sm" />
            <Status token={entry.action} ground={false} />
            <code
              className="caps-middle min-w-0 flex-1 text-xs break-words text-muted"
              translate="no"
            >
              {entry.group || entry.ids.join(", ")}
            </code>
            <code className="caps-middle text-xs text-muted" translate="no">
              L{entry.line}
            </code>
          </>
        );
        return (
          <li key={entry.id}>
            {locked ? (
              <span className={row}>{cells}</span>
            ) : (
              <Link
                to="/specs/$month/$day/evidence"
                params={params}
                search={{ entry: entry.id }}
                id={`entry-${origin}-${entry.id}`}
                className={`${row} text-ink hover:bg-hover`}
              >
                {cells}
              </Link>
            )}
          </li>
        );
      })}
    </ul>
  );
}
