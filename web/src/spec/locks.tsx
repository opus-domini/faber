import { View } from "../components/layout";
import type { Spec } from "../api.gen";
import { Notice } from "../components/notice";
import { locks, views, type Lock } from "../domain/facts";
import { fill, useLabels, type Labels } from "../i18n/labels";
import { Phrase } from "../i18n/phrase";
import { useSpec } from "./context";
import { openSources } from "./sources";

// reasonOf says in words why a view is locked.
export function reasonOf(lock: Lock, l: Labels): { label: string; record: string } {
  if ("evaluations" in lock) {
    return { label: l.lockNoEvaluation, record: "review.md" };
  }
  const label =
    lock.state === "absent"
      ? l.lockAbsent
      : lock.state === "unrecognized"
        ? l.lockUnrecognized
        : lock.state === "partial"
          ? l.lockPartial
          : lock.state === "unreadable"
            ? l.lockUnreadable
            : l.lockInvalid;
  return { label, record: `${lock.record}.md` };
}

// LockNotice says which views are locked and why, and leads to the
// diagnostics in Sources. It stands on the entry of the spec.
export function LockNotice({ spec }: { spec: Spec }) {
  const l = useLabels();
  const lock = locks(spec);
  const locked = views.filter((view) => lock[view]);
  if (locked.length === 0) {
    return null;
  }
  const see = (
    <button
      type="button"
      onClick={openSources}
      className="min-h-target rounded-control px-2 align-baseline font-medium text-accent underline-offset-4 hover:underline desk:min-h-6 desk:px-0.5"
    >
      {l.seeDiagnostics}
    </button>
  );
  if (lock.overview) {
    return (
      <Notice tone="grey" icon="lock" data="locks">
        <span>{l.nothingRecognized}</span> {see}
      </Notice>
    );
  }
  const reasons = new Map<string, ReturnType<typeof reasonOf>>();
  for (const view of locked) {
    const reason = reasonOf(lock[view]!, l);
    reasons.set(`${reason.label}${reason.record}`, reason);
  }
  return (
    <Notice tone="grey" icon="lock" data="locks">
      <span>{fill(l.lockedViews, { views: locked.map((view) => l[view]).join(", ") })}</span>{" "}
      {[...reasons.values()].map((reason) => (
        <span key={`${reason.label}${reason.record}`}>
          <Phrase label={reason.label} values={{ record: <code>{reason.record}</code> }} />{" "}
        </span>
      ))}
      {see}
    </Notice>
  );
}

// Locked stands in place of a view that a new reading locked while it was
// open: the view stays, and says why it has nothing to show.
export function Locked({ title }: { title: string }) {
  const { data: spec } = useSpec();
  return (
    <View title={title}>
      <LockNotice spec={spec} />
    </View>
  );
}
