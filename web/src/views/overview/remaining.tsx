import { Link, type LinkProps } from "@tanstack/react-router";
import { Panel } from "../../components/panel";
import { waitingIn } from "../../domain/attention";
import { fill, useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { overviewRow, part } from "./rows";

// Remaining counts what is left to do outside the review, one row for each
// kind of work, each leading to the view that holds it. The findings and the
// criteria the review left open stand under its verdict, so they are not told
// again here. With nothing left there is nothing to say, and no part.
export function Remaining() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const { choices, points, milestones, final } = waitingIn(spec);
  const [choice] = choices;
  const [point] = points;
  const [milestone] = milestones;
  const row = (key: string, label: string, open: number, link: LinkProps) => (
    <li key={key}>
      <Link
        {...link}
        id={`overview-remaining-${key}`}
        className={`${overviewRow} justify-between px-4`}
        data-remaining={key}
      >
        <span>{label}</span>
        <span className="text-muted">{fill(l.openCount, { n: open })}</span>
      </Link>
    </li>
  );
  const rows = [
    choice &&
      row("choices", l.questionsAndDecisions, choices.length, {
        to: "/specs/$month/$day/read/$record",
        params: { ...params, record: choice.record },
        search: { line: choice.choice.line },
      }),
    point &&
      row("points", l.researchPoints, points.length, {
        to: "/specs/$month/$day/read/$record",
        params: { ...params, record: "research" },
        search: { line: point.line },
      }),
    milestone &&
      row(
        "items",
        l.planItems,
        milestones.reduce((sum, { open }) => sum + open, 0),
        { to: "/specs/$month/$day/plan", params, search: { m: milestone.id } },
      ),
    final > 0 &&
      row("final", l.finalChecks, final, {
        to: "/specs/$month/$day/plan",
        params,
        search: { m: "final" },
      }),
  ].filter(Boolean);
  if (rows.length === 0) return null;
  return (
    <Panel title={l.whatIsLeft} id="overview-remaining" frame={part}>
      <ul className="divide-y divide-line">{rows}</ul>
    </Panel>
  );
}
