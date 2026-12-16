import { QueryClient, QueryClientProvider, focusManager } from "@tanstack/react-query";
import { RouterProvider, createRouter, type RouterHistory } from "@tanstack/react-router";
import { keepFocus } from "./focus";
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
    ...(history ? { history } : {}),
  });
  listenForAttention();
  keepFocus(router);
  return { queryClient, router };
}

export type App = ReturnType<typeof createApp>;

declare module "@tanstack/react-router" {
  interface Register {
    router: App["router"];
  }
  interface HistoryState {
    // The ID of a spec that the address named and the project does not have.
    missing?: string;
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
