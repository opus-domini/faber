import type { QueryClient } from "@tanstack/react-query";
import { useSuspenseQuery } from "@tanstack/react-query";
import {
  Outlet,
  createRootRouteWithContext,
  type ErrorComponentProps,
} from "@tanstack/react-router";
import { useEffect } from "react";
import { Failed, projectQuery, serveCommand } from "../api";
import { en, fill } from "../labels";

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  loader: ({ context }) => context.queryClient.ensureQueryData(projectQuery),
  component: Root,
  errorComponent: Unread,
});

function Root() {
  const { data: project } = useSuspenseQuery(projectQuery);
  useEffect(() => {
    document.documentElement.lang = project.language;
  }, [project.language]);
  return (
    <div className="min-h-dvh bg-page text-ink">
      <Outlet />
    </div>
  );
}

// Unread is the page when the project itself could not be read: there is no
// language to write in yet, so it is written in English.
function Unread({ error }: ErrorComponentProps) {
  const text =
    error instanceof Failed && error.unreachable
      ? fill(en.unreachable, { command: serveCommand(location.port) })
      : fill(en.failed, { message: error instanceof Error ? error.message : String(error) });
  return (
    <main className="mx-auto max-w-3xl p-4">
      <p role="status" className="rounded-md bg-red-ground px-3 py-2 text-red-ink" data-notice="">
        {text}
      </p>
    </main>
  );
}
