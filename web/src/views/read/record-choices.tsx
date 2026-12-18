import { Link, useLocation } from "@tanstack/react-router";
import { Fragment, useCallback } from "react";
import { createPortal } from "react-dom";
import type { Choice, Document } from "../../api.gen";
import { Inline } from "../../components/inline";
import { Pill } from "../../components/pill";
import type { Look } from "../../components/states";
import { useLabels, type Labels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { DeclarationPill, declarationStyle } from "../../spec/marks";
import { useNavigation } from "../../navigation/place";
import { RelatedLink, reference } from "./related-link";
import { revisitLine } from "./use-record-links";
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
  const pending = document.choices.filter((c) => states[c.state]?.attention);
  if (!pending.length) return null;
  return (
    <details
      key={document.path}
      ref={remember}
      className="record-inset border-b border-line py-2 text-sm"
      data-outstanding=""
    >
      <summary className="cursor-pointer font-semibold text-warning">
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
  if (["Date", "Changed", "Recorded", "Confirmed"].includes(key)) {
    if (value === "Before release") return l.choiceRelease;
    if (value === "Unrecorded") return l.choiceNoData;
  }
  if (key === "Decided by" && value === "Unrecorded") return l.choiceNoData;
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
                <Inline text={fieldValue(key, value, l)} />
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

const reverseRelations: Record<string, keyof Labels> = {
  Answers: "choicePrior",
  Defers: "choicePrior",
  Supersedes: "choiceReplacedBy",
  Changes: "choiceAmendedBy",
  Affects: "choiceAffectedBy",
  "Authorized by": "choiceAuthorizes",
};

function LinkGroups({
  origin,
  links,
}: {
  origin: string;
  links: { label: keyof Labels; id: string }[];
}) {
  const {
    data: { records },
  } = useSpec();
  const l = useLabels();
  return [...Map.groupBy(links, (link) => link.label)].map(([label, group]) => (
    <span key={label} className="choice-links" role="group" aria-label={l[label]}>
      {group.map(({ id }) => {
        const target = reference(records, id);
        return (
          target && (
            <RelatedLink
              key={id}
              id={`read-${origin}-to-${id}`}
              target={target}
              relation={l[label]}
            />
          )
        );
      })}
    </span>
  ));
}

export function ChoiceBacklinks({ id, effective }: { id: string; effective?: string }) {
  const {
    data: { records },
  } = useSpec();
  const links: { label: keyof Labels; id: string }[] = [];
  if (effective) links.push({ label: "choiceEffective", id: effective });
  for (const choice of [...records.requirements.choices, ...records.plan.choices]) {
    if (choice.id === effective) continue;
    const link = choice.links.find((link) => link.id === id);
    if (!link) continue;
    const prior = link.relation === "Affects" && choice.state === "superseded";
    links.push({ label: prior ? "choicePrior" : reverseRelations[link.relation]!, id: choice.id });
  }
  return <LinkGroups origin={id} links={links} />;
}

function Links({ choice: c }: { choice: Choice }) {
  return (
    <>
      <LinkGroups
        origin={c.id}
        links={c.links.map((link) => ({
          label: relations[link.relation]!,
          id: link.id,
        }))}
      />
      <ChoiceBacklinks id={c.id} effective={c.effective} />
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
          <Link
            from="/specs/$month/$day/read/$record"
            search={{ line: c.line, source: true }}
            id={`read-source-${c.id}`}
            className="inline-flex max-w-full rounded-xl hover:[&_code]:underline"
            aria-label={`${l.source} ${c.id}`}
            title={`${l.source} · ${c.id}`}
          >
            <DeclarationPill id={c.id} />
          </Link>,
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
