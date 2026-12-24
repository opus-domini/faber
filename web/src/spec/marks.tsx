import type { ComponentProps } from "react";
import { Icon } from "../components/icons";
import { Mark } from "../components/mark";
import { Pill } from "../components/pill";
import { inkClass, item, resultLook, severityTone, verdictLook } from "../components/states";
import type { Evaluation, Finding } from "../api.gen";
import type { ItemState } from "../domain/checklist";
import { revisionOf } from "../domain/facts";
import { fill, useLabels, type Labels } from "../i18n/labels";
import { phaseLabel, statusLabel, verdictLabel } from "../i18n/status";

// ResultWord is what an evaluation concluded about a criterion.
export function ResultWord({ word }: { word: string }) {
  const l = useLabels();
  return <Mark token={word} label={statusLabel(l, word)} look={resultLook(word)} ground={false} />;
}

// ResultIcon is the result an evaluation gave a criterion as its icon, with its
// words for a reader that does not see it. An evaluation that gave none has a
// dash.
export function ResultIcon({ evaluation, word }: { evaluation: string; word: string | undefined }) {
  const l = useLabels();
  const look = resultLook(word ?? "");
  const words = `${evaluation} · ${word ? statusLabel(l, word) : l.notJudged}`;
  return (
    <span
      className={`flex h-5 shrink-0 items-center ${word ? inkClass[look.tone] : "text-muted"}`}
      title={words}
      data-result={word ?? ""}
      data-tone={word ? look.tone : undefined}
    >
      <Icon name={word ? look.icon : "minus"} />
      <span className="sr-only">{words}</span>
    </span>
  );
}

// Severity colors a finding that stays open. A resolved one keeps the word.
export function Severity({
  finding: { severity, word },
  size = "md",
}: {
  finding: Finding;
  size?: "sm" | "md";
}) {
  const l = useLabels();
  const tone = word === "Resolved" ? "grey" : severityTone(severity);
  return (
    <span
      className={`${size === "sm" ? "text-xs" : "text-sm"} whitespace-nowrap ${inkClass[tone]} ${tone === "grey" ? "" : "font-semibold"}`}
      title={fill(l.recordedValue, { value: severity })}
      data-severity={severity}
      data-tone={tone}
    >
      {statusLabel(l, severity)}
    </span>
  );
}

// FindingPill is the ID of a finding, amber while the finding stays open.
export function FindingPill({ finding, size }: { finding: Finding; size?: "sm" | "md" }) {
  return (
    <DeclarationPill
      id={finding.id}
      tone={finding.word === "Resolved" ? "grey" : "amber"}
      {...(size ? { size } : {})}
    />
  );
}

export function Verdict({ verdict, ground = true }: { verdict: string; ground?: boolean }) {
  const l = useLabels();
  return (
    <span
      className="inline-flex max-w-full min-w-0"
      data-verdict={verdict}
      title={fill(l.recordedVerdict, { verdict })}
    >
      <Mark
        token={verdict}
        label={verdictLabel(l, verdict)}
        look={verdictLook(verdict)}
        ground={ground}
      />
    </span>
  );
}

// Reviewed says when an evaluation, a research or an entry of evidence held the
// project, and at which commit. A record of older work can name the revision in
// words, which can be long.
export function Reviewed({
  evaluation: { date, revision },
  brief = false,
}: {
  evaluation: Pick<Evaluation, "date" | "revision">;
  brief?: boolean;
}) {
  const l = useLabels();
  const { name, commit, uncommitted } = revisionOf(revision);
  return (
    <span className="caps-middle wrap-anywhere text-muted" data-reviewed={revision}>
      {date === "unrecorded" ? l.unrecorded : date}
      {name && " · "}
      {commit ? (
        <code className="bg-transparent p-0 text-[0.875em]" translate="no" title={revision}>
          {name}
        </code>
      ) : (
        <span title={revision} data-written="">
          {name}
        </span>
      )}
      {uncommitted &&
        (brief ? (
          <>
            <span aria-hidden="true"> +</span>
            <span className="sr-only">, {l.uncommitted}</span>
          </>
        ) : (
          ` + ${l.uncommitted}`
        ))}
    </span>
  );
}

// OpenCount says how many findings an evaluation leaves open.
export function OpenCount({ evaluation: { open } }: { evaluation: Evaluation }) {
  const l = useLabels();
  return (
    <span className={`whitespace-nowrap ${open.length ? "text-warning" : "text-muted"}`}>
      {open.length ? fill(l.openCount, { n: open.length }) : l.nothingOpen}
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
// that does not see it. A mark is quiet, and what still waits for one is not.
export function StateIcon({ state }: { state: ItemState }) {
  const l = useLabels();
  return (
    <span
      className={`flex shrink-0 ${state === "marked" ? "text-muted" : "text-ink"}`}
      data-state={state}
    >
      <Icon name={item[state].icon} />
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
      <span className="caps-middle self-baseline">{l[stateWords[state]]}</span>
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
  if (id.startsWith("RISK-")) return { tone: "amber", ink: inkClass.amber } as const;
  // The parts of the work carry no color of their own: an item, an entry, an
  // evaluation, a finding, which is amber only while it stays open, and what a
  // research says.
  if (/^(M\d|FINAL|EV-|EVAL-|REV-|REC-|REF-)/.test(id))
    return { tone: "grey", ink: "text-ink" } as const;
  return { tone: "accent", ink: "text-accent" } as const;
}

// A link inside the text of a record is told from that text by its color and
// its line, also where its declaration has no color of its own.
export function proseLink(id: string) {
  const { ink } = declarationStyle(id);
  const whole = /\s/.test(id) ? "" : "whitespace-nowrap";
  return `${whole} ${ink === "text-ink" ? "text-accent" : ink} underline decoration-current/40 underline-offset-3 hover:decoration-current`;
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
  const l = useLabels();
  // A record compacts a run of IDs to its ends.
  const [first = name, last] = name.split("–");
  return (
    <Pill size={size} tone={tone}>
      <code
        translate={last ? undefined : "no"}
        className={id.length > 12 ? undefined : "whitespace-nowrap"}
      >
        {last ? fill(l.idRange, { first, last }) : name}
      </code>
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

// Reopenings is how often an item or a milestone was reopened, as its icon and
// its number where a list has no room for the words.
export function Reopenings({ n, words }: { n: number; words: string }) {
  return (
    <span
      className="inline-flex items-baseline gap-1 text-xs whitespace-nowrap text-muted [&>svg]:size-3 [&>svg]:self-center"
      title={words}
      data-reopened={n}
    >
      <Icon name="rotate-ccw" />
      <span aria-hidden="true">{n}</span>
      <span className="sr-only">{words}</span>
    </span>
  );
}

// timesReopened says how often an item was reopened.
export function timesReopened(l: Labels, n: number) {
  return n === 1 ? l.reopenedOnce : fill(l.reopenedTimes, { n });
}
