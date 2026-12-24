import type { ReactNode } from "react";
import { Icon, type IconName } from "../components/icons";
import type { RecordKind } from "../domain/facts";

// Part is one stop of a detail that reads as a thread: what the records named at
// its end hold of its subject. A line joins it to the next one, and gives its
// room to the text where the thread is narrow.
export function Part({
  icon,
  title,
  aside,
  subject,
  records,
  children,
  step,
}: {
  icon: IconName;
  title: string;
  aside?: ReactNode;
  // What all of the part is about. It takes the line under the title where the
  // thread is narrow.
  subject?: ReactNode;
  // The records it was read from, where the title does not tell.
  records?: RecordKind[];
  children: ReactNode;
  step: string;
}) {
  const id = `part-${step}`;
  return (
    <section
      aria-labelledby={id}
      className="group/part @lg:grid @lg:grid-cols-[1.75rem_minmax(0,1fr)] @lg:gap-x-3"
      data-step={step}
    >
      <span className="hidden flex-col items-center @lg:flex" aria-hidden="true">
        <span className="flex size-7 shrink-0 items-center justify-center rounded-full border border-line bg-sunk text-muted [&>svg]:size-3.5">
          <Icon name={icon} />
        </span>
        <span className="w-px flex-1 bg-line group-last/part:hidden" />
      </span>
      <div className="min-w-0 space-y-3 pb-6 group-last/part:pb-4">
        <div className="flex min-h-7 flex-wrap items-center gap-x-2.5">
          <h4 id={id} className="text-sm font-semibold">
            {title}
          </h4>
          {aside && <span className="text-sm text-muted">{aside}</span>}
          {subject && (
            <span className="order-last min-w-0 basis-full text-sm @lg:order-none @lg:flex-1 @lg:basis-0">
              {subject}
            </span>
          )}
          {records && (
            <code className="ml-auto text-xs text-muted" translate="no">
              {records.map((record) => `${record}.md`).join(" · ")}
            </code>
          )}
        </div>
        {children}
      </div>
    </section>
  );
}
