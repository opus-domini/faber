import { QueryClient, QueryClientProvider, focusManager } from "@tanstack/react-query";
import {
  Navigate,
  RouterProvider,
  createRouter,
  useParams,
  useRouter,
  type RouterHistory,
} from "@tanstack/react-router";
import { useState } from "react";
import { keepFocus } from "./focus";
import { followHistory } from "./place";
import { routeTree } from "./routeTree.gen";

// The page reads again when the window gets the attention of the reader back.
// Query listens to visibilitychange alone, and a window behind a terminal
// stays visible, so the focus of the window counts too.
function listenForAttention() {
  focusManager.setEventListener((attend) => {
    const listener = () => attend();
    window.addEventListener("focus", listener);
    document.addEventListener("visibilitychange", listener);
    return () => {
      window.removeEventListener("focus", listener);
      document.removeEventListener("visibilitychange", listener);
    };
  });
}

// createApp makes the router and the client of the queries of one page. A test
// passes a history of its own. A reading that fails is not tried again: its
// notice comes at once.
export function createApp(history?: RouterHistory) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({
    routeTree,
    context: { queryClient },
    scrollRestoration: true,
    defaultNotFoundComponent: Nowhere,
    ...(history ? { history } : {}),
  });
  listenForAttention();
  keepFocus(router);
  followHistory(router);
  return { queryClient, router };
}

// Nowhere answers an address that names no view: it opens the nearest one, the
// Overview of the spec the address names or else the list, whose notice names
// the address.
function Nowhere() {
  // Navigate leaves for the view on every render: the address is the one asked.
  const [nowhere] = useState(useRouter().state.location.pathname);
  const { month, day } = useParams({ strict: false });
  return month && day ? (
    <Navigate to="/specs/$month/$day" params={{ month, day }} state={{ nowhere }} replace />
  ) : (
    <Navigate to="/" state={{ nowhere }} replace />
  );
}

export type App = ReturnType<typeof createApp>;

declare module "@tanstack/react-router" {
  interface Register {
    router: App["router"];
  }
  interface HistoryState {
    // The ID of a spec that the address named and the project does not have.
    missing?: string;
    // An address that named no view, and led to the nearest one.
    nowhere?: string;
    // The screen of an item on a phone was opened from the list, so its way
    // back is the Back of the history.
    fromList?: boolean;
  }
}

export function Interface({ app }: { app: App }) {
  return (
    <QueryClientProvider client={app.queryClient}>
      <RouterProvider router={app.router} />
    </QueryClientProvider>
  );
}
