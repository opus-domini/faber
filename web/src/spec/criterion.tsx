import { createContext, useContext, useRef, useState, type ReactNode } from "react";
import type { Criterion, Examples, Scenario, Step } from "../api.gen";
import { Icon } from "../components/icons";
import { Inline } from "../components/inline";
import { fill, useLabels } from "../i18n/labels";
import { useSpec } from "./context";
import { CriterionChip } from "./marks";
import { useNavigation } from "../navigation/place";
import { RequirementLinks, returningToCriterion } from "./requirement-links";

// Read can supply the inline content of lines with internal record links.
// Other views only need text. Substitution always operates on text nodes.
type Fill = (text: string) => string;
export const CriterionLines = createContext<ReadonlyMap<number, (fill: Fill) => ReactNode>>(
  new Map(),
);

function CriterionText({
  value,
  fill = identity,
}: {
  value: { line: number; text: string };
  fill?: Fill;
}) {
  const render = useContext(CriterionLines).get(value.line);
  return render ? render(fill) : <Inline text={fill(value.text)} />;
}

function identity(text: string) {
  return text;
}

export function CriterionTitle({
  criterion,
  preview = false,
  action,
}: {
  criterion: Criterion;
  preview?: boolean;
  action?: ReactNode;
}) {
  return (
    <div
      className="flex flex-wrap items-center gap-x-2 gap-y-1 text-left"
      data-line={criterion.line}
    >
      <CriterionChip id={criterion.id} />
      <strong className="min-w-0 flex-1 basis-48 font-semibold wrap-anywhere" data-written="">
        <CriterionText value={criterion} />
      </strong>
      <RequirementLinks criterion={criterion} preview={preview} />
      {action}
    </div>
  );
}

// Plan and Review keep the observed evidence and result visible when collapsed.
export function CriterionDetails({ criterion }: { criterion: Criterion }) {
  const l = useLabels();
  const { returnFocus } = useNavigation();
  return (
    <details
      open={returningToCriterion(returnFocus, criterion.id)}
      className="group text-sm"
      data-criterion-details={criterion.id}
    >
      <summary className="flex min-h-target cursor-pointer list-none items-start gap-1.5 rounded-control py-1 text-accent hover:underline desk:min-h-0">
        <span className="mt-0.5 shrink-0 group-open:rotate-90">
          <Icon name="chevron-right" />
        </span>
        <span className="sr-only">
          {l.showWholeCriterion} · <span translate="no">{criterion.id}</span> ·{" "}
        </span>
        <span className="min-w-0 wrap-anywhere" data-written="">
          <Inline text={criterion.text} />
        </span>
      </summary>
      <div className="pb-1">
        <div className="mb-2">
          <RequirementLinks criterion={criterion} />
        </div>
        <CriterionBody criterion={criterion} />
      </div>
    </details>
  );
}

export function CriterionBody({ criterion }: { criterion: Criterion }) {
  // The same row index can describe a different case in a new revision.
  const digest = useSpec().data.records.requirements.digest;
  const l = useLabels();
  return (
    <div
      className="space-y-3 text-left leading-relaxed wrap-anywhere"
      data-acceptance={criterion.id}
    >
      {criterion.constraints.length > 0 && (
        <div className="space-y-1 rounded-control bg-warning-ground px-3 py-2 text-warning">
          <div className="text-xs font-semibold tracking-wider uppercase">
            {criterion.constraints.length === 1 ? l.constraint : l.constraints}
          </div>
          {criterion.constraints.map((constraint) => (
            <div key={constraint.line} data-line={constraint.line} data-written="">
              <CriterionText value={constraint} />
            </div>
          ))}
        </div>
      )}
      {criterion.scenarios.map((scenario) => (
        <ScenarioSteps key={`${digest}-${criterion.id}-${scenario.line}`} scenario={scenario} />
      ))}
      {criterion.notes.map((note) => (
        <div
          key={note.line}
          className="rounded-control bg-muted-ground px-3 py-2 text-sm text-muted"
          data-line={note.line}
          data-written=""
        >
          <CriterionText value={note} />
        </div>
      ))}
    </div>
  );
}

