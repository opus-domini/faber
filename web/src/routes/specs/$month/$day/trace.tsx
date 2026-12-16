import { createFileRoute } from "@tanstack/react-router";
import { guard } from "../../../../frame";
import { traceSearch } from "../../../../navigation/search";
import { Trace } from "../../../../views/trace";

export const Route = createFileRoute("/specs/$month/$day/trace")({
  validateSearch: traceSearch,
  beforeLoad: ({ context, params }) => guard(context.queryClient, params, "trace"),
  component: Trace,
});
