import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Inline } from "../../components/inline";
import { latestResult } from "../../domain/checklist";
import type { RecordKind } from "../../domain/facts";
import { useLabels } from "../../i18n/labels";
import type { TraceSearch } from "../../navigation/search";
import { useSpec } from "../../spec/context";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, ResultIcon } from "../../spec/marks";

// Thread is the detail of the Trace: a declaration at its head, then one
// section for each record that holds a part of it.
export function Thread({
  id,
  kind,
  line,
  lineId,
  steps,
  children,
  sections,
  ...data
}: {
  id: string;
  kind: string;
  line: number;
  lineId: string;
  // The way to the declarations beside this one.
  steps?: ReactNode;
  children: ReactNode;
  sections: ReactNode;
  [name: `data-${string}`]: string;
}) {
  const { params } = useSpec();
  return (
    <article
      className="overflow-clip rounded-panel border border-line bg-panel"
      aria-labelledby="trace-thread"
      data-panel="trace-thread"
      {...data}
    >
      <header className="space-y-2 border-b border-line px-4 py-3">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
          <h3 id="trace-thread" className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <DeclarationPill id={id} />
            <span className="caps-middle font-normal text-muted">{kind}</span>
          </h3>
          <LineLink params={params} record="requirements" line={line} id={lineId} />
          {steps && <span className="ml-auto hidden items-center gap-3 desk:flex">{steps}</span>}
        </div>
        {children}
      </header>
      <div className="@container divide-y divide-line px-4">{sections}</div>
    </article>
  );
}

// Part is what one record says of the declaration, with the name of the record
// beside it, or over it where the thread is narrow.
export function Part({
  record,
  title,
  children,
  step,
}: {
  record: RecordKind;
  title: string;
  children: ReactNode;
  step: string;
}) {
  const id = `trace-part-${step}`;
  return (
    <section
      aria-labelledby={id}
      className="grid gap-x-6 gap-y-3 py-4 @2xl:grid-cols-[8.5rem_minmax(0,1fr)]"
      data-step={step}
    >
      <h4 id={id} className="flex flex-wrap items-baseline gap-x-2 @2xl:block">
        <code className="block text-xs/5 font-semibold" translate="no">
          {record}.md
        </code>
        <span className="block text-sm/5 font-normal text-muted">{title}</span>
      </h4>
      <div className="min-w-0 space-y-4">{children}</div>
    </section>
  );
}

// Links is a group of declarations that a relation joins to this one.
export function Links({
  title,
  children,
  data,
}: {
  title: string;
  children: ReactNode;
  data: string;
}) {
  return (
    <div className="space-y-2" data-relation={data}>
      <h5 className="text-sm font-semibold">{title}</h5>
      <ul className="space-y-3">{children}</ul>
    </div>
  );
}

// Declaration is a row for a declaration of the requirements: its ID, its text
// and its line, with what the caller says of it under the text.
export function Declaration({
  id,
  line,
  text,
  search,
  children,
}: {
  id: string;
  line: number;
  text: ReactNode;
  // The thread of the declaration, when it has one.
  search?: TraceSearch;
  children?: ReactNode;
}) {
  const { params } = useSpec();
  const pill = <DeclarationPill id={id} size="sm" />;
  return (
    <li
      className="grid grid-cols-[4.5rem_minmax(0,1fr)_auto] gap-x-3 gap-y-1.5 text-sm"
      data-declaration={id}
    >
      <span>
        {search ? (
          <Link
            to="/specs/$month/$day/trace"
            params={params}
            search={search}
            id={`trace-to-${id}`}
            className="inline-flex min-h-target items-center rounded-control hover:underline desk:min-h-0"
          >
            {pill}
          </Link>
        ) : (
          pill
        )}
      </span>
      <span className="min-w-0 break-words" data-written="">
        {text}
      </span>
      <span>
        <LineLink params={params} record="requirements" line={line} id={`trace-rule-${id}`} bare />
      </span>
      {children && <div className="col-span-2 col-start-2 min-w-0">{children}</div>}
    </li>
  );
}

// CriterionLinks lead to the thread of each criterion, with its latest result.
export function CriterionLinks({ ids, origin }: { ids: string[]; origin: string }) {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const latest = spec.records.review.evaluations[spec.summary.latest];
  return (
    <ul className="space-y-1.5">
      {ids.map((id) => {
        const criterion = spec.records.requirements.criteria.find((each) => each.id === id);
        const row = "flex min-h-target items-start gap-2 rounded-control text-ink desk:min-h-0";
        const cells = (
          <>
            {latest && (
              <ResultIcon evaluation={latest.id} status={latestResult(spec, id)?.status} />
            )}
            <DeclarationPill id={id} size="sm" />
            <span className="min-w-0 flex-1 break-words group-hover:underline" data-written="">
              {criterion ? <Inline text={criterion.text} /> : l.notDeclared}
            </span>
          </>
        );
        return (
          <li key={id} data-criterion-link={id}>
            {criterion && spec.summary.plan ? (
              <Link
                to="/specs/$month/$day/trace"
                params={params}
                search={{ ac: id }}
                id={`trace-${origin}-to-${id}`}
                className={`group ${row}`}
              >
                {cells}
              </Link>
            ) : (
              <span className={row}>{cells}</span>
            )}
          </li>
        );
      })}
    </ul>
  );
}
