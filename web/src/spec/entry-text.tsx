import type { Event } from "../api.gen";
import { Inline } from "../components/inline";
import { useSpec } from "./context";
import { entryContent } from "./nested";
import { RecordContent } from "./record-content";

// EntryText is what an entry of the execution says, whole and drawn as Read
// draws it, so that a table or a list in it is a table or a list.
export function EntryText({ entry }: { entry: Event }) {
  const { execution } = useSpec().data.records;
  const content = entryContent(execution.html).get(entry.id);
  return content ? (
    <RecordContent
      content={content}
      className="text-sm/record"
      data-written=""
      data-entry-text=""
    />
  ) : (
    <p
      className="max-w-measure text-sm/record break-words whitespace-pre-line"
      data-written=""
      data-entry-text=""
    >
      <Inline text={entry.text} />
    </p>
  );
}
