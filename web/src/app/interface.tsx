import { QueryClient, QueryClientProvider, focusManager } from "@tanstack/react-query";
import {
  Navigate,
  RouterProvider,
  createRouter,
  useParams,
  useRouter,
  type RouterHistory,
} from "@tanstack/react-router";
import { useLayoutEffect, useState } from "react";
import { keepFocus } from "../navigation/focus";
import { ListChoiceProvider } from "../components/list-choice";
import { createNavigation, NavigationContext } from "../navigation/place";
import { ListMemory } from "../navigation/list-memory";
import { routeTree } from "../routeTree.gen";
import { RefreshProvider } from "./auto-refresh";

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
  return { queryClient, router, navigation: createNavigation() };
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
    // The reader chose in the list: the page stays where it is, and the way
    // back of a screen of its own on a phone is the Back of the history.
    fromList?: boolean;
  }
}

export function Interface({ app }: { app: App }) {
  useLayoutEffect(() => keepFocus(app.router, app.navigation), [app]);
  return (
    <QueryClientProvider client={app.queryClient}>
      <NavigationContext value={app.navigation}>
        <ListMemory>
          <RefreshProvider>
            <ListChoiceProvider>
              <RouterProvider router={app.router} />
            </ListChoiceProvider>
          </RefreshProvider>
        </ListMemory>
      </NavigationContext>
    </QueryClientProvider>
  );
}
