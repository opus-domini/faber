import { useRouter, useRouterState } from "@tanstack/react-router";
import { useEffect, useState } from "react";

interface Arrival {
  // The ID of a spec that the address named and the project does not have.
  missing?: string | undefined;
  // An address that named no view, and led to the nearest one.
  nowhere?: string | undefined;
}

// useArrivalNotice gives what an address that led elsewhere left in the state
// of the history: the spec it named, or the page. The notice stands while the
// page keeps its address and is gone once the page leaves it, even for a way
// back. The state is taken from the entry at once, so a reload of the page,
// which no longer names anything missing, shows none. Only the address a
// navigation ends at counts: one it passes through on its way, from one guard
// to the next, keeps the state for the next.
export function useArrivalNotice(): Arrival {
  const router = useRouter();
  const href = useRouterState({ select: (s) => s.resolvedLocation?.href });
  const missing = useRouterState({ select: (s) => s.resolvedLocation?.state.missing });
  const nowhere = useRouterState({ select: (s) => s.resolvedLocation?.state.nowhere });
  const [notice, setNotice] = useState<Arrival & { href?: string | undefined }>({
    missing,
    nowhere,
    href,
  });
  useEffect(() => {
    if (missing === undefined && nowhere === undefined) {
      setNotice((shown) => (shown.href === href ? shown : {}));
      return;
    }
    setNotice({ missing, nowhere, href });
    void router.navigate({
      to: ".",
      search: true,
      params: true,
      state: ({ missing: _missing, nowhere: _nowhere, ...rest }) => rest,
      replace: true,
      resetScroll: false,
    });
  }, [missing, nowhere, href, router]);
  return notice.href === href ? notice : {};
}
