import { Link } from "@tanstack/react-router";
import type { Event, Outcome } from "../api.gen";
import { plain } from "../components/code-spans";
import { isItem } from "../domain/entries";
import { milestoneOf } from "../domain/facts";
import { useLabels } from "../i18n/labels";
import { statusLabel } from "../i18n/status";
import { useSpec } from "./context";
import { DeclarationPill, FindingPill } from "./marks";
import { entryContent } from "./nested";
import { RecordContent } from "./record-content";

const target = "inline-flex min-h-target items-center rounded-control hover:underline desk:min-h-0";

// EntryLines are the lines of an entry in two columns, the word and what it
// says. A word that repeats is written once. An item that asks for its own
// lines leaves itself out of them, and one word alone, which the head over the
// lines already shows, takes no column, nor a line when it says nothing more.
export function EntryLines({
  entry,
  lines = entry.outcomes,
  item,
  origin,
}: {
  entry: Event;
  lines?: Outcome[];
  item?: string;
  origin: string;
}) {
  const l = useLabels();
  const { execution } = useSpec().data.records;
  const said = entryContent(execution.html).get(entry.id);
  const alone = item !== undefined && lines.every(({ word }) => word === lines[0]!.word);
  const says = (line: Outcome) =>
    said?.lines.has(line.line) || line.entries.length + line.findings.length > 0;
  if (alone && !lines.some(says)) return null;
  return (
    <dl className="entry-lines" data-entry-lines={entry.id} data-one-word={alone ? "" : undefined}>
      {lines.map((line, i) => {
        const text = said?.lines.get(line.line);
        return (
          <div key={line.line} data-outcome={line.word}>
            <dt data-same={alone || lines[i - 1]?.word === line.word ? "" : undefined}>
              {statusLabel(l, line.word)}
            </dt>
            <dd>
              <About line={line} item={item} origin={origin} />
              {text && (
                <RecordContent
                  content={{ html: text }}
                  className="text-sm/record"
                  data-written=""
                />
              )}
            </dd>
          </div>
        );
      })}
    </dl>
  );
}

// About names what a line is about, each with the way to it.
function About({
  line,
  item,
  origin,
}: {
  line: Outcome;
  item: string | undefined;
  origin: string;
}) {
  const { data: spec, params } = useSpec();
  const { plan } = spec.records;
  const ids = item ? [] : line.ids;
  if (ids.length + line.entries.length + line.findings.length === 0) return null;
  return (
    <ul className="flex flex-wrap gap-x-1.5 gap-y-1" data-about="">
      {line.entries.map((id) => (
        <li key={id}>
          <Link
            to="/specs/$month/$day/evidence"
            params={params}
            search={{ entry: id }}
            id={`${origin}-${line.line}-${id}`}
            className={target}
          >
            <DeclarationPill id={id} size="sm" />
          </Link>
        </li>
      ))}
      {ids.map((id) => (
        <li key={id}>
          <Link
            to="/specs/$month/$day/plan"
            params={params}
            search={{
              m: milestoneOf(id),
              ...(isItem(id) && { item: id }),
            }}
            id={`${origin}-${line.line}-${id}`}
            className={target}
            title={plain(plan.items.concat(plan.final).find((each) => each.id === id)?.text ?? "")}
            data-written=""
          >
            <DeclarationPill id={id} size="sm" />
          </Link>
        </li>
      ))}
      {line.findings.map((id) => {
        const finding = spec.records.review.findings.find((each) => each.id === id);
        return (
          <li key={id}>
            {finding ? (
              <Link
                to="/specs/$month/$day/review"
                params={params}
                search={{ rv: finding.raised, finding: id }}
                id={`${origin}-${line.line}-${id}`}
                className={target}
              >
                <FindingPill finding={finding} size="sm" />
              </Link>
            ) : (
              <DeclarationPill id={id} size="sm" />
            )}
          </li>
        );
      })}
    </ul>
  );
}

// EntryText is what an entry says under its lines, drawn as Read draws it, so
// that a table or a list in it is a table or a list.
export function EntryText({ entry }: { entry: Event }) {
  const { execution } = useSpec().data.records;
  const said = entryContent(execution.html).get(entry.id);
  return said?.html ? (
    <RecordContent content={said} className="text-sm/record" data-written="" data-entry-text="" />
  ) : null;
}
