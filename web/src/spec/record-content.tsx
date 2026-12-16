import type { Document, Fragment } from "../api.gen";
import type { Nested } from "./nested";

// The only HTML insertion point. internal/ui renders inert record markup.
// Pass a record, a passage or lists extracted from that markup. User text
// and source lines are rendered as React text nodes elsewhere.
export function RecordContent({
  content,
  className = "",
  ...data
}: {
  content: Document | Fragment | Nested;
  className?: string;
  [name: `data-${string}`]: string;
}) {
  return (
    <div
      className={`record ${className}`}
      {...data}
      dangerouslySetInnerHTML={{ __html: content.html }}
    />
  );
}

export function Lists({
  lists,
  className = "",
}: {
  lists: Nested | undefined;
  className?: string;
}) {
  return lists ? (
    <RecordContent content={lists} className={`text-sm ${className}`} data-nested="" />
  ) : null;
}
