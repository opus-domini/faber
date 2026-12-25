import { createContext, use, useState, useSyncExternalStore, type ReactNode } from "react";

const key = "faber.list";

// Between the breakpoints `desk` and `trio`, the detail beside a list is
// narrower than its text would be. From there up the text has its whole measure
// already, and at 760 px and under the detail is a screen of its own.
const tight = "(761px <= width < 1160px)";

function savedHidden() {
  try {
    return localStorage.getItem(key) === "hidden";
  } catch {
    return false;
  }
}

function watchWidth(changed: () => void) {
  const width = window.matchMedia(tight);
  width.addEventListener("change", changed);
  return () => width.removeEventListener("change", changed);
}

export interface ListChoice {
  hidden: boolean;
  toggle: () => void;
}

const Choice = createContext<ListChoice | undefined>(undefined);

// ListChoiceProvider keeps whether the reader hides the list beside a detail.
// The choice serves every view with such a list and the next visits, and the
// address says nothing of it: a link shows a record, not how someone reads it.
export function ListChoiceProvider({ children }: { children: ReactNode }) {
  const [hidden, setHidden] = useState(savedHidden);
  const offered = useSyncExternalStore(watchWidth, () => window.matchMedia(tight).matches);
  function toggle() {
    setHidden(!hidden);
    try {
      localStorage.setItem(key, hidden ? "shown" : "hidden");
    } catch {
      // This page keeps the choice until it closes.
    }
  }
  return <Choice value={offered ? { hidden, toggle } : undefined}>{children}</Choice>;
}

// useListChoice gives the choice, or nothing at a width that does not offer it.
export const useListChoice = () => use(Choice);

// BesideDetail tells a list and its detail whether the reader can hide the
// list, and does. A list with no detail beside it always shows.
export const BesideDetail = createContext<ListChoice | undefined>(undefined);
