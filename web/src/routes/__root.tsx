import type { QueryClient } from "@tanstack/react-query";
import { useSuspenseQuery } from "@tanstack/react-query";
import {
  Outlet,
  createRootRouteWithContext,
  type ErrorComponentProps,
} from "@tanstack/react-router";
import { useEffect } from "react";
import { Failed, projectQuery, serveCommand } from "../api/queries";
import { ProjectContext } from "../api/project";
import { ReadAgain } from "../parts";
import { en, fill } from "../i18n/labels";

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
    <ProjectContext value={project}>
      <div className="min-h-dvh bg-page text-ink">
        <Outlet />
      </div>
    </ProjectContext>
  );
}

// Unread is the page when the project itself could not be read: there is no
// language to write in yet, so it is written in English. It reads again like
// any page whose first reading failed.
function Unread({ error }: ErrorComponentProps) {
  const text =
    error instanceof Failed && error.unreachable
      ? fill(en.unreachable, { command: serveCommand(location.port) })
      : fill(en.failed, { message: error instanceof Error ? error.message : String(error) });
  return (
    <main className="mx-auto flex max-w-3xl items-start gap-2 p-4">
      <p
        role="status"
        className="flex-1 rounded-control bg-danger-ground px-3 py-2 text-danger"
        data-notice=""
      >
        {text}
      </p>
      <ReadAgain label={en.readAgain} failed />
    </main>
  );
}
