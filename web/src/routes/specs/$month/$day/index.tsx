import { createFileRoute } from "@tanstack/react-router";
import { guard } from "../../../../frame";
import { Overview } from "../../../../views/overview";

export const Route = createFileRoute("/specs/$month/$day/")({
  beforeLoad: ({ context, params }) => guard(context.queryClient, params, "overview"),
  component: Overview,
});
