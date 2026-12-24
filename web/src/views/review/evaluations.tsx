import { Link, useLocation } from "@tanstack/react-router";
import type { Evaluation } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { rowText } from "../../components/layout";
import { inkClass, verdictLook } from "../../components/states";
import { fatesOf, findingsAt } from "../../domain/verdicts";
import { count, fill, useLabels } from "../../i18n/labels";
import { Phrase } from "../../i18n/phrase";
import { verdictLabel } from "../../i18n/status";
import { useReveal } from "../../navigation/place";
import type { Chosen } from "./selection";

// Evaluations lists the evaluations by day, the newest first.
export function Evaluations({ chosen, implicit }: { chosen: Chosen; implicit: boolean }) {
  const l = useLabels();
  const { evaluations, evaluation: current } = chosen;
  const fromList = useLocation({ select: (location) => location.state.fromList });
  useReveal(fromList ? undefined : `review-rv-${current.id}`, "center", implicit);
  return (
    <ol className="space-y-2 p-1.5" data-evaluations="">
      {daysOf(evaluations).map(({ date, of }) => (
        <li key={of[0]!.id}>
          <h4
            className="flex min-h-8 items-center px-2.5 text-xs font-semibold text-muted"
            data-day={date}
          >
            {date === "unrecorded" ? l.dateUnrecorded : date}
          </h4>
          <ol className="space-y-0.5">
            {of.map((evaluation) => (
              <li key={evaluation.id}>
                <Row
                  chosen={chosen}
                  evaluation={evaluation}
                  chosenAs={evaluation === current ? (implicit ? "first" : "") : undefined}
                />
              </li>
            ))}
          </ol>
        </li>
      ))}
    </ol>
  );
}

// daysOf splits the evaluations where the date changes.
function daysOf(evaluations: Evaluation[]): { date: string; of: Evaluation[] }[] {
  const days: { date: string; of: Evaluation[] }[] = [];
  for (const evaluation of evaluations) {
    const last = days.at(-1);
    if (last?.date === evaluation.date) last.of.push(evaluation);
    else days.push({ date: evaluation.date, of: [evaluation] });
  }
  return days;
}

// Row is an evaluation in the list: its ID, its whole title, and under it its
// verdict and what became of what it found. A narrow list has the verdict beside
// the ID. One with nothing left open steps
// back, and only the verdict that stands now has the color of its word.
function Row({
  chosen: { spec, params, latest },
  evaluation,
  chosenAs,
}: {
  chosen: Chosen;
  evaluation: Evaluation;
  chosenAs: "" | "first" | undefined;
}) {
  const l = useLabels();
  const { raised } = findingsAt(spec, evaluation);
  const past = evaluation !== latest && raised.every(({ word }) => word === "Resolved");
  const look = verdictLook(evaluation.verdict);
  return (
    <Link
      to="/specs/$month/$day/review"
      params={params}
      search={{ rv: evaluation.id }}
      state={{ fromList: true }}
      resetScroll={false}
      id={`review-rv-${evaluation.id}`}
      className={`grid min-h-target grid-cols-[auto_minmax(0,1fr)] items-baseline gap-x-2.5 gap-y-0.5 rounded-control px-2.5 py-2 text-sm hover:bg-hover @min-[24.5rem]:grid-cols-[4.25rem_minmax(0,1fr)] ${past ? "text-muted" : "text-ink"}`}
      data-chosen={chosenAs}
      data-evaluation-row={evaluation.id}
      data-past={past ? "" : undefined}
    >
      <code className="text-xs/5 font-semibold" translate="no">
        {evaluation.id}
      </code>
      <span
        className={`col-span-full min-w-0 font-medium @min-[24.5rem]:col-span-1 @min-[24.5rem]:col-start-2 @min-[24.5rem]:row-start-1 ${rowText}`}
        data-written=""
      >
        <Inline text={evaluation.title} />
      </span>
      <span className="contents text-xs text-muted @min-[24.5rem]:col-start-2 @min-[24.5rem]:row-start-2 @min-[24.5rem]:flex @min-[24.5rem]:flex-wrap @min-[24.5rem]:items-baseline @min-[24.5rem]:justify-between @min-[24.5rem]:gap-x-3">
        <span
          className={`col-start-2 row-start-1 inline-flex items-baseline gap-1.5 whitespace-nowrap ${evaluation === latest ? inkClass[look.tone] : ""}`}
          data-verdict={evaluation.verdict}
        >
          <span className={`flex self-center [&>svg]:size-3.5 ${inkClass[look.tone]}`}>
            <Icon name={look.icon} />
          </span>
          {verdictLabel(l, evaluation.verdict)}
        </span>
        <span className="col-span-full whitespace-nowrap" data-left="">
          <Left spec={spec} evaluation={evaluation} latest={evaluation === latest} />
        </span>
      </span>
    </Link>
  );
}

// Left is what an evaluation leaves today: the latest says how much is open, and
// an earlier one where the findings it raised were resolved, or where the last of
// them was.
function Left({
  spec,
  evaluation,
  latest,
}: {
  spec: Chosen["spec"];
  evaluation: Evaluation;
  latest: boolean;
}) {
  const l = useLabels();
  const { raised } = findingsAt(spec, evaluation);
  const open = latest
    ? evaluation.open.length
    : raised.filter(({ word }) => word !== "Resolved").length;
  if (open > 0) {
    return (
      <span className="font-medium text-ink">
        {latest || open === raised.length
          ? fill(l.openCount, { n: open })
          : fill(l.someOpen, { n: raised.length, open })}
      </span>
    );
  }
  if (latest) return l.nothingOpen;
  if (raised.length === 0) return l.noNewFinding;
  const [last, ...others] = fatesOf(spec, raised);
  return (
    <Phrase
      label={
        others.length > 0
          ? fill(l.resolvedUpTo, { n: raised.length })
          : count(l, "resolvedIn", raised.length)
      }
      values={{ id: <code translate="no">{last!.evaluation}</code> }}
    />
  );
}
