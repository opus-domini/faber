import type { QueryClient } from "@tanstack/react-query";
import { useSuspenseQuery } from "@tanstack/react-query";
import { Link, Outlet, createRootRouteWithContext } from "@tanstack/react-router";
import { projectQuery } from "../api";
import { labels } from "../labels";

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  loader: ({ context }) => context.queryClient.ensureQueryData(projectQuery),
  component: Frame,
});

function Frame() {
  const { data: project } = useSuspenseQuery(projectQuery);
  return (
    <div className="min-h-dvh bg-page text-ink">
      <header className="flex h-12 items-center gap-3 border-b border-line bg-panel px-4">
        <Link to="/" className="font-semibold">
          {labels.brand}
        </Link>
        <span className="text-sm text-grey-ink">{project.name}</span>
      </header>
      <Outlet />
    </div>
  );
}
