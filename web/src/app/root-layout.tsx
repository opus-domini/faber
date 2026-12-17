import { useSuspenseQuery } from "@tanstack/react-query";
import { Outlet, type ErrorComponentProps } from "@tanstack/react-router";
import { useEffect } from "react";
import { ProjectContext } from "../api/project";
import { Failed, projectQuery, serveCommand } from "../api/queries";
import { en, fill } from "../i18n/labels";
import { useRefreshInterval } from "./auto-refresh";
import { ReadAgain } from "./read-again";

export function RootLayout() {
  const refetchInterval = useRefreshInterval();
  const { data: project, error } = useSuspenseQuery({ ...projectQuery, refetchInterval });
  useEffect(() => {
    document.documentElement.lang = project.language;
  }, [project.language]);
  return (
    <ProjectContext value={error ? { ...project, branch: "", detached: "" } : project}>
      <div className="min-h-dvh bg-page text-ink">
        <Outlet />
      </div>
    </ProjectContext>
  );
}

// ProjectFailure is the page when the project itself could not be read: there is no
// language to write in yet, so it is written in English. It reads again like
// any page whose first reading failed.
export function ProjectFailure({ error }: ErrorComponentProps) {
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
