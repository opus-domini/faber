import { useMemo, useRef } from "react";
import type { Document, Fragment } from "../api.gen";
import { Diagrams } from "./diagrams";
import type { Nested } from "./nested";

// The only HTML insertion point. internal/ui renders inert record markup.
// Pass a record, a passage or details extracted from that markup. User text
// and source lines are rendered as React text nodes elsewhere.
export function RecordContent({
  content,
  className = "",
  ...data
}: {
  content: Pick<Document | Fragment | Nested, "html">;
  className?: string;
  [name: `data-${string}`]: string;
}) {
  const body = useRef<HTMLDivElement>(null);
  // Preserve the diagram mounts when a refresh returns the same markup.
  const markup = useMemo(() => ({ __html: content.html }), [content.html]);
  return (
    <>
      <div
        ref={body}
        className={`record ${className}`}
        {...data}
        dangerouslySetInnerHTML={markup}
      />
      {content.html.includes("language-") && <Diagrams body={body} html={content.html} />}
    </>
  );
}

export function ItemContent({
  details,
  className = "",
}: {
  details: Nested | undefined;
  className?: string;
}) {
  return details ? (
    <RecordContent content={details} className={`text-sm ${className}`} data-nested="" />
  ) : null;
}
