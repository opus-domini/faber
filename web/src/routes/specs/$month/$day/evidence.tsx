import { createFileRoute } from "@tanstack/react-router";
import { guard } from "../../../../frame";
import { evidenceSearch } from "../../../../navigation/search";
import { Evidence } from "../../../../views/evidence";

export const Route = createFileRoute("/specs/$month/$day/evidence")({
  validateSearch: evidenceSearch,
  beforeLoad: ({ context, params }) => guard(context.queryClient, params, "evidence"),
  component: Evidence,
});
