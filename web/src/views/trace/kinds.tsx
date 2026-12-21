import { Link } from "@tanstack/react-router";
import type { Spec } from "../../api.gen";
import { Segments, segment } from "../../components/segments";
import { linksOf, type LinkCount } from "../../domain/links";
import { fill, useLabels, type Labels } from "../../i18n/labels";
import type { SpecParams } from "../../spec/context";
import type { Kind } from "./selection";

const words: Record<Kind, keyof Labels> = {
  goals: "goalsTitle",
  criteria: "criteria",
  risks: "risks",
  impacts: "impacts",
};

// Kinds chooses what to trace. A kind the requirements do not declare is left
// out, but for the impacts, which a record can also declare to be none, and
// the one the address asked for.
export function Kinds({ spec, params, kind }: { spec: Spec; params: SpecParams; kind: Kind }) {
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
  return (
    <Segments label={l.whatToTrace} data="kind">
      {kinds.map((each) => (
        <Link
          key={each}
          to="/specs/$month/$day/trace"
          params={params}
          search={each === "criteria" ? {} : { group: each }}
          resetScroll={false}
          id={`trace-show-${each}`}
          activeOptions={{ exact: true, includeSearch: true }}
          aria-current={each === kind ? "true" : undefined}
          className={segment}
          data-chosen={each === kind ? "" : undefined}
        >
          {l[words[each]]} <b data-kind-count="">{counts[each]}</b>
        </Link>
      ))}
    </Segments>
  );
}

// LinkCounts says how whole the thread is: for each link between the records,
// how many declarations have it. The links that a review judges stand apart
// from those that only give context.
export function LinkCounts({ spec }: { spec: Spec }) {
  const l = useLabels();
  const { judged, context } = linksOf(spec);
  const latest = spec.records.review.evaluations[spec.summary.latest]?.id ?? "";
  const row = (title: string, counts: LinkCount[], data: string) =>
    counts.length > 0 && (
      <div className="grid gap-x-4 gap-y-1 trio:grid-cols-[10rem_minmax(0,1fr)]" data-links={data}>
        <dt className="text-xs/5 font-semibold tracking-wider text-muted uppercase">{title}</dt>
        <dd>
          <ul className="flex flex-wrap gap-x-5 gap-y-1">
            {counts.map(({ link, n, total }) => (
              <li key={link} data-link={link}>
                <span className="text-muted">
                  {link === "criteriaPassing" ? fill(l.criteriaPassing, { id: latest }) : l[link]}
                </span>{" "}
                <b className="font-semibold whitespace-nowrap">
                  {fill(l.itemsMarked, { marked: n, total })}
                </b>
              </li>
            ))}
          </ul>
        </dd>
      </div>
    );
  return (
    <dl
      className="space-y-2 rounded-panel border border-line bg-panel px-4 py-3 text-sm"
      data-link-counts=""
    >
      {row(l.judgementChain, judged, "judged")}
      {row(l.contextLinks, context, "context")}
    </dl>
  );
}
