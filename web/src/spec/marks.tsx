import type { ReactNode } from "react";
import { Icon, type IconName } from "../components/icons";
import { Mark } from "../components/mark";
import { inkClass, item, lookOf, toneClass, type Tone } from "../components/states";
import type { ItemState } from "../domain/checklist";
import { fill, useLabels, type Labels } from "../i18n/labels";

// The marks an item of a plan, a criterion and an evidence entry carry in
// every view that shows them.

const stateWords: Record<ItemState, keyof Labels> = {
  marked: "stateMarked",
  open: "stateOpen",
  waiting: "stateWaiting",
  reopened: "stateReopened",
};

const recordWords: Record<string, keyof Labels> = {
  recognized: "recordRecognized",
  partial: "recordPartial",
  invalid: "recordInvalid",
  absent: "recordAbsent",
  unrecognized: "recordUnrecognized",
};

// recordWord is the word of the state the inspection gives a record, in the
// language of the labels: no record writes it, as it writes a verdict or a
// result, which stay as written.
export function recordWord(l: Labels, state: string): string {
  const word = recordWords[state];
  return word ? l[word] : state;
}

// RecordState marks the state of a record with its tone, its icon and its word.
export function RecordState({ state, ground = true }: { state: string; ground?: boolean }) {
  const l = useLabels();
  return <Mark token={recordWord(l, state)} look={lookOf(state)} ground={ground} word />;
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

function StatusChip({
  icon,
  tone,
  small,
  children,
  ...data
}: {
  icon: IconName;
  tone: Tone;
  small?: boolean;
  children: ReactNode;
  [name: `data-${string}`]: string | number;
}) {
  return (
    <span
      className={`inline-flex items-center gap-1 rounded-chip px-1.5 py-0.5 font-medium whitespace-nowrap ${small ? "text-xs" : "text-sm"} ${toneClass[tone]}`}
      data-grounded=""
      {...data}
    >
      <Icon name={icon} />
      {children}
    </span>
  );
}

// StateChip is the state of an item as its icon and its word on its ground.
export function StateChip({ state }: { state: ItemState }) {
  const l = useLabels();
  return (
    <StatusChip {...item[state]} data-item-state={state}>
      {l[stateWords[state]]}
    </StatusChip>
  );
}

const codeChip = "shrink-0 rounded-chip px-1.5 py-0.5 text-xs whitespace-nowrap";

export function CriterionChip({ id }: { id: string }) {
  return (
    <code
      className={`${codeChip} bg-selected text-accent`}
      data-grounded=""
      translate="no"
      data-criterion-chip=""
    >
      {id}
    </code>
  );
}

// Phase is the phase an evidence entry or an evaluation names, as written.
export function Phase({ phase }: { phase: string }) {
  return (
    <code className={`${codeChip} bg-code`} data-grounded="" translate="no" data-phase-chip="">
      {phase}
    </code>
  );
}

export function reopened(l: Labels, n: number): string {
  return n === 1 ? l.reopenedOnce : fill(l.reopenedTimes, { n });
}

export function ReopenedChip({ n }: { n: number }) {
  const l = useLabels();
  return (
    <StatusChip icon="rotate-ccw" tone="amber" small data-reopened={n}>
      {reopened(l, n)}
    </StatusChip>
  );
}

// Action is the action of an evidence entry. An entry outside the form that
// faber plan record writes has none, and says so in words.
export function Action({ action }: { action: string }) {
  const l = useLabels();
  if (action !== "") {
    return <Mark token={action} />;
  }
  return (
    <StatusChip icon="file-text" tone="grey" data-tone="grey" data-no-action="">
      {l.noAction}
    </StatusChip>
  );
}
