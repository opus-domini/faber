import { shortRevision } from "../../domain/facts";
import { rangesOf } from "../../domain/story";
import { fill, useLabels } from "../../i18n/labels";

export const overviewRow =
  "flex min-h-target items-center gap-x-3 gap-y-1 px-4 py-2 text-sm text-ink hover:bg-hover";

// Revision shows the revision an evaluation names, its commit alone when it
// starts with one, with the whole of it on hover.
export function Revision({ revision }: { revision: string }) {
  return (
    <code className="break-words" title={revision} data-revision={revision} translate="no">
      {shortRevision(revision)}
    </code>
  );
}

// IDs writes a list of IDs with each run folded into its first and last.
export function IDs({ ids }: { ids: string[] }) {
  const l = useLabels();
  return (
    <span className="font-mono text-sm" translate="no">
      {rangesOf(ids)
        .map((range) => (range.first === range.last ? range.first : fill(l.idRange, { ...range })))
        .join(", ")}
    </span>
  );
}
