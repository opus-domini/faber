import { createFileRoute } from "@tanstack/react-router";
import { guard } from "../../../../spec/access";
import { Overview } from "../../../../views/overview/overview";

export const Route = createFileRoute("/specs/$month/$day/")({
  // An address that named no view comes here first, and keeps its notice.
  beforeLoad: ({ context, params, location }) =>
    guard(context.queryClient, params, "overview", location.state.nowhere),
  component: Overview,
});
