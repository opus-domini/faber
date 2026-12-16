import { createFileRoute } from "@tanstack/react-router";
import { traceSearch } from "../../../../navigation/search";
import { guard } from "../../../../spec/access";
import { Trace } from "../../../../views/trace/trace";

export const Route = createFileRoute("/specs/$month/$day/trace")({
  validateSearch: traceSearch,
  beforeLoad: ({ context, params }) => guard(context.queryClient, params, "trace"),
  component: Trace,
});
