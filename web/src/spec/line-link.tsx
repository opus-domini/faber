import { Link } from "@tanstack/react-router";
import type { RecordKind } from "../domain/facts";
import type { SpecParams } from "./context";

// LineLink leads to a line of a record in Read: the file and the line, or the
// line alone where the record goes without saying.
export function LineLink({
  params,
  record,
  line,
  bare = false,
  id,
  data,
}: {
  params: SpecParams;
  record: RecordKind;
  line: number;
  bare?: boolean;
  id?: string;
  data?: Record<`data-${string}`, string | number>;
}) {
  return (
    <Link
      to="/specs/$month/$day/read/$record"
      params={{ ...params, record }}
      search={{ line }}
      id={id}
      {...data}
      className="inline-flex min-h-target min-w-target shrink-0 items-center justify-end font-mono text-xs whitespace-nowrap text-accent hover:underline desk:min-h-0 desk:min-w-0"
      translate="no"
    >
      <span className="caps-middle">{bare ? `L${line}` : `${record}.md L${line}`}</span>
    </Link>
  );
}
