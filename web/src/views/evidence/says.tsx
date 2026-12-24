import { Link } from "@tanstack/react-router";
import type { Event, Outcome } from "../../api.gen";
import { bounds, findingsOf, wordsOf } from "../../domain/entries";
import { count, useLabels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { useSpec } from "../../spec/context";
import { Severity } from "../../spec/marks";
import { entryContent, type Said } from "../../spec/nested";
import { Part } from "../../spec/part";
import { RecordContent } from "../../spec/record-content";
import { EntryLink } from "./entry-link";
import { EntryRow, More, RowList, rowLink, useFold } from "./entry-rows";
import { Milestone, PlanLink } from "./plan-link";
import { titlesOf } from "./titles";

export interface Passage {
  // The lines that say more than what the head and the items show.
  lines: Outcome[];
  said: Said | undefined;
}

// passageOf gives what an entry says, or nothing where it writes no text.
export function passageOf(entry: Event, execution: string): Passage | undefined {
  const said = entryContent(execution).get(entry.id);
  const lines = entry.outcomes.filter(({ word, line }) => said?.lines.has(line) || bounds(word));
  return lines.length > 0 || said?.html ? { lines, said } : undefined;
}

const first = 5;

// Says shows the text of an entry, drawn as Read draws it, and the findings it
// names. They are the cause of a reopening or of a failure, and stand on their
// own beside any other text. The text of one line goes without saying which
// line it is. Two of them, or a limit, say what each is about.
export function Says({
  entry,
  passage,
  milestone,
}: {
  entry: Event;
  passage: Passage | undefined;
  // The milestone the entry is about, when it names no item.
  milestone: string | undefined;
}) {
  const l = useLabels();
  const { text } = titlesOf(wordsOf(entry));
  const cause = text === "whyReopened" || text === "whatFailed";
  const findings = findingsOf(entry);
  const together = cause && passage !== undefined;
  const origin = `evidence-${entry.id}`;
  return (
    <>
      {findings.length > 0 && !together && (
        <Part icon="flag" title={l.findingsTitle} records={["review"]} step="findings">
          <Findings ids={findings} origin={origin} />
        </Part>
      )}
      {passage && (
        <Part
          icon={cause ? "flag" : text === "whatObserved" ? "eye" : "file-text"}
          title={l[text]}
          subject={milestone && <Milestone group={milestone} origin={origin} />}
          records={together && findings.length > 0 ? ["review", "execution"] : ["execution"]}
          step="text"
        >
          {together && findings.length > 0 && <Findings ids={findings} origin={origin} />}
          <Text passage={passage} origin={origin} />
        </Part>
      )}
    </>
  );
}

function Findings({ ids, origin }: { ids: string[]; origin: string }) {
  const { data: spec, params } = useSpec();
  const fold = useFold(ids, first, (id, focus) => focus === `${origin}-${id}`);
  return (
    <RowList more={<More id={`${origin}-findings-toggle`} fold={fold} />}>
      {fold.shown.map((id) => {
        const finding = spec.records.review.findings.find((each) => each.id === id);
        return (
          <EntryRow
            key={id}
            title={finding?.title ?? ""}
            end={finding && <Severity finding={finding} size="sm" />}
            data-finding={id}
            link={
              finding ? (
                <Link
                  to="/specs/$month/$day/review"
                  params={params}
                  search={{ rv: finding.raised, finding: id }}
                  id={`${origin}-${id}`}
                  className={rowLink}
                >
                  <span className="relative">{id}</span>
                </Link>
              ) : (
                id
              )
            }
          />
        );
      })}
    </RowList>
  );
}

function Text({ passage: { lines, said }, origin }: { passage: Passage; origin: string }) {
  const named = lines.length > 1 || lines.some(({ word }) => bounds(word));
  return (
    <>
      {lines.map((line) => (
        <div key={line.line} className="space-y-1" data-said={line.word}>
          {named && <LineLabel line={line} origin={`${origin}-${line.line}`} />}
          {said?.lines.has(line.line) && (
            <RecordContent
              content={{ html: said.lines.get(line.line)! }}
              className="text-sm/record"
              data-written=""
            />
          )}
        </div>
      ))}
      {said?.html && (
        <RecordContent
          content={said}
          className="text-sm/record"
          data-written=""
          data-entry-text=""
        />
      )}
    </>
  );
}

const fewIds = 3;

const labelLink =
  "inline-flex min-h-target min-w-target items-center font-mono text-xs text-accent hover:underline desk:min-h-0 desk:min-w-0";

// LineLabel says which line a text comes from: its word, the entries it is
// about, and its items or how many they are.
function LineLabel({ line, origin }: { line: Outcome; origin: string }) {
  const l = useLabels();
  return (
    <p className="flex flex-wrap items-baseline gap-x-2.5 text-sm">
      <span className="font-semibold">{statusLabel(l, line.word)}</span>
      {line.entries.map((id) => (
        <EntryLink key={id} entry={id} id={`${origin}-${id}`} className={labelLink}>
          <span translate="no">{id}</span>
        </EntryLink>
      ))}
      {line.ids.length > fewIds ? (
        <span className="text-muted">{count(l, "items", line.ids.length)}</span>
      ) : (
        line.ids.map((id) => (
          <PlanLink key={id} id={id} origin={origin} className={labelLink}>
            <span translate="no">{id}</span>
          </PlanLink>
        ))
      )}
    </p>
  );
}
