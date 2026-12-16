import { createFileRoute } from "@tanstack/react-router";
import { evidenceSearch } from "../../../../navigation/search";
import { guard } from "../../../../spec/access";
import { Evidence } from "../../../../views/evidence/evidence";

export const Route = createFileRoute("/specs/$month/$day/evidence")({
  validateSearch: evidenceSearch,
  beforeLoad: ({ context, params }) => guard(context.queryClient, params, "evidence"),
  component: Evidence,
});
