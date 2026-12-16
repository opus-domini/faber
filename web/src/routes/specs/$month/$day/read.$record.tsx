import { createFileRoute } from "@tanstack/react-router";
import { readSearch } from "../../../../navigation/search";
import { Read } from "../../../../views/read/read";

export const Route = createFileRoute("/specs/$month/$day/read/$record")({
  validateSearch: readSearch,
  component: Read,
});
