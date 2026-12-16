import { Outlet, createFileRoute, redirect, useRouterState } from "@tanstack/react-router";
import { useEffect } from "react";
import { Failed, specQuery } from "../../../../api";
import { SpecBar, SpecLine, Sources, Tabs, idOf, useSpec } from "../../../../frame";
import { fill, useLabels } from "../../../../labels";
import { FailureNotice, Notice, ReadingFailed, keepOpened } from "../../../../parts";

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
  component: Frame,
  errorComponent: ReadingFailed,
});

// Frame draws the bar, the line of the spec and the tabs above every view. A
// reading that fails keeps all of it, and its notice stands above the view.
function Frame() {
  const l = useLabels();
  const { data: spec, error, dataUpdatedAt } = useSpec();
  const nowhere = useRouterState({ select: (s) => s.location.state.nowhere });
  useEffect(() => keepOpened(spec.id), [spec.id]);
  return (
    <>
      <SpecBar spec={spec} readAt={dataUpdatedAt} />
      <div className="mx-auto max-w-[1440px] px-3 pb-20 desk:px-8 desk:pb-10">
        <SpecLine spec={spec} />
        <Tabs spec={spec} />
        <div className="space-y-4 pt-4">
          {nowhere && <Notice data="missing">{fill(l.noView, { path: nowhere })}</Notice>}
          {error && <FailureNotice error={error} label="specFailed" />}
          <Outlet />
        </div>
      </div>
      <Sources spec={spec} />
    </>
  );
}
