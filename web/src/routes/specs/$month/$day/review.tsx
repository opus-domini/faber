import { createFileRoute } from "@tanstack/react-router";
import { reviewSearch } from "../../../../navigation/search";
import { guard } from "../../../../spec/access";
import { Review } from "../../../../views/review/review";

export const Route = createFileRoute("/specs/$month/$day/review")({
  validateSearch: reviewSearch,
  beforeLoad: ({ context, params }) => guard(context.queryClient, params, "review"),
  component: Review,
});
