import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Evaluation, Finding } from "../../api.gen";
import { fatesOf, findingsAt } from "../../domain/verdicts";
import { count, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { Severity } from "../../spec/marks";
import { More, NamedRow, RowList, rowLink, useFold } from "../../spec/named-rows";
import { Part } from "../../spec/part";
import { FateLabel } from "./findings";
import type { Chosen } from "./selection";

// Up to this many findings with one fate show, and the others on request.
const first = 8;

// isAboutFindings tells whether an evaluation raised a finding, decided about one
// or left one open.
export function isAboutFindings({ raised, open, decisions }: Evaluation) {
  return raised.length + open.length + decisions.length > 0;
}

interface Group {
  key: string;
  // What the findings of the group share, and whether some of it still waits.
  label: ReactNode;
  open: boolean;
  findings: Finding[];
}

// NewFindings are what the evaluation raised, by where each stands now.
export function NewFindings({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { spec, evaluation } = chosen;
  const groups = fatesOf(spec, findingsAt(spec, evaluation).raised).map((fate) => ({
    key: fate.evaluation ?? fate.state,
    label: <FateLabel fate={fate} />,
    open: fate.state !== "resolved",
    findings: fate.findings,
  }));
  return <Groups chosen={chosen} title={l.newFindings} step="raised" groups={groups} />;
}

// EarlierFindings are what the evaluation decided about the ones before it: what
// it left open, by where that stands now, and what it resolved.
export function EarlierFindings({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const { spec, evaluation } = chosen;
  const { kept, resolved } = findingsAt(spec, evaluation);
  const left = fatesOf(spec, kept).map((fate) => ({
    key: `kept-${fate.evaluation ?? fate.state}`,
    label: fate.evaluation ? (
      <Phrase
        label={count(l, "leftOpen", fate.findings.length)}
        values={{ id: <code translate="no">{fate.evaluation}</code> }}
      />
    ) : (
      <FateLabel fate={fate} />
    ),
    open: fate.state !== "resolved",
    findings: fate.findings,
  }));
  const here = fatesOf(spec, resolved).flatMap(({ findings }) => findings);
  const groups = [
    ...left,
    ...(here.length > 0
      ? [
          {
            key: "resolved",
            label: count(l, "resolvedHere", here.length),
            open: false,
            findings: here,
          },
        ]
      : []),
  ];
  return <Groups chosen={chosen} title={l.earlierFindings} step="decided" groups={groups} />;
}

// Groups says what the findings share once: beside the title when all of them
// share it, or over each group.
function Groups({
  chosen,
  title,
  step,
  groups,
}: {
  chosen: Chosen;
  title: string;
  step: "raised" | "decided";
  groups: Group[];
}) {
  if (groups.length === 0) return null;
  const only = groups.length === 1 ? groups[0]! : undefined;
  return (
    <Part
      icon={step === "raised" ? "flag" : groups.some(({ open }) => open) ? "circle" : "check"}
      title={title}
      aside={
        only && (
          <span className={`[&_code]:text-xs ${only.open ? "text-ink" : ""}`}>{only.label}</span>
        )
      }
      step={step}
    >
      {groups.map((group) => (
        <div key={group.key} className="space-y-2" data-group={group.key}>
          {!only && (
            <h5 className={`text-xs font-semibold ${group.open ? "text-ink" : "text-muted"}`}>
              {group.label}
            </h5>
          )}
          <Rows chosen={chosen} group={group} />
        </div>
      ))}
    </Part>
  );
}

function Rows({ chosen, group: { key, findings } }: { chosen: Chosen; group: Group }) {
  const { params } = chosen;
  const dom = (id: string) => `review-to-${id}`;
  const fold = useFold(findings, first, ({ id }, focus) => focus === dom(id));
  return (
    <RowList more={<More id={`review-${key}-toggle`} fold={fold} />}>
      {fold.shown.map((finding) => (
        <NamedRow
          key={finding.id}
          title={finding.title}
          end={<Severity finding={finding} size="sm" />}
          link={
            <Link
              to="/specs/$month/$day/review"
              params={params}
              search={{ finding: finding.id }}
              resetScroll={false}
              id={dom(finding.id)}
              className={rowLink}
            >
              <span className="relative">{finding.id}</span>
            </Link>
          }
          data-finding={finding.id}
        />
      ))}
    </RowList>
  );
}
