import { Link } from "@tanstack/react-router";
import { useState, type ReactNode } from "react";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import type { Check, Judged } from "../../domain/chain";
import { stateOf } from "../../domain/checklist";
import { milestoneOf } from "../../domain/facts";
import { count, useLabels } from "../../i18n/labels";
import { useNavigation } from "../../navigation/place";
import { useSpec } from "../../spec/context";
import { EntryHistory } from "../../spec/entry-history";
import { LineLink } from "../../spec/line-link";
import { DeclarationPill, ResultWord, Reviewed, StateIcon } from "../../spec/marks";
import type { Nested } from "../../spec/nested";
import { Proof } from "../../spec/proof";
import { ItemContent } from "../../spec/record-content";

// The control that opens a row covers the row, under the links it holds.
const cover =
  "rounded-control text-left before:absolute before:-inset-x-2 before:-inset-y-1.5 before:rounded-control hover:before:bg-hover";

function Chevron({ open }: { open: boolean }) {
  return (
    <span
      className={`relative flex min-h-target items-center text-muted desk:min-h-5 ${open ? "rotate-180" : ""}`}
    >
      <Icon name="chevron-down" />
    </span>
  );
}

// Validation is an item of the plan that declares the criterion, with its text
// and the entries of the execution that say where it stands. In a long list it
// is a row that opens in its place, and Back to a link inside it finds it open.
export function Validation({
  check: { item, entries },
  criterion,
  details,
  whole,
}: {
  check: Check;
  criterion: string;
  details: Nested | undefined;
  whole: boolean;
}) {
  const l = useLabels();
  const { data: spec, params } = useSpec();
  const { returnFocus } = useNavigation();
  const [opened, setOpened] = useState(
    () => returnFocus.includes(item.id) && returnFocus !== `trace-check-${item.id}`,
  );
  const open = whole || opened;
  const others = item.criteria.filter((id) => id !== criterion);
  const title = <Inline text={item.text} />;
  return (
    <li className="py-3 first:pt-0 last:pb-0" data-check={item.id}>
      <div className="relative flex items-start gap-2.5 text-sm">
        <span className="relative flex min-h-target items-center desk:min-h-5">
          <StateIcon state={stateOf(item, spec.records.plan.items)} />
        </span>
        <div className="grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)_auto] items-start gap-x-3 gap-y-1 @xl:grid-cols-[5.5rem_minmax(0,1fr)_auto]">
          <Link
            to="/specs/$month/$day/plan"
            params={params}
            search={{ m: milestoneOf(item.id), item: item.id }}
            id={`trace-check-${item.id}`}
            className="relative z-1 inline-flex min-h-target items-center justify-self-start rounded-control hover:underline desk:min-h-0"
          >
            <DeclarationPill id={item.id} size="sm" />
          </Link>
          <h5
            className="col-span-2 row-start-2 min-w-0 font-medium break-words @xl:col-span-1 @xl:col-start-2 @xl:row-start-1"
            data-written=""
          >
            {whole ? (
              title
            ) : (
              <button
                type="button"
                onClick={() => setOpened(!open)}
                aria-expanded={open}
                aria-controls={open ? `trace-${item.id}` : undefined}
                id={`trace-${item.id}-toggle`}
                className={`min-h-target desk:min-h-0 ${cover}`}
              >
                <span className="relative">{title}</span>
              </button>
            )}
          </h5>
          <span className="relative z-1 flex min-h-5 items-center gap-x-3 @xl:col-start-3">
            {!open && entries.length > 1 && (
              <span className="text-xs text-muted">{count(l, "entries", entries.length)}</span>
            )}
            <LineLink
              id={`trace-declaration-${item.id}`}
              params={params}
              record="plan"
              line={item.line}
              bare
            />
          </span>
        </div>
        {!whole && <Chevron open={open} />}
      </div>
      {open && (
        <div className="mt-1.5 space-y-2.5 pl-6.5 @xl:pl-31.5" id={`trace-${item.id}`}>
          <ItemContent details={details} />
          {others.length > 0 && (
            <p
              className="flex flex-wrap items-center gap-x-2 text-xs text-muted"
              data-proves={item.id}
            >
              <span>{l.alsoValidates}</span>
              {others.map((id) => (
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
              ))}
            </p>
          )}
          {entries.length > 0 && (
            <div className="rounded-control bg-sunk px-3" data-evidence="">
              <EntryHistory item={item} entries={entries} folded />
            </div>
          )}
        </div>
      )}
    </li>
  );
}

// Judgement is the result one evaluation gave the criterion. The newest shows
// its explanation, and an earlier one is a line that opens in its place.
export function Judgement({
  judgement: { evaluation, number, result },
  opens,
}: {
  judgement: Judged;
  opens: boolean;
}) {
  const l = useLabels();
  const { params } = useSpec();
  const { returnFocus } = useNavigation();
  const origin = `trace-${result.line}`;
  const [open, setOpen] = useState(() => opens || returnFocus.startsWith(`proof-${origin}-`));
  const toReview = (id: string, link: string, pill: ReactNode) => (
    <Link
      to="/specs/$month/$day/review"
      params={params}
      search={{ rv: id }}
      id={link}
      className="relative z-1 inline-flex min-h-target items-center rounded-control hover:underline desk:min-h-0"
    >
      {pill}
    </Link>
  );
  return (
    <li
      className="space-y-1.5 py-2.5 first:pt-0 last:pb-0"
      data-judgement={number}
      data-result={result.word}
    >
      <div className="relative flex items-start gap-2.5 text-sm">
        <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1">
          <span className="relative flex">
            <ResultWord word={result.word} />
          </span>
          {toReview(
            evaluation.id,
            `trace-review-${number}`,
            <DeclarationPill id={evaluation.id} size="sm" />,
          )}
          <span className="relative">
            <Reviewed evaluation={evaluation} brief />
          </span>
          {result.from &&
            toReview(
              result.from,
              `trace-review-${number}-from`,
              <code className="text-xs text-accent" translate="no">
                ← {result.from}
              </code>,
            )}
        </div>
        <span className="relative z-1 flex min-h-5 items-center">
          <LineLink
            params={params}
            record="review"
            line={result.line}
            id={`trace-result-${number}`}
            bare
          />
        </span>
        {result.text && (
          <button
            type="button"
            onClick={() => setOpen(!open)}
            aria-expanded={open}
            aria-controls={open ? origin : undefined}
            aria-label={`${evaluation.id} · ${l.explanation}`}
            id={`${origin}-toggle`}
            className={`flex min-w-target justify-end desk:min-w-0 ${cover}`}
          >
            <Chevron open={open} />
          </button>
        )}
      </div>
      {result.text && open && (
        <p className="max-w-measure text-sm/relaxed break-words" id={origin} data-written="">
          <Proof origin={origin} text={result.text} sources={result.sources} params={params} />
        </p>
      )}
    </li>
  );
}
