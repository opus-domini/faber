import { createFileRoute } from "@tanstack/react-router";
import { readSearch } from "../../../../search";
import { Read } from "../../../../views/read/read";

export const Route = createFileRoute("/specs/$month/$day/read/$record")({
  validateSearch: readSearch,
  component: Read,
});
