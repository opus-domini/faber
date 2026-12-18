import { Link } from "@tanstack/react-router";
import { Fragment } from "react";
import { createPortal } from "react-dom";
import type { Choice, Document, Records } from "../../api.gen";
import { Inline } from "../../components/inline";
import { Pill } from "../../components/pill";
import type { Look } from "../../components/states";
import { useLabels, type Labels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { RelatedLink, type Reference } from "./related-link";
import type { DeclarationTargets } from "./use-declaration-targets";

const states: Record<string, Look & { label: keyof Labels; attention?: boolean }> = {
  open: { label: "choiceOpen", tone: "amber", icon: "circle", attention: true },
  delegated: { label: "choiceDelegated", tone: "amber", icon: "clock", attention: true },
  deferred: { label: "choiceDeferred", tone: "amber", icon: "clock", attention: true },
  answered: { label: "choiceAnswered", tone: "green", icon: "circle-check" },
  historical: { label: "choiceHistory", tone: "grey", icon: "clock" },
  recorded: { label: "choiceRecorded", tone: "grey", icon: "file-text" },
  superseded: { label: "choiceSuperseded", tone: "grey", icon: "rotate-ccw" },
  confirmed: { label: "choiceConfirmed", tone: "green", icon: "circle-check" },
  pending: { label: "choicePending", tone: "amber", icon: "clock", attention: true },
  unknown: { label: "choiceUnknown", tone: "grey", icon: "clock" },
};
const fields: Record<string, keyof Labels> = {
  For: "choiceFor",
  "Delegated to": "choiceDelegate",
  "Decided by": "choiceDecider",
  Scope: "choiceScope",
  Date: "date",
  Changed: "choiceChanged",
  Recorded: "choiceDated",
  "Confirmed by": "choiceActor",
  Confirmed: "choiceConfirmed",
  Source: "choiceSource",
  Suggested: "choiceSuggested",
  Before: "choiceBefore",
  After: "choiceAfter",
  Impact: "choiceImpact",
  Why: "choiceWhy",
  Alternative: "choiceAlternative",
  "Revisit when": "choiceRevisit",
};
const relations: Record<string, keyof Labels> = {
  Answers: "choiceAnswers",
  Defers: "choiceDefers",
  Supersedes: "choiceReplaces",
  Changes: "choiceChanges",
  Affects: "choiceAffects",
  "Authorized by": "choiceAuthority",
};

function State({ choice }: { choice: Choice }) {
  const l = useLabels();
  const state = states[choice.state]!;
  return (
    <Pill tone={state.tone} icon={state.icon} size="sm">
      {l[state.label]}
    </Pill>
  );
}

export function OutstandingChoices({ document }: { document: Document }) {
  const l = useLabels();
  const pending = document.choices.filter((c) => states[c.state]?.attention);
  if (!pending.length) return null;
  return (
    <details className="record-inset border-b border-line py-2 text-sm" data-outstanding="">
      <summary className="cursor-pointer font-semibold text-warning">
        {l.choiceAttention} · {pending.length}
      </summary>
      {pending.map((c) => (
        <Link
          key={c.id}
          from="/specs/$month/$day/read/$record"
          search={{ line: c.line }}
          resetScroll={false}
          id={`read-outstanding-${c.id}`}
          className="flex flex-wrap items-center gap-2 py-1 text-accent hover:underline"
        >
          <code>{c.id}</code>
          <State choice={c} />
          <span className="min-w-0 wrap-anywhere">
            <Inline text={c.title} />
          </span>
          {c.condition && (
            <span className="text-muted">
              {l.choiceRevisit} {c.condition}
            </span>
          )}
        </Link>
      ))}
    </details>
  );
}

function Header({ choice: c }: { choice: Choice }) {
  const l = useLabels();
  const values: Record<string, string> = {
    Unrecorded: l.choiceNoData,
    "Before release": l.choiceRelease,
    Plan: l.plan,
  };
  return (
    <>
      <h4 id={`choice-${c.id}`}>
        <Inline text={c.title} />
      </h4>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted">
        <State choice={c} />
        {[
          "For",
          "Delegated to",
          "Scope",
          "Decided by",
          "Date",
          "Changed",
          "Recorded",
          "Confirmed by",
          "Confirmed",
          "Source",
        ].map((key) => {
          const value = c.fields[key];
          if (!value) return null;
          return (
            <span key={key}>
              {l[fields[key]!]}{" "}
              <b className="font-medium text-ink">
                <Inline text={Object.hasOwn(values, value) ? values[value]! : value} />
              </b>
            </span>
          );
        })}
      </div>
      {c.condition && (
        <p className="text-sm font-medium text-warning">
          {l.choiceRevisit} <Inline text={c.condition} />
        </p>
      )}
      {(c.state === "pending" || c.state === "unknown") && (
        <p className="text-sm font-medium text-warning">{l.choiceReview}</p>
      )}
    </>
  );
}

function reference(records: Records, id: string): Reference | undefined {
  const { requirements } = records;
  const line = requirements.requirement_lines[id];
  if (line) {
    const text = requirements.source.split("\n")[line - 1]!;
    return { id, record: "requirements", line, title: text.slice(text.indexOf(":") + 1).trim() };
  }
  const criterion = requirements.criteria.find((c) => c.id === id);
  if (criterion) return { id, record: "requirements", line: criterion.line, title: criterion.text };
  for (const record of ["requirements", "plan"] as const) {
    const choice = records[record].choices.find((c) => c.id === id);
    if (choice) return { id, record, line: choice.line, title: choice.title };
  }
  return undefined;
}

export function ChoiceBacklinks({ id, effective }: { id: string; effective?: string }) {
  const {
    data: { records },
  } = useSpec();
  const l = useLabels();
  const incoming = [...records.requirements.choices, ...records.plan.choices].filter((c) =>
    c.links.some((link) => link.id === id),
  );
  const current = effective && reference(records, effective);
  return (
    <>
      {current && (
        <>
          <span className="text-xs font-medium text-muted">{l.choiceEffective}</span>
          <RelatedLink origin={id} target={current} />
        </>
      )}
      {incoming.map((c) =>
        c.id === effective ? null : (
          <RelatedLink key={c.id} origin={id} target={reference(records, c.id)!} />
        ),
      )}
    </>
  );
}

function Links({ choice: c }: { choice: Choice }) {
  const {
    data: { records },
  } = useSpec();
  const l = useLabels();
  return (
    <>
      {c.links.map((link, i) => {
        const target = reference(records, link.id);
        if (!target) return null;
        return (
          <Fragment key={link.id}>
            {c.links[i - 1]?.relation !== link.relation && (
              <span className="text-xs font-medium text-muted">{l[relations[link.relation]!]}</span>
            )}
            <RelatedLink origin={c.id} target={target} />
          </Fragment>
        );
      })}
      <ChoiceBacklinks id={c.id} effective={c.effective} />
      <Link
        from="/specs/$month/$day/read/$record"
        search={{ line: c.line, source: true }}
        id={`read-source-${c.id}`}
        className="font-mono text-muted"
        aria-label={`${l.source} ${c.id}`}
      >
        L{c.line}
      </Link>
    </>
  );
}

export function RecordChoices({
  document,
  targets,
}: {
  document: Document;
  targets: DeclarationTargets;
}) {
  const l = useLabels();
  return document.choices.map((c) => {
    const target = targets.choices.get(c.id);
    if (!target) return null;
    return (
      <Fragment key={c.id}>
        {createPortal(
          <Pill
            tone={c.id.startsWith("Q-") ? "context" : c.id.startsWith("AMD-") ? "amber" : "accent"}
          >
            <code translate="no">{c.id}</code>
          </Pill>,
          target.label,
        )}
        {createPortal(<Header choice={c} />, target.head)}
        {createPortal(<Links choice={c} />, target.links)}
        {[...target.fields].map(([name, slot]) =>
          createPortal(fields[name] ? l[fields[name]] : name, slot, name),
        )}
      </Fragment>
    );
  });
}
