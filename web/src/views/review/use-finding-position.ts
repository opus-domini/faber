import { useLocation } from "@tanstack/react-router";
import { useEffect, useLayoutEffect, useRef, type MouseEvent } from "react";
import { isPlainClick, useNavigation } from "../../navigation/place";

// The room the start of an opened finding takes under its row: its heading and
// the first lines of its passage.
const findingStart = 160;

// A row opens its finding in place. Keep the clicked link at the same
// height when another finding above it closes.
export function useFindingPosition(finding: string | undefined) {
  const { revealLater } = useNavigation();
  const clicked = useRef<{ row: HTMLAnchorElement; top: number } | undefined>(undefined);
  const fromList = useLocation({ select: (location) => location.state.fromList });
  // A finding the address chose is brought to the top with the heading of its
  // group and the heads of the columns, when they fit with the row and the
  // start of the finding. Otherwise bring the row alone.
  useEffect(() => {
    if (!finding || fromList) {
      return;
    }
    return revealLater(() => {
      const row = document.getElementById(`review-finding-${finding}`);
      const group = row?.closest("[data-group]");
      if (!row || !group) {
        return row;
      }
      const room =
        window.innerHeight -
        (parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) || 0);
      const needs =
        row.getBoundingClientRect().bottom + findingStart - group.getBoundingClientRect().top;
      return needs <= room ? group : row;
    }, "start");
  }, [finding, fromList, revealLater]);
  useLayoutEffect(() => {
    const was = clicked.current;
    clicked.current = undefined;
    if (!was || was.row.getClientRects().length === 0) {
      return;
    }
    const { row, top } = was;
    window.scrollBy(0, row.getBoundingClientRect().top - top);
    // Then as much of the finding as the screen holds, the row kept in sight.
    const detail = row.closest("li")?.querySelector("[data-finding-detail]");
    if (detail) {
      const room = parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) || 0;
      const below = detail.getBoundingClientRect().bottom - window.innerHeight;
      const above = row.getBoundingClientRect().top - room;
      if (below > 0 && above > 0) {
        window.scrollBy(0, Math.min(below + 16, above));
      }
    }
  }, [finding]);

  return (event: MouseEvent<HTMLAnchorElement>) => {
    const row = event.currentTarget;
    clicked.current = isPlainClick(event)
      ? { row, top: row.getBoundingClientRect().top }
      : undefined;
  };
}
