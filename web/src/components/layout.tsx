import { createContext, useLayoutEffect, useRef, type ReactNode, type Ref } from "react";
import { BesideDetail, useListChoice, type ListChoice } from "./list-choice";

// page is the frame of a page on a desk. The bar and the content of the list
// and of a spec share one width and one gutter, so the brand and the controls
// stand in the same place on every page.
export const page = "mx-auto w-full max-w-page desk:px-8";

// pinned is a column that stays under the tabs while the page scrolls, and
// scrolls on its own when it is taller than the room there, its heads at its
// top. The room ends where the page leaves its margin under the views, so at
// the end of the page the column never slides under the tabs.
export const pinned = "pinned desk:sticky desk:top-content desk:max-h-column desk:overflow-y-auto";

// OpenedByView tells a detail whether the view opened it or the reader chose it.
export const OpenedByView = createContext(false);

const topOf = (element: Element) => element.getBoundingClientRect().top;

// aboveTabs tells whether an element starts above the place under the tabs.
function aboveTabs(element: Element): boolean {
  const { scrollPaddingTop } = getComputedStyle(document.documentElement);
  return topOf(element) < parseFloat(scrollPaddingTop) - 1;
}

// The parts that hold the text of a detail. A label beside its text is as tall as
// that text, so it is not one of them.
const parts = "h3, h4, h5, p, li, dd, pre, tr, [data-written]";

// Reading is the part of a detail at the top of what the reader sees, and the
// share of it that has gone by.
interface Reading {
  part: Element;
  share: number;
}

// underLine is where the text of a detail starts under its fixed line.
const underLine = (column: HTMLElement) =>
  column.querySelector(".under-tabs")!.getBoundingClientRect().bottom + 4;

// readingIn gives what is being read in a detail, or nothing at its start.
function readingIn(column: HTMLElement, hidden: boolean): Reading | undefined {
  if (hidden ? !aboveTabs(column) : column.scrollTop === 0) return undefined;
  const start = underLine(column);
  const part = [...column.querySelectorAll(parts)].find(
    (candidate) =>
      !candidate.querySelector(parts) &&
      candidate.checkVisibility() &&
      // One pixel more, for what ends right before the part that was brought there.
      candidate.getBoundingClientRect().bottom > start + 1,
  );
  if (!part) return undefined;
  const { top, height } = part.getBoundingClientRect();
  return { part, share: Math.max(0, (start - top) / height) };
}

// awayFrom gives how far what was being read stands from the start of the text.
function awayFrom(column: HTMLElement, { part, share }: Reading): number {
  const { top, height } = part.getBoundingClientRect();
  return top + share * height - underLine(column);
}

// useReading gives the column of a detail and what the button that hides its list
// does. Each choice starts at its top. After a press of the button the reader goes
// on from the same part of the text. A window that grows past the width where the
// list can be hidden, or gets narrower than that, starts the detail at its top.
function useReading(choice: string | number | undefined, list: ListChoice | undefined) {
  const column = useRef<HTMLDivElement>(null);
  const reading = useRef<Reading>(undefined);
  const hidden = list?.hidden ?? false;
  useLayoutEffect(() => {
    if (column.current) {
      column.current.scrollTop = 0;
    }
  }, [choice]);
  useLayoutEffect(() => {
    const detail = column.current;
    const before = reading.current;
    reading.current = undefined;
    if (!detail) return;
    if (!hidden) {
      // A column that scrolls again has the place it had before.
      detail.scrollTop = 0;
      if (before) detail.scrollTop = awayFrom(detail, before);
    } else if (before) {
      detail.scrollIntoView();
      window.scrollBy(0, Math.max(0, awayFrom(detail, before)));
    }
  }, [hidden]);
  const beside = list && {
    ...list,
    toggle() {
      reading.current = readingIn(column.current!, list.hidden);
      list.toggle();
    },
  };
  return { column, beside };
}

// DetailColumn holds the detail beside a list on a desk: it stays under the
// tabs and scrolls on its own. A detail that the view opened by default shows on
// a desk alone, for at 760 px and under the list stands alone until the reader
// chooses. Without its list it takes the whole width and scrolls with the page.
// Where the reader can hide the list, the detail is as tall as the screen in both
// layouts, so the page is never too short to keep the button where it was pressed.
function DetailColumn({
  ref,
  implicit,
  together,
  hidden,
  children,
}: {
  ref: Ref<HTMLDivElement>;
  implicit: boolean;
  together: boolean;
  // Whether its list is hidden, or nothing where the reader cannot hide it.
  hidden: boolean | undefined;
  children: ReactNode;
}) {
  return (
    <div
      ref={ref}
      className={`min-w-0 ${hidden === undefined ? "" : "min-h-column"} ${hidden ? "col-span-2" : together ? "" : pinned} ${implicit && !together ? "hidden desk:block" : ""}`}
      data-detail-column=""
    >
      <OpenedByView value={implicit}>{children}</OpenedByView>
    </div>
  );
}

// rowText is the text of a record in a row of a list: up to three lines,
// whole, and never cut sideways. The detail of the row shows all of it.
export const rowText = "line-clamp-3 break-words";

// The address can choose a detail explicitly. An implicit choice opens beside
// a list on desktop, while a phone keeps the list until the reader chooses.
export function ListDetail({
  choice,
  implicit,
  detail,
  wide = true,
  together = false,
  stays = false,
  children,
}: {
  choice: string | number | undefined;
  implicit: boolean;
  detail: ReactNode;
  // Whether the list takes the room of the detail when there is none. A list
  // whose head holds a choice keeps its width, so the choice does not move.
  wide?: boolean;
  // Whether there is one thing to choose, which stands where the list would. Its
  // two parts then show at every width, and the long one leads the page.
  together?: boolean;
  // Whether the list is content of the view too, which the reader cannot hide.
  stays?: boolean;
  children: ReactNode;
}) {
  const offered = useListChoice();
  const alone = choice === undefined || together || stays;
  const { column, beside } = useReading(choice, alone ? undefined : offered);
  const hidden = beside?.hidden;
  return (
    <BesideDetail value={beside}>
      <div
        className={`min-w-0 space-y-3 ${choice === undefined && wide ? "desk:col-span-2" : ""} ${together ? pinned : ""} ${hidden ? "hidden" : implicit || together ? "" : "hidden desk:block"}`}
        data-list-column={hidden ? "hidden" : ""}
      >
        {children}
      </div>
      {choice !== undefined && (
        <DetailColumn ref={column} implicit={implicit} together={together} hidden={hidden}>
          {detail}
        </DetailColumn>
      )}
    </BesideDetail>
  );
}

export const selectableRow =
  "flex min-h-target items-start gap-2.5 rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover";

// Each spec view exposes the same focus destination to keyboard navigation.
export function View({ title, children }: { title: string; children: ReactNode }) {
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {title}
      </h2>
      {children}
    </main>
  );
}
