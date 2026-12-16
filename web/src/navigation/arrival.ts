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
  const resolved = useRouterState({ select: (s) => s.resolvedLocation });
  const { missing, nowhere } = resolved?.state ?? {};
  const redirected = missing !== undefined || nowhere !== undefined;
  const [arrival, setArrival] = useState(redirected ? resolved : undefined);

  // A replacement keeps the history index. Two redirects can land at the same
  // address in different entries, and Back must leave the second notice behind.
  if (redirected && resolved !== arrival) {
    setArrival(resolved);
  } else if (
    arrival &&
    (arrival.href !== resolved?.href || arrival.state.__TSR_index !== resolved.state.__TSR_index)
  ) {
    setArrival(undefined);
  }

  useEffect(() => {
    if (!redirected) return;
    void router.navigate({
      to: ".",
      search: true,
      params: true,
      state: ({ missing: _missing, nowhere: _nowhere, ...rest }) => rest,
      replace: true,
      resetScroll: false,
    });
  }, [redirected, resolved, router]);
  return arrival?.state ?? {};
}
