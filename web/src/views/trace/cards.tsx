import { Link } from "@tanstack/react-router";
import type { Event, Item } from "../../api.gen";
import { Inline } from "../../components/inline";
import type { Check, Judgement } from "../../domain/chain";
import { stateOf } from "../../domain/checklist";
import { milestoneOf } from "../../domain/facts";
import { findingsOf, wordsAcross } from "../../domain/entries";
import { count, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { statusLabel } from "../../i18n/status";
import { useSpec } from "../../spec/context";
import { EntryHistory } from "../../spec/entry-history";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, Phase, StateWord, Status, Verdict } from "../../spec/marks";
import type { Nested } from "../../spec/nested";
import { Proof } from "../../spec/proof";
import { ItemContent } from "../../spec/record-content";

// Words counts the entries that use each word about the items.
export function Words({ entries, items }: { entries: Event[]; items: Item[] }) {
  const l = useLabels();
  const ids = items.map(({ id }) => id);
  return (
    entries.length > 0 && (
      <span className="text-muted" data-words="">
        {wordsAcross(entries, ids)
          .map(({ word, count: n }) => `${n} ${statusLabel(l, word)}`)
          .join(" · ")}
      </span>
    )
  );
}

// CheckCard is an item of the plan that declares the criterion: its milestone,
// its text with the details under it, and the other criteria it validates.
export function CheckCard({
  item,
  criterion,
  details,
}: {
  item: Item;
  criterion: string;
  details: Nested | undefined;
}) {
  const l = useLabels();
  const { data: spec, params } = useSpec();
  const milestone = milestoneOf(item.id);
  const title = spec.records.plan.milestones.find((m) => m.id === milestone)?.text ?? "";
  return (
    <article className="rounded-control border border-line px-3 py-2.5" data-check={item.id}>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
        <Link
          to="/specs/$month/$day/plan"
          params={params}
          search={{ m: milestone, item: item.id }}
          id={`trace-check-${item.id}`}
          className="inline-flex min-h-target items-center rounded-control hover:underline desk:min-h-0"
        >
          <DeclarationPill id={item.id} size="sm" />
        </Link>
        <span className="min-w-0 flex-[1_1_10rem] break-words text-muted">
          <span translate="no">{milestone}</span> ·{" "}
          <span data-written="">
            <Inline text={title} />
          </span>
        </span>
        <LineLink
          id={`trace-declaration-${item.id}`}
          params={params}
          record="plan"
          line={item.line}
          bare
        />
      </div>
      <p className="mt-1.5 max-w-measure text-sm leading-relaxed break-words" data-written="">
        <Inline text={item.text} />
      </p>
      <ItemContent details={details} className="mt-1" />
      {item.criteria.length > 1 && (
        <p
          className="mt-1.5 flex flex-wrap items-center gap-x-2 text-xs text-muted"
          data-proves={item.id}
        >
          <span>{l.validates}</span>
          {item.criteria.map((id) =>
            id === criterion ? (
              <code key={id} className="font-semibold text-ink" translate="no">
                {id}
              </code>
            ) : (
              <Link
                key={id}
                to="/specs/$month/$day/trace"
                params={params}
                search={{ ac: id }}
                id={`trace-${item.id}-to-${id}`}
                className="inline-flex min-h-target min-w-target items-center font-mono text-accent hover:underline desk:min-h-0 desk:min-w-0"
                translate="no"
              >
                {id}
              </Link>
            ),
          )}
        </p>
      )}
    </article>
  );
}

// ItemEntries is what the execution records of an item: its mark, how many
// entries of each word name it, the entry that says where it stands and
// those that name a finding, with the others behind their count.
export function ItemEntries({ check: { item, entries } }: { check: Check }) {
  const l = useLabels();
  const { data: spec, params } = useSpec();
  const state = stateOf(item, spec.records.plan.items);
  return (
    <section className="space-y-2.5" aria-labelledby={`trace-entries-${item.id}`}>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
        <h5 id={`trace-entries-${item.id}`} className="flex">
          <DeclarationPill id={item.id} size="sm" />
        </h5>
        <span className="flex flex-wrap items-center gap-x-2" data-item-state={state}>
          <StateWord state={state} />
          {item.mark > 0 && (
            <Phrase
              label={l.markIn}
              values={{
                box: (
                  <code className="text-xs" translate="no">
                    {item.checked ? "[x]" : "[ ]"}
                  </code>
                ),
                line: (
                  <LineLink
                    params={params}
                    record="execution"
                    line={item.mark}
                    id={`trace-mark-${item.id}`}
                    bare
                  />
                ),
              }}
            />
          )}
        </span>
        {entries.length > 0 && (
          <span className="text-muted">
            {count(l, "entries", entries.length)} · <Words entries={entries} items={[item]} />
          </span>
        )}
      </div>
      {entries.length === 0 ? (
        <p className="text-sm text-muted" data-no-entry="">
          {l.noEntryForItem}
        </p>
      ) : (
        <EntryHistory item={item} entries={entries} keeps={namesFinding} brief />
      )}
    </section>
  );
}

function namesFinding(entry: Event) {
  return findingsOf(entry).length > 0;
}

// JudgementCard is the result one evaluation gave the criterion, with the
// verdict of that evaluation and its explanation whole.
export function JudgementCard({
  judgement,
  details,
}: {
  judgement: Judgement;
  details: Nested | undefined;
}) {
  const l = useLabels();
  const { params } = useSpec();
  const { evaluation, number, result, latest } = judgement;
  return (
    <article className="space-y-1.5" data-judgement={number} data-result={result.status}>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
        <Link
          to="/specs/$month/$day/review"
          params={params}
          search={{ rv: evaluation.id }}
          id={`trace-review-${number}`}
          className="inline-flex min-h-target items-center rounded-control hover:underline desk:min-h-0"
        >
          <DeclarationPill id={evaluation.id} size="sm" />
        </Link>
        <span className="text-muted" translate="no">
          {evaluation.date}
        </span>
        <Phase phase={evaluation.phase} />
        <Verdict verdict={evaluation.verdict} ground={false} />
        {latest && (
          <span className="text-muted" data-latest="">
            {l.latest}
          </span>
        )}
        <span className="ml-auto">
          <LineLink
            params={params}
            record="review"
            line={result.line}
            id={`trace-result-${number}`}
            bare
          />
        </span>
      </div>
      <div className="border-l-2 border-line pl-3">
        <p className="max-w-measure text-sm leading-relaxed break-words">
          <span className="mr-2 inline-flex align-middle">
            <Status token={result.status} />
          </span>
          {result.text && (
            <span data-written="">
              <Proof
                origin={`trace-${result.line}`}
                text={result.text}
                sources={result.sources}
                params={params}
              />
            </span>
          )}
        </p>
        <ItemContent details={details} className="mt-1" />
      </div>
    </article>
  );
}
