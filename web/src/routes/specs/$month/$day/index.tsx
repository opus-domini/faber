import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { specQuery } from "../../../../api";

export const Route = createFileRoute("/specs/$month/$day/")({
  component: Overview,
});

function Overview() {
  const { month, day } = Route.useParams();
  const { data: spec } = useSuspenseQuery(specQuery(`${month}/${day}`));
  return (
    <main className="mx-auto max-w-5xl p-3 desk:p-4">
      <h1 id="view-title" tabIndex={-1} className="text-xl font-semibold">
        {spec.title}
      </h1>
    </main>
  );
}
