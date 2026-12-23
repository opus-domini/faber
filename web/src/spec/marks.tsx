import type { ComponentProps } from "react";
import { Icon } from "../components/icons";
import { Mark } from "../components/mark";
import { Pill } from "../components/pill";
import { inkClass, item, lookOf, severity } from "../components/states";
import type { ItemState } from "../domain/checklist";
import { fill, useLabels, type Labels } from "../i18n/labels";
import { phaseLabel, statusLabel } from "../i18n/status";

export function Status({
  token,
  count,
  ground = true,
}: {
  token: string;
  count?: number;
  ground?: boolean;
}) {
  const l = useLabels();
  return (
    <Mark
      token={token}
      label={statusLabel(l, token, count)}
      title={fill(l.recordedValue, { value: token })}
      count={count}
      ground={ground}
    />
  );
}

// ResultIcon is the result an evaluation gave a criterion as its icon, with its
// words for a reader that does not see it. An evaluation that gave none has a
// dash.
export function ResultIcon({
  evaluation,
  status,
}: {
  evaluation: string;
  status: string | undefined;
}) {
  const l = useLabels();
  const look = lookOf(status ?? "");
  const words = `${evaluation} · ${status ? statusLabel(l, status) : l.notJudged}`;
  return (
    <span
      className={`flex h-5 shrink-0 items-center ${status ? inkClass[look.tone] : "text-muted"}`}
      title={words}
      data-result={status ?? ""}
      data-tone={status ? look.tone : undefined}
    >
      <Icon name={status ? look.icon : "minus"} />
      <span className="sr-only">{words}</span>
    </span>
  );
}

export function Severity({ token, ground = false }: { token: string; ground?: boolean }) {
  const l = useLabels();
  return (
    <Mark
      token={token}
      label={statusLabel(l, token)}
      look={severity}
      ground={ground}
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
  failed: "wordFailed",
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

// StateWord is the state of an item as its icon and its word, on the ground of
// the text around it.
export function StateWord({ state }: { state: ItemState }) {
  const l = useLabels();
  return (
    <span className="inline-flex items-center gap-1.5 font-medium whitespace-nowrap">
      <Icon name={item[state].icon} />
      <span className="caps-middle">{l[stateWords[state]]}</span>
    </span>
  );
}

// A declaration keeps its own color wherever another record refers to it.
export function declarationStyle(id: string) {
  if (id.startsWith("NFR-") || id.startsWith("Q-")) {
    return { tone: "context", ink: "text-context" } as const;
  }
  if (id.startsWith("G-")) return { tone: "green", ink: inkClass.green } as const;
  if (id.startsWith("NG-")) return { tone: "grey", ink: inkClass.grey } as const;
  if (id.startsWith("RISK-") || id.startsWith("AMD-") || id.startsWith("REV-"))
    return { tone: "amber", ink: inkClass.amber } as const;
  // The parts of the work carry no color of their own: an item, an entry and an evaluation.
  if (/^(M\d|FINAL|EV-|EVAL-)/.test(id)) return { tone: "grey", ink: "text-ink" } as const;
  return { tone: "accent", ink: "text-accent" } as const;
}

// A link inside the text of a record is told from that text by its color and
// its line, also where its declaration has no color of its own.
export function proseLink(id: string) {
  const { ink } = declarationStyle(id);
  return `${ink === "text-ink" ? "text-accent" : ink} underline decoration-current/40 underline-offset-3 hover:decoration-current`;
}

export function DeclarationPill({
  id,
  name = id,
  size = "md",
  tone = declarationStyle(id).tone,
}: {
  id: string;
  name?: string;
  size?: "sm" | "md";
  tone?: ComponentProps<typeof Pill>["tone"];
}) {
  return (
    <Pill size={size} tone={tone}>
      <code translate="no">{name}</code>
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
    <span
      className={`whitespace-nowrap text-muted ${compact ? "text-xs" : "text-sm"}`}
      data-reopened={n}
    >
      {n === 1 ? l.reopenedOnce : fill(l.reopenedTimes, { n })}
    </span>
  );
}
