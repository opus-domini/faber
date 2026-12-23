import type { ReactNode } from "react";
import { Inline } from "./inline";

// Panel is one part of a view: a heading, what it is about as the record
// writes it, what it says aside, and its body. What it says aside goes under a
// heading that does not fit beside it whole, and what the panel is about is cut
// instead, whole on hover.
export function Panel({
  title,
  subject,
  aside,
  children,
  id,
  head = "flex",
  frame = "overflow-clip rounded-panel border border-line bg-panel",
}: {
  title: ReactNode;
  subject?: string | undefined;
  aside?: ReactNode;
  children: ReactNode;
  id?: string;
  // The display of the head, for a panel whose head another part repeats at
  // some widths.
  head?: string;
  // The frame of the panel, for a panel that gives way to a screen of its own
  // at some widths.
  frame?: string;
}) {
  return (
    <section className={frame} aria-labelledby={id} data-panel={id}>
      <div
        className={`${head} min-h-target flex-wrap items-center justify-between gap-x-3 gap-y-1 border-b border-line bg-panel px-4 py-2`}
        data-head=""
      >
        <h3
          id={id}
          className={`flex min-w-0 items-baseline gap-2 ${subject ? "flex-[1_1_0%]" : "flex-auto"}`}
        >
          <span
            className={`${subject ? "shrink-0" : "min-w-0 break-words"} caps-middle text-xs font-semibold tracking-wider text-muted uppercase`}
          >
            {title}
          </span>
          {subject && (
            <span
              className="min-w-0 truncate text-sm font-medium"
              title={subject.replaceAll("`", "")}
              data-written=""
            >
              <Inline text={subject} />
            </span>
          )}
        </h3>
        {aside && (
          <span
            className={`shrink-0 text-xs text-muted ${typeof aside === "object" ? "" : "caps-middle"}`}
          >
            {aside}
          </span>
        )}
      </div>
      {children}
    </section>
  );
}

// Heading names a part of the body of a panel, with what it holds beside it.
export function Heading({ id, title, aside }: { id?: string; title: string; aside?: ReactNode }) {
  return (
    <div className="flex items-baseline gap-2">
      <h4 id={id} className="text-sm font-semibold">
        {title}
      </h4>
      {aside !== undefined && <span className="text-sm text-muted">{aside}</span>}
    </div>
  );
}
