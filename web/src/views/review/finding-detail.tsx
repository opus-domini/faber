import { Link, useRouter } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Event, Finding } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { lookOf } from "../../components/states";
import { storyOf, type Decided } from "../../domain/verdicts";
import { fill, useLabels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { BackRow, useScreen } from "../../navigation/screen";
import { Around } from "../../spec/around";
import type { SpecParams } from "../../spec/context";
import { LineLink } from "../../spec/line-link";
import { FindingPill, Severity } from "../../spec/marks";
import { More, NamedRow, RowList, rowLink, useFold } from "../../spec/named-rows";
import { Part } from "../../spec/part";
import { Proof } from "../../spec/proof";
import { RecordContent } from "../../spec/record-content";
import type { Chosen } from "./selection";

// FindingDetail follows a finding through the review: what was found, and then
// its repairs and what the later evaluations decided, in order. The head says
// all of that in a line.
export function FindingDetail({ chosen, finding }: { chosen: Chosen; finding: Finding }) {
  const l = useLabels();
  const router = useRouter();
  const { spec, params, rows } = chosen;
  const { id } = finding;
  const at = rows.indexOf(finding);
  const story = storyOf(spec, id);
  useScreen("review-back", id);
  const around = (screen: boolean) => (
    <Around
      origin={screen ? "review-screen" : "review"}
      ids={rows.map((row) => row.id)}
      id={id}
      screen={screen}
      linkTo={(other) => ({
        to: "/specs/$month/$day/review",
        params,
        search: { finding: other },
        ...(screen && { state: true, replace: true }),
      })}
    />
  );
  return (
    <div className="space-y-3">
      <BackRow
        id="review-back"
        label={l.backToFindings}
        toList={() =>
          void router.navigate({
            to: "/specs/$month/$day/review",
            params,
            search: { group: "findings" },
          })
        }
        place={{ index: at + 1, text: fill(l.findingPlace, { n: at + 1, total: rows.length }) }}
        around={around(true)}
      >
        {l.findingsTitle}
      </BackRow>
      <article
        className="@container overflow-clip rounded-panel border border-line bg-panel"
        aria-labelledby="review-finding"
        data-panel="review-finding"
        data-finding-detail={id}
      >
        <header className="space-y-2 border-b border-line px-4 py-3 text-sm">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 desk:min-h-7">
            <FindingPill finding={finding} />
            <Severity finding={finding} />
            <LineLink
              id="review-finding-read"
              params={params}
              record="review"
              line={finding.line}
              bare
            />
            {around(false)}
          </div>
          <h3
            id="review-finding"
            className="max-w-measure text-lg/snug font-semibold break-words"
            data-written=""
          >
            <Inline text={finding.title} />
          </h3>
          <Path chosen={chosen} finding={finding} story={story} />
        </header>
        {/* The parts start afresh with each finding, and the head keeps the
            focus of the arrow that led to it. */}
        <div key={id} className="px-4 pt-4">
          <Part icon="flag" title={l.whatWasFound} step="found">
            <div className="space-y-3 text-sm/record" data-passage="">
              {finding.where && <Field name={l.where}>{finding.where}</Field>}
              <RecordContent content={finding.text} data-written="" />
              {finding.fix && <Field name={l.fix}>{finding.fix}</Field>}
            </div>
          </Part>
          {story.map((step, i) => {
            if ("repair" in step) {
              return <Repair key={step.repair[0]!.id} params={params} entries={step.repair} />;
            }
            // An evaluation that repeats the one before it word for word adds its name.
            if (repeats(step, story[i - 1])) return null;
            const end = story.findIndex((each, at) => at > i && !repeats(each, step));
            return (
              <DecisionPart
                key={step.decision.line}
                chosen={chosen}
                decided={story.slice(i, end < 0 ? undefined : end) as Decided[]}
              />
            );
          })}
        </div>
      </article>
    </div>
  );
}

type Step = ReturnType<typeof storyOf>[number];

const inlineLink =
  "inline-flex min-h-target items-center font-mono text-xs text-accent hover:underline desk:min-h-0";

// EvaluationLink leads to an evaluation. The only one of a review takes the whole
// view, from its top.
function EvaluationLink({ chosen, id, at }: { chosen: Chosen; id: string; at: string }) {
  const { params, evaluations } = chosen;
  return (
    <Link
      to="/specs/$month/$day/review"
      params={params}
      search={{ rv: id }}
      resetScroll={evaluations.length === 1}
      id={`review-${at}-${id}`}
      className={inlineLink}
      translate="no"
    >
      {id}
    </Link>
  );
}

// Path tells in one line how a finding got to where it stands: who raised it,
// its repairs, and the decisions, with the equal ones in a row put together.
function Path({ chosen, finding, story }: { chosen: Chosen; finding: Finding; story: Step[] }) {
  const l = useLabels();
  const { params } = chosen;
  const steps: { word: string; who: ReactNode; from?: string; key: string }[] = [
    {
      key: "raised",
      word: l.raised,
      who: <EvaluationLink chosen={chosen} id={finding.raised} at="raised" />,
    },
  ];
  for (const step of story) {
    if ("repair" in step) {
      const [first, ...others] = step.repair;
      steps.push({
        key: first!.id,
        word: l.repair,
        who: (
          <>
            <Link
              to="/specs/$month/$day/evidence"
              params={params}
              search={{ entry: first!.id }}
              id={`review-repaired-${first!.id}`}
              className={inlineLink}
              translate="no"
            >
              {first!.id}
            </Link>
            {others.length > 0 && <span className="text-xs text-muted">+{others.length}</span>}
          </>
        ),
      });
      continue;
    }
    const { evaluation, decision } = step;
    const last = steps.at(-1)!;
    const same = last.from !== undefined && last.word === statusLabel(l, decision.word);
    const from = same ? last.from! : evaluation.id;
    if (same) steps.pop();
    steps.push({
      key: from,
      word: statusLabel(l, decision.word),
      from,
      who:
        from === evaluation.id ? (
          <EvaluationLink chosen={chosen} id={from} at="decided" />
        ) : (
          <code className="text-xs text-muted">
            {fill(l.idRange, { first: from, last: evaluation.id })}
          </code>
        ),
    });
  }
  // Where no decision ends the path, the word of the finding does.
  if (steps.at(-1)!.from === undefined) {
    steps.push({ key: "now", word: statusLabel(l, finding.word), who: null });
  }
  return (
    <ol className="flex flex-wrap items-baseline gap-x-2 gap-y-1" data-story="">
      {steps.map(({ key, word, who }, i) => (
        <li key={key} className="inline-flex items-baseline gap-2">
          <span className="inline-flex items-baseline gap-1.5">
            <span className={i === steps.length - 1 ? "font-semibold" : "text-muted"}>{word}</span>
            {who}
          </span>
          {i < steps.length - 1 && (
            <span className="flex self-center text-muted [&>svg]:size-3.5" aria-hidden="true">
              <Icon name="chevron-right" />
            </span>
          )}
        </li>
      ))}
    </ol>
  );
}

// Field is a line of the finding that has a name of its own, written as the text
// around it names its steps.
function Field({ name, children }: { name: string; children: string }) {
  return (
    <p className="max-w-measure break-words" data-field="">
      <b className="font-semibold">{name}</b>{" "}
      <span data-written="">
        <Inline text={children} />
      </span>
    </p>
  );
}

// Up to this many entries of a repair show, and the others on request.
const first = 5;

function Repair({ params, entries }: { params: SpecParams; entries: Event[] }) {
  const l = useLabels();
  const dom = (id: string) => `review-repair-${id}`;
  const fold = useFold(entries, first, ({ id }, focus) => focus === dom(id));
  const step = `repair-${entries[0]!.id}`;
  return (
    <Part
      icon="scroll-text"
      title={l.repair}
      aside={entries.length > 1 && entries.length}
      step={step}
    >
      <RowList more={<More id={`review-${step}-toggle`} fold={fold} />}>
        {fold.shown.map((entry) => (
          <NamedRow
            key={entry.id}
            title={entry.title}
            link={
              <Link
                to="/specs/$month/$day/evidence"
                params={params}
                search={{ entry: entry.id }}
                id={dom(entry.id)}
                className={rowLink}
              >
                <span className="relative">{entry.id}</span>
              </Link>
            }
          />
        ))}
      </RowList>
    </Part>
  );
}

function repeats(step: Step, before: Step | undefined) {
  return (
    before !== undefined &&
    "decision" in step &&
    "decision" in before &&
    step.decision.word === before.decision.word &&
    step.decision.text === before.decision.text
  );
}

// DecisionPart is what a later evaluation decided about the finding, and why, or
// several in a row that decided it with the same words.
function DecisionPart({ chosen, decided }: { chosen: Chosen; decided: Decided[] }) {
  const l = useLabels();
  const { params } = chosen;
  const { decision } = decided[0]!;
  const origin = `decision-${decision.line}`;
  return (
    <Part
      icon={lookOf(decision.word === "Resolved" ? "Done" : "pending").icon}
      title={statusLabel(l, decision.word)}
      aside={
        <span className="flex flex-wrap items-baseline gap-x-5 before:-me-5 before:text-sm before:content-['\200b']">
          {decided.map(({ evaluation, decision: { line } }) => (
            <span key={line} className="inline-flex items-baseline gap-x-2.5">
              <EvaluationLink chosen={chosen} id={evaluation.id} at={`decision-${line}`} />
              {decided.length === 1 && (
                <span className="text-xs">
                  {evaluation.date === "unrecorded" ? l.dateUnrecorded : evaluation.date}
                </span>
              )}
              <LineLink
                id={`review-decision-${line}-read`}
                params={params}
                record="review"
                line={line}
                bare
              />
            </span>
          ))}
        </span>
      }
      step={origin}
    >
      <p
        className="max-w-measure text-sm/record break-words"
        data-decision={decided.map(({ evaluation }) => evaluation.id).join(" ")}
        data-written=""
      >
        <Proof origin={origin} text={decision.text} sources={decision.sources} params={params} />
      </p>
    </Part>
  );
}
