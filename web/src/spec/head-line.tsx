import { use, useLayoutEffect, useRef, type ReactNode } from "react";
import { BesideDetail } from "../components/list-choice";

// headText is a long part of that line. In a detail with no room for it, it takes
// a line of its own, below. On a desk the arrows need their room too.
export const headText =
  "order-last min-w-0 basis-full max-desk:@md:order-none max-desk:@md:basis-auto @lg:order-none @lg:basis-auto";

// HeadLine is the first line of a detail beside a list: its ID, what it is, its
// line in the record, and the arrows. Where it has the room, a long text breaks
// inside its own part and leaves the arrows where they are. Where the reader can hide
// the list, the line stays under the tabs in both layouts with the text passing
// under it, so its button and the arrows are at hand from anywhere in the text. A
// choice made without the list starts the next detail at its top and leaves the
// line where it is.
export function HeadLine({ id, children }: { id: string; children: ReactNode }) {
  const line = useRef<HTMLDivElement>(null);
  const beside = use(BesideDetail);
  const hidden = beside?.hidden ?? false;
  useLayoutEffect(() => {
    if (!hidden) return;
    const panel = line.current!.parentElement!;
    const top = panel.getBoundingClientRect().top + panel.clientTop;
    const moved = line.current!.getBoundingClientRect().top - top;
    if (moved > 0) window.scrollBy(0, -moved);
  }, [hidden, id]);
  return (
    <div
      ref={line}
      className={`flex flex-wrap items-center gap-x-3 gap-y-1 px-4 pt-3 pb-2 text-sm desk:min-h-12 desk:@lg:flex-nowrap [&>[data-pill]]:shrink-0 ${beside ? "under-tabs" : ""}`}
      data-head-line=""
    >
      {children}
    </div>
  );
}
