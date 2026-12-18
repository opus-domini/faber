import { Icon } from "../components/icons";
import { Mark } from "../components/mark";
import { Pill } from "../components/pill";
import { inkClass, item, severityOf } from "../components/states";
import type { ItemState } from "../domain/checklist";
import { fill, useLabels, type Labels } from "../i18n/labels";
import { phaseLabel, statusLabel } from "../i18n/status";

export function Status({ token, count }: { token: string; count?: number }) {
  const l = useLabels();
  return (
    <Mark
      token={token}
      label={statusLabel(l, token, count)}
      title={fill(l.recordedValue, { value: token })}
      count={count}
    />
  );
}

export function Severity({ token }: { token: string }) {
  const l = useLabels();
  return (
    <Mark
      token={token}
      label={statusLabel(l, token)}
      look={severityOf(token)}
      title={fill(l.recordedValue, { value: token })}
    />
  );
}

// A pending first review in the list has no recorded verdict yet.
export function Verdict({
  verdict,
  ground = true,
}: {
  verdict: string | undefined;
  ground?: boolean;
}) {
  const l = useLabels();
  const token = verdict ?? "PENDING";
  const label = verdict === undefined ? l.reviewWaiting : statusLabel(l, verdict);
  return (
    <span
      className="inline-flex max-w-full min-w-0"
      data-verdict={verdict}
      title={verdict && fill(l.recordedVerdict, { verdict })}
    >
      <Mark token={token} label={label} ground={ground} />
    </span>
  );
}

const stateWords: Record<ItemState, keyof Labels> = {
  marked: "stateMarked",
  open: "stateOpen",
  waiting: "stateWaiting",
  reopened: "stateReopened",
};

// RecordState marks the state of a record with its tone, its icon and its word.
export function RecordState({ state, ground = true }: { state: string; ground?: boolean }) {
  const l = useLabels();
  return <Mark token={state} label={statusLabel(l, state)} ground={ground} />;
}

// StateIcon is the state of an item as its icon, with its word for a reader
// that does not see it.
export function StateIcon({ state }: { state: ItemState }) {
  const l = useLabels();
  const look = item[state];
  return (
    <span
      className={`flex shrink-0 ${inkClass[look.tone]}`}
      data-state={state}
      data-tone={look.tone}
    >
      <Icon name={look.icon} />
      <span className="sr-only">{l[stateWords[state]]}</span>
    </span>
  );
}

export function StateChip({ state }: { state: ItemState }) {
  const l = useLabels();
  return (
    <Pill {...item[state]} data-item-state={state}>
      {l[stateWords[state]]}
    </Pill>
  );
}

// A declaration keeps its own color wherever another record refers to it.
export function declarationStyle(id: string) {
  if (id.startsWith("NFR-") || id.startsWith("Q-")) {
    return { tone: "context", ink: "text-context" } as const;
  }
  if (id.startsWith("G-")) return { tone: "green", ink: inkClass.green } as const;
  if (id.startsWith("NG-")) return { tone: "grey", ink: inkClass.grey } as const;
  if (id.startsWith("RISK-") || id.startsWith("AMD-"))
    return { tone: "amber", ink: inkClass.amber } as const;
  return { tone: "accent", ink: "text-accent" } as const;
}

export function DeclarationPill({ id, size = "md" }: { id: string; size?: "sm" | "md" }) {
  return (
    <Pill size={size} tone={declarationStyle(id).tone}>
      <code translate="no">{id}</code>
    </Pill>
  );
}

export function Phase({ phase }: { phase: string }) {
  const l = useLabels();
  const label = phaseLabel(l, phase);
  return (
    <Pill size="sm" title={fill(l.recordedValue, { value: phase })}>
      <code translate={label === phase ? "no" : undefined}>{label}</code>
    </Pill>
  );
}

export function ReopenedChip({ n, compact = false }: { n: number; compact?: boolean }) {
  const l = useLabels();
  return (
    <Pill {...item.reopened} size={compact ? "sm" : "md"} data-reopened={n}>
      {n === 1 ? l.reopenedOnce : fill(l.reopenedTimes, { n })}
    </Pill>
  );
}