// Selection is local to this outline. A row illustrates the contract and has
// no execution state or review result of its own.
function ScenarioSteps({ scenario }: { scenario: Scenario }) {
  const l = useLabels();
  const [selected, setSelected] = useState<number>();
  const { title, examples, steps } = scenario;
  const values = selected === undefined ? undefined : examples?.rows[selected];
  const numberActions = steps.filter((step) => step.keyword === "When").length > 1;
  let action = 0;
  const rows = [];
  for (const step of steps) {
    const numbered = numberActions && step.keyword === "When";
    if (numbered) action++;
    rows.push(
      <StepRow
        key={step.line}
        step={step}
        action={numbered ? action : 0}
        fill={examples && values ? (text) => substitute(text, examples.columns, values) : identity}
      />,
    );
  }
  return (
    <div className="space-y-2" data-scenario={scenario.line}>
      {title && (
        <div className="flex flex-wrap items-baseline gap-x-2" data-line={scenario.line}>
          <span className="text-xs font-semibold tracking-wider text-muted uppercase">
            {examples ? l.scenarioOutline : l.scenario}
          </span>
          <strong className="font-semibold" data-written="">
            <CriterionText value={{ text: title, line: scenario.line }} />
          </strong>
        </div>
      )}
      <div
        className="rounded-control border border-line bg-panel py-1"
        aria-live={examples ? "polite" : undefined}
      >
        {rows}
      </div>
      {examples && (
        <ExampleTable
          examples={examples}
          title={title}
          selected={values ? selected : undefined}
          select={setSelected}
        />
      )}
    </div>
  );
}

function substitute(text: string, columns: string[], values: string[]) {
  return text.replace(
    /<([^<>]+)>/g,
    (token, name: string) => values[columns.indexOf(name)] ?? token,
  );
}

function StepRow({ step, action, fill }: { step: Step; action: number; fill: Fill }) {
  const { phase, keyword } = step;
  const color =
    phase === "Given" ? "text-context" : phase === "When" ? "text-accent" : "text-success";
  return (
    <div
      data-line={step.line}
      data-phase={phase}
      className={`grid grid-cols-[4rem_minmax(0,1fr)] desk:grid-cols-[4.75rem_minmax(0,1fr)] items-baseline gap-x-2 px-2 py-0.5 desk:px-3 ${
        action > 1 ? "mt-1 border-t border-line pt-1.5" : ""
      }`}
    >
      <span
        className={`flex items-baseline gap-1.5 font-mono text-sm ${color} ${keyword === phase ? "font-semibold" : "pl-4"}`}
        translate="no"
      >
        {keyword}
        {action > 0 && (
          <span
            className="rounded-chip bg-selected px-1 text-xs font-medium tabular-nums"
            aria-hidden="true"
          >
            {action}
          </span>
        )}
      </span>
      <span data-written="">
        <CriterionText value={step} fill={fill} />
      </span>
    </div>
  );
}

function ExampleTable({
  examples,
  title,
  selected,
  select,
}: {
  examples: Examples;
  title: string;
  selected: number | undefined;
  select: (index: number | undefined) => void;
}) {
  const l = useLabels();
  const activeRow = useRef<HTMLButtonElement>(null);
  return (
    <div data-examples="">
      <div
        className="flex flex-wrap items-center justify-between gap-x-3 text-xs"
        data-line={examples.line}
      >
        <span className="font-semibold tracking-wider text-muted uppercase">
          {l.examples} · {examples.rows.length}
        </span>
        <button
          type="button"
          onClick={() => {
            activeRow.current?.focus();
            select(undefined);
          }}
          disabled={selected === undefined}
          className="min-h-target text-sm text-accent enabled:cursor-pointer enabled:hover:underline disabled:text-muted desk:min-h-8"
        >
          {selected === undefined ? l.chooseExample : l.showTemplate}
        </button>
      </div>
      <div className="overflow-x-auto rounded-control border border-line">
        <table
          className="table w-full border-collapse text-left text-sm"
          aria-label={`${l.examples} · ${title}`}
        >
          <thead>
            <tr className="bg-sunk text-muted" data-line={examples.header_line}>
              <th scope="col" className="w-11 text-center">
                #
              </th>
              {examples.columns.map((name) => (
                <th
                  key={name}
                  scope="col"
                  className="px-2 py-1 font-mono text-xs font-semibold"
                  translate="no"
                >
                  {name}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {examples.rows.map((row, i) => (
              <tr
                key={i}
                data-line={examples.header_line + 2 + i}
                className={`relative border-t border-line ${selected === i ? "bg-selected text-accent" : "hover:bg-hover"}`}
              >
                <th scope="row" className="text-center font-medium">
                  <button
                    ref={selected === i ? activeRow : undefined}
                    type="button"
                    aria-label={fill(l.useExample, { n: i + 1, values: row.join(", ") })}
                    aria-pressed={selected === i}
                    onClick={() => select(selected === i ? undefined : i)}
                    className="inline-flex min-h-target min-w-target cursor-pointer items-center justify-center gap-1 text-accent after:absolute after:inset-0 focus-visible:-outline-offset-2 desk:min-h-8"
                  >
                    {selected === i ? <Icon name="check" /> : i + 1}
                  </button>
                </th>
                {row.map((value, j) => (
                  <td key={j} className="px-2 py-1" data-written="">
                    {value}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
