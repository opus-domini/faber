import { queryOptions } from "@tanstack/react-query";
import type { Failure, Project } from "./api.gen";
import { labels } from "./labels";

// read fetches one answer of the API. A request that reaches no server says
// so and names the command that serves the interface. Any answer other than
// 200 gives the message the server wrote, or its status when it wrote none.
export async function read<T>(path: string): Promise<T> {
  let answer: Response;
  try {
    answer = await fetch(path, { headers: { Accept: "application/json" } });
  } catch {
    throw new Error(labels.unreachable);
  }
  if (!answer.ok) {
    const failure = (await answer.json().catch(() => null)) as Partial<Failure> | null;
    throw new Error(failure?.error || `${answer.status} ${answer.statusText}`.trim());
  }
  return (await answer.json()) as T;
}

export const projectQuery = queryOptions({
  queryKey: ["project"],
  queryFn: () => read<Project>("/api/project"),
});
