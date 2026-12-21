import { Link } from "@tanstack/react-router";
import type { Result } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { Heading } from "../../components/panel";
import { locks } from "../../domain/facts";
import { sinceOf, type Since as Comparison } from "../../domain/verdicts";
import { fill, useLabels } from "../../i18n/labels";
import { useNavigation } from "../../navigation/place";
import { ExitLabel, exitLink } from "../../spec/exit";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Status } from "../../spec/marks";
import { Proof } from "../../spec/proof";
import type { Chosen } from "./selection";

// Since says what changed after the evaluation completed before this one: how
// many findings were resolved and raised, and each criterion whose status
// changed, with what both evaluations wrote of it.
export function Since({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const since = sinceOf(chosen.spec, chosen.index);
  if (!since) return null;
  const { before, changed, kept, resolved, raised } = since;
  return (
    <section aria-labelledby="review-since" className="space-y-2" data-since={before.evaluation.id}>
      <Heading id="review-since" title={fill(l.since, { id: before.evaluation.id })} />
      <p className="text-sm text-muted" data-since-counts="">
        {[
          fill(l.findingsChanged, { resolved: resolved.length, raised: raised.length }),
          fill(l.criteriaChanged, { changed: changed.length, kept }),
        ].join(" · ")}
      </p>
      {changed.length > 0 && (
        <ul className="divide-y divide-line rounded-control border border-line">
          {changed.map((each) => (
            <li key={each.id}>
              <Changed chosen={chosen} since={since} {...each} />
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

// Back opens the row again for the link that left it.
function Changed({
  chosen,
  since,
  id,
  was,
  now,
}: {
  chosen: Chosen;
  since: Comparison;
  id: string;
  was: Result | undefined;
  now: Result;
}) {
  const l = useLabels();
  const { returnFocus } = useNavigation();
  const origin = `since-${id}`;
  const criterion = chosen.spec.records.requirements.criteria.find((c) => c.id === id);
  return (
    <details
      className="group/changed"
      open={returnFocus.includes(origin)}
      data-changed={id}
      data-change={`${was?.status ?? ""} ${now.status}`}
    >
      <summary className="flex min-h-target cursor-pointer list-none flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2 text-sm hover:bg-hover">
        <span className="text-muted group-open/changed:rotate-90">
          <Icon name="chevron-right" />
        </span>
        <DeclarationPill id={id} size="sm" />
        <span className="min-w-0 flex-1 basis-40 break-words" data-written="">
          {criterion && <Inline text={criterion.text} />}
        </span>
        <span className="flex items-center gap-1.5">
          {was ? <Status token={was.status} ground={false} /> : l.notJudged}
          <span aria-hidden="true">→</span>
          <Status token={now.status} ground={false} />
        </span>
      </summary>
      <dl className="space-y-3 border-t border-line px-3 py-3 text-sm @xl:pl-10">
        {was && (
          <Judged
            chosen={chosen}
            origin={`${origin}-was`}
            id={since.before.evaluation.id}
            result={was}
          />
        )}
        <Judged chosen={chosen} origin={`${origin}-now`} id={chosen.evaluation.id} result={now} />
      </dl>
      {!locks(chosen.spec).trace && (
        <p className="flex justify-end px-3 pb-2">
          <Link
            to="/specs/$month/$day/trace"
            params={chosen.params}
            search={{ ac: id }}
            id={`review-trace-${origin}`}
            className={exitLink}
          >
            <ExitLabel id={id}>{l.trace}</ExitLabel>
          </Link>
        </p>
      )}
    </details>
  );
}

function Judged({
  chosen,
  origin,
  id,
  result,
}: {
  chosen: Chosen;
  origin: string;
  id: string;
  result: Result;
}) {
  return (
    <div className="grid grid-cols-1 gap-x-4 gap-y-1 @xl:grid-cols-[8rem_minmax(0,1fr)]">
      <dt className="flex flex-wrap items-center gap-x-3 @xl:flex-col @xl:items-start">
        <code translate="no">{id}</code>
        <Status token={result.status} ground={false} />
        <LineLink id={`${origin}-line`} params={chosen.params} record="review" line={result.line} />
      </dt>
      <dd className="min-w-0 break-words" data-written="">
        <Proof origin={origin} text={result.text} sources={result.sources} params={chosen.params} />
      </dd>
    </div>
  );
}
