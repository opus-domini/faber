import { Link, useSearch } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { evidenceAt, evidenceSearch } from "../../navigation/search";
import { useSpec } from "../../spec/context";

// EntryLink leads to another entry of the log, which the filters could hide.
// It drops them and keeps the order of the list.
export function EntryLink({
  entry,
  id,
  className,
  children,
}: {
  entry: string;
  id: string;
  className: string;
  children: ReactNode;
}) {
  const { params } = useSpec();
  const order = useSearch({
    from: "/specs/$month/$day/evidence",
    select: (s) => evidenceSearch({ ...s }).order,
  });
  return (
    <Link
      to="/specs/$month/$day/evidence"
      params={params}
      search={evidenceAt({}, { entry, order })}
      id={id}
      className={className}
    >
      {children}
    </Link>
  );
}
