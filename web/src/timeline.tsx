import { Link } from "@tanstack/react-router";
import { useLayoutEffect, useRef, useState } from "react";
import type { Event } from "./api.gen";
import { shortRevision } from "./facts";
import type { SpecParams } from "./frame";
import { Icon } from "./icons";
import { fill, useLabels } from "./labels";
import { Inline, Phrase } from "./parts";
import { inkClass, lookOf } from "./states";

// Timeline lists the entries that name an item on a line of time, oldest
// first. Each shows its action, date, phase, revision and line. The reason of
// a reopening is always whole; another entry shows two lines and offers the
// rest only when its text, at the width it has, needs more.
export function Timeline({
  entries,
  item,
  params,
}: {
  entries: Event[];
  item: string;
  params: SpecParams;
}) {
  return (
    <ol data-history={item}>
      {entries.map((entry, i) => (
        <Entry
          key={entry.line}
          entry={entry}
          item={item}
          params={params}
          last={i === entries.length - 1}
        />
      ))}
    </ol>
  );
}

function Entry({
  entry,
  item,
  params,
  last,
}: {
  entry: Event;
  item: string;
  params: SpecParams;
  last: boolean;
}) {
  const l = useLabels();
  const [whole, setWhole] = useState(false);
  const [overflows, setOverflows] = useState(false);
  const shown = useRef<HTMLParagraphElement>(null);
  const look = lookOf(entry.action);
  const others = entry.ids.filter((id) => id !== item);
  const reopening = entry.action === "Reopened";
  const clamped = !reopening && !whole;
  useLayoutEffect(() => {
    const text = shown.current;
    if (!text || !clamped) return;
    const measure = () => setOverflows(text.scrollHeight > text.clientHeight + 1);
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(text);
    return () => observer.disconnect();
  }, [clamped]);
  const long = whole || (clamped && overflows);
  return (
    <li className="flex gap-2.5" data-item-entry={entry.line}>
      <span className={`flex flex-col items-center ${inkClass[look.tone]}`}>
        {/* Level with the first line, which a phone makes 44 px tall for the touch. */}
        <span className="flex h-11 items-center desk:h-6">
          <Icon name={look.icon} />
        </span>
        {!last && <span className="mt-1 w-px flex-1 bg-line" />}
      </span>
      <div className={`min-w-0 flex-1 space-y-1 ${last ? "" : "pb-2.5"}`}>
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
          <b className={inkClass[look.tone]} translate="no">
            {entry.action}
          </b>
          <span className="text-grey-ink" translate="no">
            {entry.date}
          </span>
          {/* On a phone the phase and the revision take a line of their own. */}
          <span className="order-last flex basis-full items-center gap-2 desk:order-none desk:basis-auto">
            <code className="rounded bg-sunk px-1.5 py-0.5 text-xs">{entry.phase}</code>
            <code className="text-xs text-grey-ink" title={entry.revision}>
              {shortRevision(entry.revision)}
            </code>
          </span>
          <Link
            to="/specs/$month/$day/read/$record"
            params={{ ...params, record: "plan" }}
            search={{ line: entry.line }}
            className="ml-auto inline-flex min-h-11 min-w-11 items-center justify-end font-mono text-xs text-blue-ink desk:min-h-0 desk:min-w-0"
            translate="no"
          >
            L{entry.line}
          </Link>
        </div>
        <p
          className={`text-sm whitespace-pre-line ${clamped ? "line-clamp-2" : ""}`}
          data-written=""
          data-entry-text=""
          ref={shown}
        >
          <Inline text={entry.text} />
        </p>
        <div className="flex flex-wrap items-center gap-x-3 text-xs text-grey-ink">
          {long && (
            <button
              type="button"
              onClick={() => setWhole(!whole)}
              aria-expanded={whole}
              className="min-h-11 rounded-md border border-line px-2 font-medium text-blue-ink hover:bg-sunk desk:min-h-7"
            >
              {whole ? l.showLess : l.showWholeEntry}
            </button>
          )}
          {others.length > 0 && (
            <span>
              {others.length > 3 ? (
                fill(l.recordedWithMany, { n: others.length })
              ) : (
                <Phrase
                  label={l.recordedWith}
                  values={{ ids: <code translate="no">{others.join(", ")}</code> }}
                />
              )}
            </span>
          )}
        </div>
      </div>
    </li>
  );
}
