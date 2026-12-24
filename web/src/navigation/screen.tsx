import { useLocation, useRouter } from "@tanstack/react-router";
import { use, useEffect, type ReactNode } from "react";
import { useNavigation } from "./place";
import { Icon } from "../components/icons";
import { OpenedByView } from "../components/layout";

// At 760 px and under, the detail of a list takes the place of the list: an
// item of the Plan, a criterion of the Trace, an entry of the Evidence, a
// finding of the Review. The way back leads to the list at the place the
// reader left it.

// BackRow is the way back and the place of the detail in its list. When the
// list led here, Back of the browser returns to it, with its place and its
// focus; an address opened as it is leads to the list instead.
export function BackRow({
  id,
  label,
  toList,
  place,
  around,
  children,
}: {
  id: string;
  label: string;
  toList: () => void;
  place?: { index: number; text: string } | undefined;
  // The way to the details beside this one, after its place. It takes the room
  // of the place on the narrowest phones.
  around?: ReactNode;
  children: ReactNode;
}) {
  const router = useRouter();
  const fromList = useLocation({ select: (location) => location.state.fromList });
  return (
    <div className="flex items-center gap-2 desk:hidden">
      <button
        type="button"
        onClick={() => (fromList ? router.history.back() : toList())}
        id={id}
        aria-label={label}
        className="flex min-h-target min-w-0 flex-1 items-center gap-1 rounded-control px-1 text-left font-semibold text-accent hover:bg-hover"
      >
        <Icon name="chevron-left" />
        {children}
      </button>
      {place && (
        <span
          className={`shrink-0 text-sm text-muted ${around ? "max-[22.4rem]:hidden" : ""}`}
          data-place={place.index}
        >
          {place.text}
        </span>
      )}
      {around}
    </div>
  );
}

// useScreen shows a detail that took the place of its list from its top, with
// the focus on the way back, each time the detail changes or the reader chooses
// the one the view had opened. The first drawing of a page moves nothing, and
// nor does a width where the list stays beside it. Back and Forward have a place
// and a focus of their own.
export function useScreen(back: string, detail: string) {
  const navigation = useNavigation();
  const openedByView = use(OpenedByView);
  useEffect(() => {
    if (!navigation.moved || navigation.traversed) return;
    const control = document.getElementById(back);
    if (control && control.getClientRects().length > 0) {
      window.scrollTo(0, 0);
      control.focus({ preventScroll: true });
    }
  }, [back, detail, openedByView, navigation]);
}
