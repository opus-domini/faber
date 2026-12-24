import { Link, useLocation } from "@tanstack/react-router";
import { Fragment, useCallback } from "react";
import { createPortal } from "react-dom";
import type { Choice, Document } from "../../api.gen";
import { Inline } from "../../components/inline";
import { Pill } from "../../components/pill";
import type { Look } from "../../components/states";
import { needsAnswer } from "../../domain/attention";
import { useLabels, type Labels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { declarationStyle } from "../../spec/marks";
import { useNavigation } from "../../navigation/place";
import { DeclarationSource } from "./related-link";
import { RelationGroups, choiceRelationsOf } from "./relations";
import { revisitLine } from "./use-record-links";
import type { DeclarationTargets } from "./use-declaration-targets";

const states: Record<string, Look & { label: keyof Labels }> = {
  open: { label: "choiceOpen", tone: "grey", icon: "circle" },
  delegated: { label: "choiceDelegated", tone: "grey", icon: "clock" },
  deferred: { label: "choiceDeferred", tone: "grey", icon: "clock" },
  answered: { label: "choiceAnswered", tone: "grey", icon: "circle-check" },
  historical: { label: "choiceHistory", tone: "grey", icon: "clock" },
  superseded: { label: "choiceSuperseded", tone: "grey", icon: "rotate-ccw" },
};
const fields: Record<string, keyof Labels> = {
  For: "choiceFor",
  "Delegated to": "choiceDelegate",
  "Decided by": "choiceDecider",
  Scope: "choiceScope",
  Date: "date",
  Source: "choiceSource",
  Suggested: "choiceSuggested",
  Impact: "choiceImpact",
  Why: "choiceWhy",
  Alternative: "choiceAlternative",
  "Revisit when": "choiceRevisit",
};
const relations: Record<string, keyof Labels> = {
  Answers: "choiceAnswers",
  Defers: "choiceDefers",
  Supersedes: "choiceReplaces",
  Affects: "choiceAffects",
};

function State({ choice }: { choice: Choice }) {
  const l = useLabels();
  const state = states[choice.state];
  // A decision that stands is what its ID and its heading already say.
  if (!state) return null;
  return (
    <Pill tone={state.tone} icon={state.icon} size="sm">
      {l[state.label]}
    </Pill>
  );
}

export function OutstandingChoices({ document }: { document: Document }) {
  const l = useLabels();
  const navigation = useNavigation();
  const entry = useLocation({
    select: (location) => location.state.__TSR_key ?? location.state.key,
  });
  // Keep the height of the document for each history entry. Restore it
  // before the router places the page and focuses the returning link.
  const remember = useCallback(
    (panel: HTMLDetailsElement | null) => {
      if (!panel || !entry) return;
      if (navigation.traversed) panel.open = navigation.expandedAttention.has(entry);
      return () => {
        if (panel.open) navigation.expandedAttention.add(entry);
        else navigation.expandedAttention.delete(entry);
      };
    },
    [entry, navigation],
  );
  const pending = document.choices.filter(needsAnswer);
  if (!pending.length) return null;
  return (
    <details
      key={document.path}
      ref={remember}
      className="record-inset border-b border-line py-2 text-sm"
      data-outstanding=""
    >
      <summary className="cursor-pointer font-semibold">
        {l.choiceAttention} · {pending.length}
      </summary>
      {pending.map((c) => (
        <Link
          key={c.id}
          from="/specs/$month/$day/read/$record"
          search={{ line: c.line }}
          onClick={(event) => revisitLine(event, document.kind, c.line)}
          resetScroll={false}
          id={`read-outstanding-${c.id}`}
          className={`flex flex-wrap items-center gap-2 py-1 hover:underline ${declarationStyle(c.id).ink}`}
        >
          <code>{c.id}</code>
          <State choice={c} />
          <span className="min-w-0 wrap-anywhere">
            <Inline text={c.title} />
          </span>
          {c.condition && (
            <span className="min-w-0 wrap-anywhere text-muted">
              {l.choiceRevisit} <Inline text={c.condition} />
            </span>
          )}
        </Link>
      ))}
    </details>
  );
}

function fieldValue(key: string, value: string, l: Labels) {
  if (key === "Delegated to" && value === "Plan") return l.plan;
  if (["Date", "Decided by"].includes(key) && value === "unrecorded") return l.unrecorded;
  return value;
}

function Header({ choice: c }: { choice: Choice }) {
  const l = useLabels();
  return (
    <>
      <h4 id={`choice-${c.id}`}>
        <Inline text={c.title} />
      </h4>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted">
        <State choice={c} />
        {["For", "Delegated to", "Scope", "Decided by", "Date", "Source"].map((key) => {
          const value = c.fields[key];
          if (!value) return null;
          return (
            <span key={key}>
              {l[fields[key]!]}{" "}
              <b className="font-medium text-ink">
                <Inline text={fieldValue(key, value, l)} />
              </b>
            </span>
          );
        })}
      </div>
      {c.condition && (
        <p className="text-sm font-medium">
          {l.choiceRevisit} <Inline text={c.condition} />
        </p>
      )}
    </>
  );
}

function Links({ choice: c }: { choice: Choice }) {
  const { records } = useSpec().data;
  return (
    <RelationGroups
      origin={c.id}
      links={[
        ...c.links.map((link) => ({ label: relations[link.relation]!, id: link.id })),
        ...choiceRelationsOf(records, c.id, c.effective),
      ]}
    />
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
        {createPortal(<DeclarationSource item={c} />, target.label)}
        {createPortal(<Header choice={c} />, target.head)}
        {createPortal(<Links choice={c} />, target.links)}
        {[...target.fields].map(([name, slot]) =>
          createPortal(fields[name] ? l[fields[name]] : name, slot, name),
        )}
      </Fragment>
    );
  });
}
