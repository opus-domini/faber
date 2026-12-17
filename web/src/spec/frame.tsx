import { useSuspenseQuery } from "@tanstack/react-query";
import { Outlet, useParams } from "@tanstack/react-router";
import { useEffect, useMemo } from "react";
import { specQuery } from "../api/queries";
import { useRefreshInterval } from "../app/auto-refresh";
import { FailureNotice } from "../app/reading-failed";
import { page } from "../components/layout";
import { Notice } from "../components/notice";
import { useLabels } from "../i18n/labels";
import { Phrase } from "../i18n/phrase";
import { useArrivalNotice } from "../navigation/arrival";
import { useListMemory } from "../navigation/list-memory";
import { SpecContext, idOf } from "./context";
import { SpecBar } from "./header";
import { SpecLine } from "./indicators";
import { Sources } from "./sources";
import { Tabs } from "./tabs";

// SpecFrame draws the bar, the line of the spec and the tabs above every view. A
// reading that fails keeps all of it, and its notice stands above the view.
export function SpecFrame() {
  const l = useLabels();
  const params = useParams({ from: "/specs/$month/$day" });
  const refetchInterval = useRefreshInterval();
  const {
    data: spec,
    error,
    dataUpdatedAt,
  } = useSuspenseQuery({
    ...specQuery(idOf(params)),
    refetchInterval,
  });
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
