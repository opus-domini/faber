import { useSuspenseQuery } from "@tanstack/react-query";
import { Outlet, createFileRoute, redirect } from "@tanstack/react-router";
import { useEffect, useMemo } from "react";
import { Failed, specQuery } from "../../../../api/queries";
import { SpecBar, SpecLine, Sources, Tabs } from "../../../../frame";
import { SpecContext, idOf } from "../../../../spec/context";
import { useListMemory } from "../../../../navigation/list-memory";
import { useLabels } from "../../../../i18n/labels";
import {
  FailureNotice,
  Notice,
  Phrase,
  ReadingFailed,
  page,
  useArrivalNotice,
} from "../../../../parts";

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
  const params = Route.useParams();
  const { data: spec, error, dataUpdatedAt } = useSuspenseQuery(specQuery(idOf(params)));
  const reading = useMemo(
    () => ({ data: spec, params, dataUpdatedAt }),
    [spec, params, dataUpdatedAt],
  );
  const { nowhere } = useArrivalNotice();
  const { rememberSpec } = useListMemory();
  useEffect(() => rememberSpec(spec.id), [rememberSpec, spec.id]);
  return (
    <>
      <SpecBar spec={spec} readAt={dataUpdatedAt} />
      <div className={`${page} px-3 pb-mobile-end desk:pb-content-end`}>
        <SpecLine spec={spec} />
        <Tabs spec={spec} />
        <div className="space-y-4 pt-4">
          {nowhere && (
            <Notice data="missing">
              <Phrase label={l.noView} values={{ path: <code translate="no">{nowhere}</code> }} />
            </Notice>
          )}
          {error && <FailureNotice error={error} label="specFailed" />}
          <SpecContext value={reading}>
            <Outlet />
          </SpecContext>
        </div>
      </div>
      <Sources spec={spec} />
    </>
  );
}
