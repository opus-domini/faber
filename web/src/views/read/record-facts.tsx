import { Fragment, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { Mark } from "../../components/mark";
import { fill, useLabels } from "../../i18n/labels";
import { phaseLabel, statusLabel, trackLabel } from "../../i18n/status";
import type { Labels } from "../../i18n/words";
import type { FactTargets, FieldName } from "./mount-facts";

const names: Record<FieldName, keyof Labels> = {
  Track: "track",
  Requirements: "requirementsRecord",
  Plan: "plan",
  Status: "status",
  Amendment: "familyAMD",
  "Decided by": "choiceDecider",
  Date: "date",
  Source: "decisionSource",
  Verdict: "verdict",
  Phase: "phase",
  Revision: "revision",
};

// RecordFacts names the fields of a strip in the language of the interface.
// The words that Faber writes follow it, and any other value stays as written.
export function RecordFacts({
  targets: { facts, links },
  children,
}: {
  targets: FactTargets;
  children?: ReactNode;
}) {
  const l = useLabels();
  return (
    <>
      {facts.map(({ name, label, word }) => (
        <Fragment key={name}>
          {createPortal(l[names[name]], label)}
          {word && createPortal(<Word name={name} token={word.token} />, word.slot)}
        </Fragment>
      ))}
      {children && createPortal(children, links)}
    </>
  );
}

// A status and a verdict say themselves with their word and their icon, and
// only the verdict is a judgement with a color.
function Word({ name, token }: { name: FieldName; token: string }) {
  const l = useLabels();
  const title = fill(l.recordedValue, { value: token });
  if (name === "Status" || name === "Verdict") {
    return <Mark token={token} label={statusLabel(l, token)} ground={false} title={title} />;
  }
  return (
    <span title={title}>{name === "Track" ? trackLabel(l, token) : phaseLabel(l, token)}</span>
  );
}
