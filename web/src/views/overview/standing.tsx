import { Link } from "@tanstack/react-router";
import type { Evaluation } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { Panel } from "../../components/panel";
import { lookOf, toneClass } from "../../components/states";
import { locks, standing } from "../../domain/facts";
import { count, fill, useLabels, type Labels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { statusLabel } from "../../i18n/status";
import { useSpec, type SpecParams } from "../../spec/context";
import { Severity } from "../../spec/marks";
import { Revision, overviewRow } from "./rows";

function lead(l: Labels, verdict: string) {
  switch (verdict) {
    case "APPROVED":
      return l.approves;
    case "CHANGES_REQUESTED":
      return l.asksForChanges;
    case "BLOCKED":
      return l.isBlocked;
    default:
      return <Phrase label={l.gives} values={{ verdict: <span translate="no">{verdict}</span> }} />;
  }
}

// Standing is the sentence on the latest completed evaluation, in the tone of
// its verdict, and the evaluation pending after it apart, in grey.
export function Standing() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { latest, pending } = standing(spec);
  const traced = spec.summary.plan && !locks(spec).trace;
  if (!latest && !pending) {
    return (
      <p
        className={`flex items-center gap-2 rounded-panel px-4 py-2.5 ${toneClass.grey}`}
        data-standing="none"
        data-tone="grey"
      >
        <Icon name="circle" />
        {l.noEvaluationYet}
      </p>
    );
  }
  return (
    <div className="space-y-2">
      {latest && (
        <Sentence
          tone={lookOf(latest.evaluation.verdict).tone}
          icon={lookOf(latest.evaluation.verdict).icon}
          data="latest"
          params={params}
          evaluation={latest.evaluation}
        >
          <b>{lead(l, latest.evaluation.verdict)}</b>{" "}
          <Phrase
            label={l.evaluationRead}
            values={{
              n: latest.number,
              revision: <Revision revision={latest.evaluation.revision} />,
            }}
          />{" "}
          {latest.evaluation.open.length === 0
            ? l.leftNoFinding
            : latest.evaluation.open.length === 1
              ? l.leftOneFinding
              : fill(l.leftFindings, { n: latest.evaluation.open.length })}{" "}
          {latest.failing.length === 0 ? (
            l.noCriterionFails
          ) : (
            <>
              {fill(latest.failing.length === 1 ? l.criterionFails : l.criteriaFail, {
                n: latest.failing.length,
                total: latest.evaluation.results.length,
              })}{" "}
              {latest.failing.map((result) =>
                traced ? (
                  <Link
                    key={result.id}
                    id={`overview-failing-${result.id}`}
                    to="/specs/$month/$day/trace"
                    params={params}
                    search={{ ac: result.id }}
                    className="mr-2 inline-flex min-h-target items-center gap-1 underline-offset-4 hover:underline desk:min-h-0"
                    data-failing={result.id}
                  >
                    <code>{result.id}</code>
                    <span>{statusLabel(l, result.status)}</span>
                  </Link>
                ) : (
                  <span
                    key={result.id}
                    className="mr-2 inline-flex items-center gap-1"
                    data-failing={result.id}
                  >
                    <code>{result.id}</code>
                    <span>{statusLabel(l, result.status)}</span>
                  </span>
                ),
              )}
            </>
          )}
        </Sentence>
      )}
      {pending && (
        <Sentence
          tone="grey"
          icon="circle"
          data="pending"
          params={params}
          evaluation={pending.evaluation}
        >
          <Phrase
            label={l.pendingAt}
            values={{
              n: pending.number,
              revision: <Revision revision={pending.evaluation.revision} />,
            }}
          />
        </Sentence>
      )}
    </div>
  );
}

function Sentence({
  tone,
  icon,
  data,
  params,
  evaluation,
  children,
}: {
  tone: keyof typeof toneClass;
  icon: Parameters<typeof Icon>[0]["name"];
  data: string;
  params: SpecParams;
  evaluation: Evaluation;
  children: React.ReactNode;
}) {
  const l = useLabels();
  return (
    <div
      className={`flex flex-wrap items-start gap-x-3 gap-y-1 rounded-panel px-4 py-2.5 ${toneClass[tone]}`}
      data-standing={data}
      data-tone={tone}
    >
      <span className="mt-1">
        <Icon name={icon} />
      </span>
      <p className="min-w-0 flex-1">{children}</p>
      <Link
        to="/specs/$month/$day/review"
        params={params}
        search={{ rv: evaluation.id }}
        id={`overview-standing-${data}`}
        className="flex min-h-target w-full items-center pl-7 font-medium text-accent desk:min-h-6 desk:w-auto desk:pl-0"
      >
        {l.openTheReview}
      </Link>
    </div>
  );
}

// OpenFindings lists the findings the latest completed evaluation left open,
// before the purpose.
export function OpenFindings() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { latest } = standing(spec);
  if (!latest || latest.evaluation.open.length === 0) {
    return null;
  }
  const findings = spec.records.review.findings;
  return (
    <Panel
      title={l.openAtLatest}
      aside={count(l, "findings", latest.evaluation.open.length)}
      id="overview-open"
    >
      <ul className="divide-y divide-line" data-open-findings="">
        {latest.evaluation.open.map((id) => {
          const finding = findings.find((f) => f.id === id);
          return (
            <li key={id}>
              <Link
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: latest.evaluation.id, finding: id }}
                id={`overview-finding-${id}`}
                className={overviewRow}
                data-finding={id}
              >
                <code className="w-20 shrink-0 text-sm text-accent">{id}</code>
                {finding && <Severity token={finding.severity} />}
                <span className={`min-w-0 flex-1 ${rowText}`} data-written="">
                  {finding && <Inline text={finding.title} />}
                </span>
              </Link>
            </li>
          );
        })}
      </ul>
    </Panel>
  );
}
