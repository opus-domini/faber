import { createFileRoute, redirect } from "@tanstack/react-router";
import { Failed, specQuery } from "../../../../api/queries";
import { ReadingFailed } from "../../../../app/reading-failed";
import { idOf } from "../../../../spec/context";
import { SpecFrame } from "../../../../spec/frame";

export const Route = createFileRoute("/specs/$month/$day")({
  // The spec is read before any view of it, so that each view finds it.
  beforeLoad: async ({ context, params }) => {
    const id = idOf(params);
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
  component: SpecFrame,
  errorComponent: ReadingFailed,
});
