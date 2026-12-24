import { createContext, useLayoutEffect, useRef, type ReactNode } from "react";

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

// DetailColumn holds the detail beside a list on a desk: it stays under the
// tabs, scrolls on its own, and starts each choice at its top. A detail that
// the view opened by default shows on a desk alone, for at 760 px and under
// the list stands alone until the reader chooses.
function DetailColumn({
  choice,
  implicit,
  together,
  children,
}: {
  choice: string;
  implicit: boolean;
  together: boolean;
  children: ReactNode;
}) {
  const column = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    if (column.current) {
      column.current.scrollTop = 0;
    }
  }, [choice]);
  return (
    <div
      ref={column}
      className={`min-w-0 ${together ? "" : pinned} ${implicit && !together ? "hidden desk:block" : ""}`}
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
  children: ReactNode;
}) {
  return (
    <>
      <div
        className={`min-w-0 space-y-3 ${choice === undefined && wide ? "desk:col-span-2" : ""} ${together ? pinned : ""} ${implicit || together ? "" : "hidden desk:block"}`}
        data-list-column=""
      >
        {children}
      </div>
      {choice !== undefined && (
        <DetailColumn choice={String(choice)} implicit={implicit} together={together}>
          {detail}
        </DetailColumn>
      )}
    </>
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
