import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Spec } from "../../api.gen";
import { coverageOf, type Coverage, type Kind } from "../../domain/links";
import { fill, useLabels, type Labels } from "../../i18n/labels";
import type { SpecParams } from "../../spec/context";

const words: Record<Kind, keyof Labels> = {
  goals: "goalsTitle",
  criteria: "criteria",
  risks: "risks",
  impacts: "impacts",
};

// KindPanel is the list of the Trace, and its head chooses the kind that it
// lists. Every choice is a name and a count, so none weighs more than another,
// and it stays drawn and in its place from kind to kind, so the one that was
// pressed keeps the focus and stays in sight. A kind the requirements do not declare is left out, but for the
// impacts, which a record can also declare to be none, and the one the address
// asked for.
export function KindPanel({
  spec,
  params,
  kind,
  children,
}: {
  spec: Spec;
  params: SpecParams;
  kind: Kind;
  children: ReactNode;
}) {
  const l = useLabels();
  const { criteria, impacts, scope } = spec.records.requirements;
  const counts: Record<Kind, number> = {
    goals: scope.filter((item) => item.kind === "G").length,
    criteria: criteria.length,
    risks: scope.filter((item) => item.kind === "RISK").length,
    impacts: impacts.length,
  };
  const kinds = (Object.keys(words) as Kind[]).filter(
    (each) =>
      each === kind ||
      each === "impacts" ||
      (counts[each] > 0 && (each !== "criteria" || spec.summary.plan)),
  );
  const choice = (each: Kind) => {
    const coverage = coverageOf(spec, each);
    return (
      <li key={each} className="min-w-0">
        <Link
          to="/specs/$month/$day/trace"
          params={params}
          search={each === "criteria" ? {} : { group: each }}
          state={{ fromList: true }}
          resetScroll={false}
          id={`trace-show-${each}`}
          activeOptions={{ exact: true, includeSearch: true }}
          aria-current={each === kind ? "true" : undefined}
          title={coverage && Object.values(wordsOf(coverage, l)).join(" ")}
          className={`flex min-h-13 flex-col items-center justify-center border-y-2 border-transparent text-xs font-medium whitespace-nowrap @min-[23rem]:flex-row @min-[23rem]:gap-1.5 @min-[23rem]:text-sm ${
            each === kind ? "border-b-accent text-accent" : "text-muted hover:text-ink"
          }`}
        >
          <span className="caps-middle">{l[words[each]]}</span>{" "}
          <b className={`text-sm font-semibold caps-middle ${each === kind ? "" : "text-ink"}`}>
            {counts[each]}
          </b>
        </Link>
      </li>
    );
  };
  return (
    <section
      className="@container overflow-clip rounded-panel border border-line bg-panel"
      aria-labelledby="trace-list"
      data-panel="trace-list"
    >
      <h3 id="trace-list" className="sr-only">
        {l[words[kind]]}
      </h3>
      <nav aria-label={l.whatToTrace} className="border-b border-line px-1.5" data-segments="kind">
        <ul className="-mb-px grid auto-cols-fr grid-flow-col">{kinds.map(choice)}</ul>
      </nav>
      {children}
    </section>
  );
}

// wordsOf says how many declarations of a kind are linked, and to what.
function wordsOf({ link, n, total }: Coverage, l: Labels) {
  return {
    share: n === total && total > 1 ? l.all : fill(l.someOf, { n, total }),
    link: l[link],
  };
}

// Linked opens the list with how many of its declarations are linked, what
// else the records leave open, and the filter of the list at its end, or under
// the words that leave it no room. A share that is not whole is in ink. On one
// line the bar is as high with a filter as without, so the list stays in place
// from kind to kind.
export function Linked({
  spec,
  kind,
  filter,
  children,
}: {
  spec: Spec;
  kind: Kind;
  filter?: ReactNode;
  // What else the records leave open. It takes the width that the share and the
  // filter leave, and wraps there.
  children?: ReactNode;
}) {
  const l = useLabels();
  const coverage = coverageOf(spec, kind);
  const said = coverage && wordsOf(coverage, l);
  if (!said && !filter && !children) return null;
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-2 border-b border-line px-4 py-2 desk:min-h-14 desk:py-1.5">
      <div className={`flex-auto text-sm text-muted ${children ? "min-w-48" : "min-w-0"}`}>
        {said && (
          <p data-link={coverage.link}>
            <span className={coverage.n === coverage.total ? "" : "font-semibold text-ink"}>
              {said.share}
            </span>{" "}
            {said.link}
          </p>
        )}
        {children && <div className="w-0 min-w-full">{children}</div>}
      </div>
      {filter}
    </div>
  );
}
