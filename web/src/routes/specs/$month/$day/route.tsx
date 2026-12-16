import { useSuspenseQuery } from "@tanstack/react-query";
import { Outlet, createFileRoute, redirect } from "@tanstack/react-router";
import { Failed, specQuery } from "../../../../api";
import { Bar } from "../../../../parts";

export const Route = createFileRoute("/specs/$month/$day")({
  loader: async ({ context, params }) => {
    const id = `${params.month}/${params.day}`;
    try {
      await context.queryClient.ensureQueryData(specQuery(id));
    } catch (error) {
      // Only the first reading of an address that names no spec leads to the list.
      if (error instanceof Failed && error.status === 404) {
        throw redirect({ to: "/", replace: true, state: { missing: id } });
      }
      throw error;
    }
  },
  component: Frame,
});

function Frame() {
  const { month, day } = Route.useParams();
  const { data: spec } = useSuspenseQuery(specQuery(`${month}/${day}`));
  return (
    <>
      <Bar>
        <code className="text-sm text-grey-ink">{spec.id}</code>
      </Bar>
      <Outlet />
    </>
  );
}
