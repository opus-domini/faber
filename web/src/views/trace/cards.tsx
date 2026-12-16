import { Link } from "@tanstack/react-router";
import type { Spec } from "../../api.gen";
import { ClampToggle, useClamp } from "../../components/clamp";
import { Inline } from "../../components/inline";
import { Mark } from "../../components/mark";
import type { Check, Judgement } from "../../domain/chain";
import { stateOf } from "../../domain/checklist";
import { milestoneOf, shortRevision } from "../../domain/facts";
import { fill, useLabels } from "../../i18n/labels";
import type { SpecParams } from "../../spec/context";
import { LineLink } from "../../spec/line-link";
import { StateChip } from "../../spec/marks";
import type { Nested } from "../../spec/nested";
import { Lists } from "../../spec/record-content";
import { Timeline } from "../../spec/timeline";

// CheckCard is an item of the plan that declares the criterion: its mark, its
// milestone, its text with the lists under it, and its evidence entries in
// record order.
export function CheckCard({
  spec,
  params,
  check,
  lists,
}: {
  spec: Spec;
  params: SpecParams;
  check: Check;
  lists: Nested | undefined;
}) {
  const l = useLabels();
  const { item, entries } = check;
  const plan = spec.records.plan;
  const milestone = milestoneOf(item.id);
  const title = plan.milestones.find((m) => m.id === milestone)?.text ?? "";
  const state = stateOf(item, plan.items, spec.summary.reopenings);
  return (
    <article className="rounded-control border border-line" data-check={item.id}>
      <div className="space-y-1.5 px-3 py-2.5">
        <div className="flex items-center gap-2">
          <span className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
            <Link
              to="/specs/$month/$day/plan"
              params={params}
              search={{ m: milestone, item: item.id }}
              id={`trace-check-${item.id}`}
              className="inline-flex min-h-target items-center font-mono text-sm font-semibold text-accent hover:underline desk:min-h-0"
              translate="no"
            >
              {item.id}
            </Link>
            <StateChip state={state} />
          </span>
          <LineLink params={params} record="plan" line={item.line} />
        </div>
        <p className="text-xs break-words text-muted">
          <code>{milestone}</code> ·{" "}
          <span data-written="">
            <Inline text={title} />
          </span>
        </p>
        <p className="text-sm break-words" data-written="">
          <Inline text={item.text} />
        </p>
        <Lists lists={lists} className="mt-1" />
      </div>
      <div className="border-t border-line px-3 py-2.5">
        {entries.length === 0 ? (
          <p className="text-sm text-muted" data-no-entry="">
            {l.noEntryForItem}
          </p>
        ) : (
          <Timeline entries={entries} item={item.id} params={params} />
        )}
      </div>
    </article>
  );
}

// JudgementCard is the result one evaluation gave the criterion, with the
// verdict and the revision of that evaluation and its explanation with the
// lists under it. The latest judgement is whole; an earlier one shows its first
// three lines and the rest on request.
export function JudgementCard({
  params,
  judgement,
  lists,
  whole,
}: {
  params: SpecParams;
  judgement: Judgement;
  lists: Nested | undefined;
  whole: boolean;
}) {
  const l = useLabels();
  const clamp = useClamp<HTMLDivElement>(whole);
  const { evaluation, number, result } = judgement;
  return (
    <article
      className="space-y-1.5 rounded-control border border-line px-3 py-2.5"
      data-judgement={number}
      data-result={result.status}
    >
      <div className="flex items-center gap-2">
        <span className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
          <Mark token={result.status} />
          {judgement.latest && (
            <span className="text-sm font-semibold text-accent" data-latest="">
              {l.latest}
            </span>
          )}
        </span>
        <LineLink
          params={params}
          record="review"
          line={result.line}
          id={`trace-result-${number}`}
        />
      </div>
      <p className="flex flex-wrap items-center gap-x-2 text-sm text-muted">
        <span className="flex min-w-0 items-center gap-x-2">
          <span className="whitespace-nowrap">{fill(l.evaluation, { n: number })}</span>
          <code className="min-w-0 truncate" title={evaluation.revision}>
            {shortRevision(evaluation.revision)}
          </code>
        </span>
        <span data-verdict={evaluation.verdict}>
          <Mark token={evaluation.verdict} ground={false} />
        </span>
      </p>
      {(result.text || lists) && (
        <div className={clamp.className} ref={clamp.ref}>
          {result.text && (
            <p className="text-sm break-words" data-written="">
              <Inline text={result.text} />
            </p>
          )}
          <Lists lists={lists} className="mt-1" />
        </div>
      )}
      {clamp.offered && <ClampToggle clamp={clamp} less={l.showLess} more={l.showWholeJudgement} />}
    </article>
  );
}
