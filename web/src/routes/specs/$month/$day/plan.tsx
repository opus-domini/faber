import { createFileRoute } from "@tanstack/react-router";
import { planSearch } from "../../../../navigation/search";
import { guard } from "../../../../spec/access";
import { Plan } from "../../../../views/plan/plan";

export const Route = createFileRoute("/specs/$month/$day/plan")({
  validateSearch: planSearch,
  beforeLoad: ({ context, params }) => guard(context.queryClient, params, "plan"),
  component: Plan,
});
