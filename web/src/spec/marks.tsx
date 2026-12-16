import { Icon } from "../components/icons";
import { Mark } from "../components/mark";
import { inkClass, item, lookOf, toneClass, type Look } from "../components/states";
import type { ItemState } from "../domain/checklist";
import { fill, useLabels, type Labels } from "../i18n/labels";

// The marks an item of a plan, a criterion and an evidence entry carry in
// every view that shows them.

const looks: Record<ItemState, Look> = {
  marked: item.marked,
  open: item.open,
  waiting: item.waiting,
  reopened: item.reopened,
};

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
  const look = looks[state];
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

// StateChip is the state of an item as its icon and its word on its ground.
export function StateChip({ state }: { state: ItemState }) {
  const l = useLabels();
  const look = looks[state];
  return (
    <span
      className={`inline-flex items-center gap-1 rounded-chip px-1.5 py-0.5 text-sm font-medium whitespace-nowrap ${toneClass[look.tone]}`}
      data-item-state={state}
    >
      <Icon name={look.icon} />
      {l[stateWords[state]]}
    </span>
  );
}

export function CriterionChip({ id }: { id: string }) {
  return (
    <code
      className="shrink-0 rounded-chip bg-selected px-1.5 py-0.5 text-xs whitespace-nowrap text-accent"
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
    <code
      className="shrink-0 rounded-chip bg-code px-1.5 py-0.5 text-xs whitespace-nowrap"
      translate="no"
      data-phase-chip=""
    >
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
    <span
      className={`inline-flex items-center gap-1 rounded-chip px-1.5 py-0.5 text-xs font-medium whitespace-nowrap ${toneClass.amber}`}
      data-reopened={n}
    >
      <Icon name="rotate-ccw" />
      {reopened(l, n)}
    </span>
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
    <span
      className={`inline-flex items-center gap-1 rounded-chip px-1.5 py-0.5 text-sm font-medium whitespace-nowrap ${toneClass.grey}`}
      data-tone="grey"
      data-no-action=""
    >
      <Icon name="file-text" />
      {l.noAction}
    </span>
  );
}
