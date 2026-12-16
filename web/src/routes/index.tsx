import { createFileRoute } from "@tanstack/react-router";
import { specsQuery } from "../api/queries";
import { ReadingFailed } from "../app/reading-failed";
import { Specs } from "../views/list/list";

interface ListSearch {
  q?: string;
}

export const Route = createFileRoute("/")({
  validateSearch: (search: Record<string, unknown>): ListSearch =>
    typeof search.q === "string" && search.q !== "" ? { q: search.q } : {},
  loader: ({ context }) => context.queryClient.ensureQueryData(specsQuery),
  component: Specs,
  errorComponent: ReadingFailed,
});
