import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider, createRouter, type RouterHistory } from "@tanstack/react-router";
import { routeTree } from "./routeTree.gen";

// createApp makes the router and the client of the queries of one page. A test
// passes a history of its own.
export function createApp(history?: RouterHistory) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createRouter({
    routeTree,
    context: { queryClient },
    scrollRestoration: true,
    ...(history ? { history } : {}),
  });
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
  }
}

export function Interface({ app }: { app: App }) {
  return (
    <QueryClientProvider client={app.queryClient}>
      <RouterProvider router={app.router} />
    </QueryClientProvider>
  );
}
