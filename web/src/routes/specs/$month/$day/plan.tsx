import { createFileRoute } from "@tanstack/react-router";
import { guard } from "../../../../frame";
import { planSearch } from "../../../../navigation/search";
import { Plan } from "../../../../views/plan";

export const Route = createFileRoute("/specs/$month/$day/plan")({
  validateSearch: planSearch,
  beforeLoad: ({ context, params }) => guard(context.queryClient, params, "plan"),
  component: Plan,
});
