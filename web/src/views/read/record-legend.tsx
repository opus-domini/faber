import type { Document, Item } from "../../api.gen";
import { Icon } from "../../components/icons";
import { useLabels, type Labels } from "../../i18n/labels";
import { DeclarationPill } from "../../spec/marks";

const scope = ["G", "NG", "FR", "NFR", "AC", "IMP", "RISK", "Q", "DEC", "AMD"] as const;
const work = ["TASK", "VAL", "CLOSE", "FINAL", "EV", "EVAL", "REV", "REC", "REF"] as const;
const families = [...scope, ...work];

function familiesOf(record: Document, items: Item[]) {
  const present = new Set(
    [
      ...Object.keys(record.rules),
      ...[
        record.scope,
        record.criteria,
        record.impacts,
        record.choices,
        record.items,
        record.final,
        items,
        record.events,
        record.evaluations,
        record.findings,
        record.recommendations,
        record.references,
      ].flatMap((list) => list.map(({ id }) => id)),
      ...record.evaluations.flatMap(({ results }) => results.flatMap(({ ids }) => ids)),
    ].map((id) => id.replace(/^M\d+\./, "").match(/^[A-Z]+/)?.[0]),
  );
  return families.filter((family) => present.has(family));
}

// An item of the plan writes its milestone before its family.
function sample(family: (typeof families)[number]) {
  return ["TASK", "VAL", "CLOSE"].includes(family) ? `M01.${family}` : `${family}-`;
}

// RecordLegend explains the IDs, the arrows and the steps the record on screen
// uses, and nothing it does not.
export function RecordLegend({ document, items }: { document: Document; items: Item[] }) {
  const l = useLabels();
  const present = familiesOf(document, items);
  if (!present.length) return null;
  const rows: [keyof Labels, [string, string][]][] = [
    [
      "legendLinks",
      [
        ["→", l.legendForward],
        ["←", l.legendBack],
        ["┄", l.legendAway],
      ],
    ],
  ];
  if (document.criteria.length)
    rows.push([
      "legendSteps",
      [
        ["Given", l.legendGiven],
        ["When", l.legendWhen],
        ["Then", l.legendThen],
      ],
    ]);
  return (
    <>
      <button
        type="button"
        id="read-legend-button"
        popoverTarget="read-legend"
        aria-label={l.legend}
        title={l.legend}
        className="flex size-target items-center justify-center rounded-control border border-line text-sm font-semibold hover:bg-hover desk:size-8"
      >
        <span translate="no">?</span>
      </button>
      <div
        id="read-legend"
        popover="auto"
        role="dialog"
        aria-label={l.legend}
        className="relation-list legend"
      >
        <div className="flex items-center justify-between border-b border-line pl-3 text-sm font-semibold">
          {l.legend}
          <button
            type="button"
            popoverTarget="read-legend"
            popoverTargetAction="hide"
            aria-label={l.close}
            title={l.close}
            className="flex size-target items-center justify-center rounded-control text-muted hover:bg-hover"
          >
            <Icon name="x" />
          </button>
        </div>
        <div className="space-y-3 overflow-y-auto p-3 text-sm">
          <h4 className="text-xs font-semibold text-muted">{l.legendIDs}</h4>
          <dl className="legend-rows">
            {present.map((family) => (
              <div key={family}>
                <dt>
                  <DeclarationPill id={sample(family)} name={family} size="sm" />
                </dt>
                <dd>{l[`family${family}`]}</dd>
              </div>
            ))}
          </dl>
          {rows.map(([title, entries]) => (
            <div key={title} className="space-y-2">
              <h4 className="text-xs font-semibold text-muted">{l[title]}</h4>
              <dl className="legend-rows">
                {entries.map(([sign, meaning]) => (
                  <div key={sign}>
                    <dt className="font-mono font-semibold" translate="no">
                      {sign}
                    </dt>
                    <dd>{meaning}</dd>
                  </div>
                ))}
              </dl>
            </div>
          ))}
        </div>
      </div>
    </>
  );
}
