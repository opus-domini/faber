import { shortRevision } from "../../domain/facts";

export const overviewRow =
  "flex min-h-target items-center gap-3 px-4 py-2 text-sm text-ink hover:bg-hover";

// Revision shows the revision an evaluation names, its commit alone when it
// starts with one, with the whole of it on hover. In a row, where the room
// ends, it is cut at its end.
export function Revision({ revision, row = false }: { revision: string; row?: boolean }) {
  return (
    <code
      className={row ? "min-w-0 truncate" : undefined}
      title={revision}
      data-revision={revision}
    >
      {shortRevision(revision)}
    </code>
  );
}
