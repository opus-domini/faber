import { Link } from "@tanstack/react-router";
import { useState } from "react";
import type { Result } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Mark } from "../../components/mark";
import { inkClass, resultLook } from "../../components/states";
import { passedAfter } from "../../domain/verdicts";
import { count, fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { useNavigation } from "../../navigation/place";
import { LineLink } from "../../spec/line-link";
import { NamedRow, RowList, endLink, rowLink } from "../../spec/named-rows";
import { Part } from "../../spec/part";
import { Proof } from "../../spec/proof";
import type { Chosen } from "./selection";

// Up to this many criteria that did not pass open what their result rests on.
const few = 3;
// Up to this many criteria that passed show without a request.
const short = 6;

interface Judged {
  id: string;
  result: Result;
}

interface Group {
  word: string;
  // The evaluation that passed them after this one.
  later: string | undefined;
  judged: Judged[];
}

// A carried result is a pass that an earlier evaluation checked.
const passes = ({ result: { word } }: Judged) => word === "Passed" || word === "Carried";

const counted = {
  Failed: "resultFailed",
  Missing: "resultMissing",
  Deferred: "resultDeferred",
} as const;

// Criteria are the results that the evaluation gave, the ones that did not pass
// first, by what became of them. What a result rests on opens under its row.
export function Criteria({ chosen }: { chosen: Chosen }) {
  const l = useLabels();
  const judged = chosen.evaluation.results.flatMap((result) =>
    result.ids.map((id) => ({ id, result })),
  );
  const passed = judged.filter(passes);
  const others = judged.filter((each) => !passes(each));
  return (
    <Part icon="clipboard-check" title={l.criteria} step="criteria">
      {judged.length === 0 && <p className="text-sm text-muted">{l.noResults}</p>}
      {groupsOf(chosen, others).map(({ word, later, judged: of }) => (
        <div key={`${word}-${later}`} className="space-y-2" data-results={word}>
          <h5 className="flex flex-wrap items-baseline gap-x-2 text-xs [&_svg]:size-3.5">
            <Mark
              token={word}
              label={count(l, counted[word as keyof typeof counted], of.length)}
              look={resultLook(word)}
              ground={false}
            />
            {later && (
              <span className="text-muted" data-later={later}>
                <Phrase
                  label={count(l, "passedIn", of.length)}
                  values={{ id: <code translate="no">{later}</code> }}
                />
              </span>
            )}
          </h5>
          <Rows chosen={chosen} judged={of} opens={others.length <= few} />
        </div>
      ))}
      {passed.length > 0 && (
        <Passed
          chosen={chosen}
          passed={passed}
          all={others.length === 0 && passed.length > 2}
          opens={judged.length <= few}
        />
      )}
    </Part>
  );
}

// Passed is the count of the criteria that passed, over their rows. A long list of
// them opens on request, by the evaluation that checked each.
function Passed({
  chosen,
  passed,
  all,
  opens,
}: {
  chosen: Chosen;
  passed: Judged[];
  all: boolean;
  opens: boolean;
}) {
  const l = useLabels();
  const { returnFocus } = useNavigation();
  const folds = passed.length > short;
  const [open, setOpen] = useState(
    () =>
      !folds ||
      returnFocus.startsWith(carriedFrom("")) ||
      passed.some(({ id }) => returnsTo(id, returnFocus)),
  );
  // What the evaluation checked itself comes before what it carried.
  const checks = [...new Set(passed.map(({ result }) => result.from))].toSorted();
  const carried = passed.filter(({ result }) => result.from !== "").length;
  const said = (
    <>
      <span className={`flex [&>svg]:size-3.5 ${inkClass[resultLook("Passed").tone]}`}>
        <Icon name={resultLook("Passed").icon} />
      </span>
      {all ? fill(l.allPassed, { n: passed.length }) : count(l, "resultPassed", passed.length)}
      {carried > 0 && `, ${count(l, "carried", carried)}`}
    </>
  );
  return (
    <div className="space-y-2" data-results="Passed">
      {folds ? (
        <h5>
          <button
            type="button"
            id="review-passed-toggle"
            aria-expanded={open}
            onClick={() => setOpen(!open)}
            className="group flex min-h-target cursor-pointer items-center gap-1.5 rounded-control text-sm font-medium text-accent hover:underline desk:min-h-0"
          >
            <span className="flex group-aria-expanded:rotate-90">
              <Icon name="chevron-right" />
            </span>
            {said}
          </button>
        </h5>
      ) : (
        <h5 className="flex items-center gap-1.5 text-xs font-semibold text-muted">{said}</h5>
      )}
      {open &&
        checks.map((from) => {
          const of = passed.filter(({ result }) => result.from === from);
          return (
            <div key={from} className="space-y-2" data-from={from || chosen.evaluation.id}>
              {checks.length > 1 && !from && (
                <h6 className="text-xs text-muted">{count(l, "checkedHere", of.length)}</h6>
              )}
              {from && <Carried chosen={chosen} from={from} n={of.length} />}
              <Rows chosen={chosen} judged={of} opens={opens} />
            </div>
          );
        })}
    </div>
  );
}

const carriedFrom = (id: string) => `review-carried-${id}`;

function Carried({ chosen, from, n }: { chosen: Chosen; from: string; n: number }) {
  const l = useLabels();
  return (
    <h6 className="text-xs text-muted">
      <Phrase
        label={count(l, "carriedFrom", n)}
        values={{
          id: (
            <Link
              to="/specs/$month/$day/review"
              params={chosen.params}
              search={{ rv: from }}
              resetScroll={false}
              id={carriedFrom(from)}
              className={`${underRow} font-mono`}
              translate="no"
            >
              {from}
            </Link>
          ),
        }}
      />
    </h6>
  );
}

function Rows({ chosen, judged, opens }: { chosen: Chosen; judged: Judged[]; opens: boolean }) {
  return (
    <RowList>
      {judged.map((each) => (
        <Row key={each.id} chosen={chosen} judged={each} opens={opens} />
      ))}
    </RowList>
  );
}

const originOf = (id: string) => `review-result-${id}`;

// returnsTo tells whether Back leads to a link that the row of a criterion opens.
const returnsTo = (id: string, focus: string) => focus.includes(`${originOf(id)}-`);

// groupsOf puts together the criteria with one result that one evaluation
// passed later, the worst result first.
function groupsOf({ spec, evaluation }: Chosen, judged: Judged[]): Group[] {
  const words = Object.keys(counted);
  const groups: Group[] = [];
  for (const each of judged) {
    const { word } = each.result;
    const later = passedAfter(spec, evaluation, each.id);
    const group = groups.find((other) => other.word === word && other.later === later);
    if (group) group.judged.push(each);
    else groups.push({ word, later, judged: [each] });
  }
  return groups.toSorted((a, b) => words.indexOf(a.word) - words.indexOf(b.word));
}

// Row is a criterion with its title. The findings behind a result that does not
// pass stand at its end.
function Row({
  chosen: { spec, params },
  judged: { id, result },
  opens,
}: {
  chosen: Chosen;
  judged: Judged;
  opens: boolean;
}) {
  const l = useLabels();
  const { returnFocus } = useNavigation();
  const { word, findings, text, sources, line } = result;
  const origin = originOf(id);
  const [open, setOpen] = useState(() => opens || returnsTo(id, returnFocus));
  const criterion = spec.records.requirements.criteria.find((each) => each.id === id);
  return (
    <NamedRow
      title={criterion?.text ?? { label: l.notDeclared }}
      link={
        <button
          type="button"
          id={origin}
          aria-expanded={open}
          onClick={() => setOpen(!open)}
          className={`cursor-pointer text-left text-accent ${rowLink}`}
        >
          <span className="relative">{id}</span>
        </button>
      }
      end={
        <span className="flex items-baseline gap-x-2.5 before:-me-2.5 before:content-['\200b']">
          {/* On a phone each line leaves room for the targets of the one under it. */}
          <span className="flex min-w-0 flex-wrap items-baseline gap-x-2.5 gap-y-7 @md:justify-end desk:gap-y-1">
            {findings.map((finding) => (
              <Link
                key={finding}
                to="/specs/$month/$day/review"
                params={params}
                search={{ finding }}
                resetScroll={false}
                id={`${origin}-${finding}`}
                className={`${endLink} font-mono`}
                translate="no"
              >
                {finding}
              </Link>
            ))}
          </span>
          <span className={`hidden shrink-0 self-start @md:flex ${open ? "rotate-180" : ""}`}>
            <Icon name="chevron-down" />
          </span>
        </span>
      }
      data-result={word}
      data-criterion={id}
    >
      {open && (
        <div className="space-y-2 px-2 pt-0.5 pb-3 @md:pl-[5.25rem]" data-result-text="">
          {text && (
            <p className="max-w-measure text-sm/record break-words" data-written="">
              <Proof origin={origin} text={text} sources={sources} params={params} />
            </p>
          )}
          <p className="flex flex-wrap items-baseline gap-x-4 text-xs">
            {criterion && spec.summary.plan && (
              <Link
                to="/specs/$month/$day/trace"
                params={params}
                search={{ ac: id }}
                id={`${origin}-trace`}
                className={underRow}
              >
                {fill(l.traceCriterion, { id })}
              </Link>
            )}
            <LineLink id={`${origin}-line`} params={params} record="review" line={line} bare />
          </p>
        </div>
      )}
    </NamedRow>
  );
}

const underRow =
  "inline-flex min-h-target items-center rounded-control text-accent hover:underline desk:min-h-0";
