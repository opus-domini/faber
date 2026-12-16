import { queryOptions } from "@tanstack/react-query";
import type { Failure, Project, Spec, SpecList } from "../api.gen";

// Failed is a reading that gave no answer. Unreachable means that no server
// answered; otherwise the server answered with status and wrote message.
export class Failed extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly unreachable: boolean,
  ) {
    super(message);
    this.name = "Failed";
  }
}

// serveCommand is the command that serves this page again: faber ui listens
// on 3100 unless --port names another port, and a page reads again only from
// the port it came from.
export function serveCommand(port: string): string {
  const listening = port || "80";
  return listening === "3100" ? "faber ui" : `faber ui --port ${listening}`;
}

// read fetches one answer of the API. Any answer other than 200 gives the
// message the server wrote, or its status when it wrote none.
export async function read<T>(path: string): Promise<T> {
  let answer: Response;
  try {
    answer = await fetch(path, { headers: { Accept: "application/json" } });
  } catch {
    throw new Failed("no answer", 0, true);
  }
  if (!answer.ok) {
    const failure = (await answer.json().catch(() => null)) as Partial<Failure> | null;
    throw new Failed(
      failure?.error || `${answer.status} ${answer.statusText}`.trim(),
      answer.status,
      false,
    );
  }
  return (await answer.json()) as T;
}

export const projectQuery = queryOptions({
  queryKey: ["project"],
  queryFn: () => read<Project>("/api/project"),
});

export const specsQuery = queryOptions({
  queryKey: ["specs"],
  queryFn: () => read<SpecList>("/api/specs"),
});

// specQuery reads one spec by its ID, YYYY-MM/DD-slug.
export function specQuery(id: string) {
  return queryOptions({
    queryKey: ["spec", id],
    queryFn: () => read<Spec>(`/api/specs/${id}`),
  });
}
