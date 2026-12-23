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
  Branch: "planBranch",
};

// RecordFacts names the fields of a strip in the language of the interface.
// The words that Faber writes follow it, and any other value stays as written.
// A file keeps the status of its last decision after an edit, so the state of
// the approval takes its place, and the title tells what the file says.
export function RecordFacts({
  targets: { facts, links },
  approval,
  children,
}: {
  targets: FactTargets;
  approval?: string;
  children?: ReactNode;
}) {
  const l = useLabels();
  return (
    <>
      {facts.map(({ name, label, word }) => (
        <Fragment key={name}>
          {createPortal(l[names[name]], label)}
          {word &&
            createPortal(
              <Word
                name={name}
                token={(name === "Status" && approval) || word.token}
                written={word.token}
              />,
              word.slot,
            )}
        </Fragment>
      ))}
      {children && createPortal(children, links)}
    </>
  );
}

// A status and a verdict say themselves with their word and their icon, and
// only the verdict is a judgement with a color.
function Word({ name, token, written }: { name: FieldName; token: string; written: string }) {
  const l = useLabels();
  const title = fill(l.recordedValue, { value: written });
  if (name === "Status" || name === "Verdict") {
    return <Mark token={token} label={statusLabel(l, token)} ground={false} title={title} />;
  }
  return (
    <span title={title}>{name === "Track" ? trackLabel(l, token) : phaseLabel(l, token)}</span>
  );
}
