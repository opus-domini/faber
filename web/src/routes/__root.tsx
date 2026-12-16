import type { QueryClient } from "@tanstack/react-query";
import { createRootRouteWithContext } from "@tanstack/react-router";
import { projectQuery } from "../api/queries";
import { ProjectFailure, RootLayout } from "../app/root-layout";

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  loader: ({ context }) => context.queryClient.ensureQueryData(projectQuery),
  component: RootLayout,
  errorComponent: ProjectFailure,
});
