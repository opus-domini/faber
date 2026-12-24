import { Link, useLocation } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Around } from "../../spec/around";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText, selectableRow } from "../../components/layout";
import { judgementOf } from "../../domain/verdicts";
import { useLabels } from "../../i18n/labels";
import { useReveal } from "../../navigation/place";
import type { TraceSearch } from "../../navigation/search";
import { useSpec } from "../../spec/context";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, ResultIcon } from "../../spec/marks";

// Rows is the list of a kind of declaration, one row for each. A row that a
// link of another view or the arrows of the thread chose, or that the view
// itself opened, is brought into sight beside its thread. A choice made in the
// panel of the list, of a row or of a kind, leaves the page where it is.
export function Rows({
  opened,
  implicit,
  children,
}: {
  // The DOM ID of the opened row.
  opened: string | undefined;
  implicit: boolean;
  children: ReactNode;
}) {
  const fromList = useLocation({ select: (location) => location.state.fromList });
  useReveal(fromList ? undefined : opened, "center", implicit);
  return <ul className="@container space-y-0.5 p-1.5">{children}</ul>;
}

// Row is a declaration in the list of its kind: its ID and its text, with a
// mark at the end of the line and a note under the text. The ID stands over the
// text where the list is narrow.
export function Row({
  id,
  dom,
  search,
  chosenAs,
  mark,
  note,
  children,
  ...data
}: {
  id: string;
  dom: string;
  search: TraceSearch;
  chosenAs: "" | "first" | undefined;
  mark?: ReactNode;
  note?: ReactNode;
  children: ReactNode;
  [name: `data-${string}`]: string;
}) {
  const { params } = useSpec();
  return (
    <li>
      <Link
        to="/specs/$month/$day/trace"
        params={params}
        search={search}
        state={{ fromList: true }}
        resetScroll={false}
        id={dom}
        className={`${selectableRow} desk:min-h-9`}
        data-chosen={chosenAs}
        {...data}
      >
        <span className="grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)_auto] items-center gap-x-2.5 self-center @min-[22rem]:grid-cols-[3.25rem_minmax(0,1fr)_auto] @min-[22rem]:items-baseline">
          <code className="text-xs font-semibold" translate="no">
            {id}
          </code>
          {mark && <span className="@min-[22rem]:col-start-3 @min-[22rem]:self-start">{mark}</span>}
          <span className="col-span-2 row-start-2 min-w-0 @min-[22rem]:col-span-1 @min-[22rem]:col-start-2 @min-[22rem]:row-start-1">
            <span className={rowText}>{children}</span>
            {note && <span className="mt-0.5 block text-xs text-muted">{note}</span>}
          </span>
        </span>
        <span className="self-center text-muted desk:hidden">
          <Icon name="chevron-right" />
        </span>
      </Link>
    </li>
  );
}

// Thread is the detail of the Trace: a declaration at its head, with the way to
// the ones beside it in the list, then the parts that the records hold of it.
export function Thread({
  id,
  kind,
  line,
  lineId,
  ids,
  searchOf,
  children,
  parts,
  ...data
}: {
  id: string;
  kind: string;
  line: number;
  lineId: string;
  // The declarations of the list, in its order.
  ids: string[];
  searchOf: (id: string) => TraceSearch;
  children: ReactNode;
  parts: ReactNode;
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
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm desk:min-h-7">
          <h3 id="trace-thread" className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <DeclarationPill id={id} />
            <span className="caps-middle font-normal text-muted">{kind}</span>
          </h3>
          <LineLink params={params} record="requirements" line={line} id={lineId} bare />
          <Around
            origin="trace"
            ids={ids}
            id={id}
            linkTo={(other) => ({
              to: "/specs/$month/$day/trace",
              params,
              search: searchOf(other),
            })}
          />
        </div>
        {children}
      </header>
      {/* The parts start afresh with each declaration, and the head keeps the
          focus of the arrow that led to it. */}
      <div key={id} className="@container px-4 pt-4">
        {parts}
      </div>
    </article>
  );
}

// Relations pairs each relation of the declaration with what it joins to it.
export function Relations({ children }: { children: ReactNode }) {
  return (
    <dl className="grid items-baseline gap-x-5 gap-y-3 text-sm @2xl:grid-cols-[auto_minmax(0,1fr)]">
      {children}
    </dl>
  );
}

export function Relation({
  label,
  data,
  children,
}: {
  label: ReactNode;
  data: string;
  children: ReactNode;
}) {
  return (
    <>
      <dt className="text-muted">{label}</dt>
      <dd className="min-w-0 space-y-3" data-relation={data}>
        {children}
      </dd>
    </>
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
  text: string;
  // The thread of the declaration, when it has one.
  search?: TraceSearch;
  children?: ReactNode;
}) {
  const { params } = useSpec();
  const pill = <DeclarationPill id={id} size="sm" />;
  return (
    <li
      className="grid grid-cols-[minmax(0,1fr)_auto] items-baseline gap-x-3 gap-y-1.5 text-sm @lg:grid-cols-[4.5rem_minmax(0,1fr)_auto]"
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
      <span
        className="col-span-2 row-start-2 min-w-0 break-words @lg:col-span-1 @lg:col-start-2 @lg:row-start-1"
        data-written=""
      >
        <Inline text={text} />
      </span>
      <LineLink params={params} record="requirements" line={line} id={`trace-rule-${id}`} bare />
      {children && <div className="col-span-2 min-w-0 @lg:col-start-2">{children}</div>}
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
            {latest && <ResultIcon evaluation={latest.id} word={judgementOf(spec, id)?.word} />}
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
