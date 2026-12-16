import { createFileRoute } from "@tanstack/react-router";
import { specsQuery } from "../api/queries";
import { ReadingFailed } from "../app/reading-failed";
import { listSearch } from "../navigation/search";
import { Specs } from "../views/list/list";

export const Route = createFileRoute("/")({
  validateSearch: listSearch,
  loader: ({ context }) => context.queryClient.ensureQueryData(specsQuery),
  component: Specs,
  errorComponent: ReadingFailed,
});
