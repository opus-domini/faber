import type { Event, Item } from "../../api.gen";
import { openOn, superseded, wordsOf } from "../../domain/entries";
import { aroundOn } from "../../domain/log";
import { useLabels } from "../../i18n/labels";
import { useSpec } from "../../spec/context";
import { Part } from "../../spec/part";
import { EntryLink } from "./entry-link";
import { NamedRow, More, RowList, rowLink, useFold } from "../../spec/named-rows";
import { EntryWords } from "./entry-words";

const first = 3;

// Neighbors lists the other entries on the same items, after this one and then
// before it, the nearest first. The ones the head names are left out.
export function Neighbors({ entry, items, told }: { entry: Event; items: Item[]; told: string[] }) {
  const l = useLabels();
  const { earlier, later } = aroundOn(entry, useSpec().data.records.execution.events);
  const others = (entries: Event[]) => entries.filter(({ id }) => !told.includes(id));
  return (
    <>
      <Entries
        title={l.laterOnItems}
        step="later"
        of={entry.id}
        entries={others(later)}
        items={items}
      />
      <Entries
        title={l.earlierOnItems}
        step="earlier"
        of={entry.id}
        entries={others(earlier)}
        items={items}
      />
    </>
  );
}

function Entries({
  title,
  step,
  of,
  entries,
  items,
}: {
  title: string;
  step: "earlier" | "later";
  of: string;
  entries: Event[];
  items: Item[];
}) {
  const { execution } = useSpec().data.records;
  const origin = `${step}-${of}`;
  const fold = useFold(entries, first, ({ id }, focus) => focus === `entry-${origin}-${id}`);
  if (entries.length === 0) return null;
  return (
    <Part icon="scroll-text" title={title} aside={entries.length > 1 && entries.length} step={step}>
      <RowList more={<More id={`evidence-${step}-toggle`} fold={fold} />}>
        {fold.shown.map((entry) => {
          const past = superseded(entry, execution, items);
          return (
            <NamedRow
              key={entry.id}
              past={past}
              title={entry.title}
              end={
                <EntryWords
                  words={wordsOf(entry)}
                  open={openOn(entry, execution.events, items).length > 0}
                />
              }
              link={
                <EntryLink entry={entry.id} id={`entry-${origin}-${entry.id}`} className={rowLink}>
                  <span className="relative">{entry.id}</span>
                </EntryLink>
              }
            />
          );
        })}
      </RowList>
    </Part>
  );
}
