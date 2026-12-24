import { Fragment } from "react";
import type { Event, Item } from "../../api.gen";
import {
  answerTo,
  openOn,
  settles,
  takesAway,
  wordsOf,
  type Named,
  type Since,
} from "../../domain/entries";
import { useLabels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";
import { useSpec } from "../../spec/context";
import { Part } from "../../spec/part";
import { EntryLink } from "./entry-link";
import { NamedRow, More, RowList, endLink, rowLink, useFold } from "../../spec/named-rows";
import { Milestone, PlanLink, useMilestoneTitle } from "./plan-link";
import { titlesOf } from "./titles";

const first = 8;

type NamedItem = Named["items"][number];

// About lists the items the entry names. One milestone is the subject of the
// part. Several stand over their items, and the ID of a final check says where
// it belongs. The end of a row has what became of the item since, where the
// head does not tell, or the word of the item, where the entry writes more than
// one.
export function About({ entry, named, since }: { entry: Event; named: Named[]; since: Since }) {
  const l = useLabels();
  const titleOf = useMilestoneTitle();
  const { events } = useSpec().data.records.execution;
  const words = new Set(named.flatMap((each) => each.items.map(({ word }) => word)));
  const origin = `evidence-${entry.id}`;
  // A milestone stands over its first item, and is hidden with it.
  const under = new Map(named.map(({ group, items }) => [items[0], group]));
  const fold = useFold(
    named.flatMap((each) => each.items),
    first,
    (each, focus) =>
      [each.id, `${each.id}-now`, under.get(each)].some((end) => focus === `${origin}-${end}`),
  );
  const alone = named.length === 1 && named[0]!.items.length > 0 ? named[0]!.group : undefined;
  // Several entries repaired this one, or one repaired a part of it.
  const { open, repairedBy, replacedBy } = since;
  const split = repairedBy.length > 1 || (open.n > 0 && open.n < open.total);
  const own = named.flatMap((each) => each.items.flatMap(({ item }) => item ?? []));
  const waiting = new Set(openOn(entry, events, own).map(({ id }) => id));

  // movedTo is the entry that answered for an item after this one. The head
  // already names the one that answered for all of them.
  const movedTo = ({ id, item, word }: NamedItem): { label: string; by: string } | undefined => {
    if (!item || waiting.has(id) || !standsElsewhere(item, word, entry)) return undefined;
    const answer = takesAway(word) ? answerTo(entry, id, events) : undefined;
    if (answer) return split ? { label: l.repairedBy, by: answer } : undefined;
    return replacedBy.length === 1 ? undefined : { label: l.restsNow, by: item.entry };
  };
  const itemRow = (each: NamedItem) => {
    const { id, item, word } = each;
    const short = id.split(".").at(-1)!;
    const moved = movedTo(each);
    return (
      <NamedRow
        key={id}
        past={moved !== undefined && !takesAway(word)}
        title={item?.text ?? ""}
        end={
          moved ? (
            <>
              {moved.label}{" "}
              <EntryLink
                entry={moved.by}
                id={`${origin}-${id}-now`}
                className={`${endLink} font-mono`}
              >
                <span translate="no">{moved.by}</span>
              </EntryLink>
            </>
          ) : split && waiting.has(id) ? (
            l.notRepaired
          ) : words.size > 1 ? (
            statusLabel(l, word)
          ) : undefined
        }
        data-item={id}
        link={
          <PlanLink id={id} origin={origin} className={rowLink}>
            <span className="relative">
              <span className="sr-only">{id.slice(0, -short.length)}</span>
              {short}
            </span>
          </PlanLink>
        }
      />
    );
  };
  return (
    <Part
      icon="list-checks"
      title={l[titlesOf(wordsOf(entry)).items]}
      subject={alone && alone !== "FINAL" && <Milestone group={alone} origin={origin} />}
      records={["plan"]}
      step="items"
    >
      <RowList more={<More id={`${origin}-items-toggle`} fold={fold} />}>
        {named.map(({ group, items: own }) => {
          const kept = own.filter((each) => fold.shown.includes(each));
          return own.length > 0 && kept.length === 0 ? null : (
            <Fragment key={group}>
              {!alone && (
                <NamedRow
                  past
                  title={titleOf(group)}
                  link={
                    <PlanLink id={group} origin={origin} className={rowLink}>
                      <span className="relative">{group}</span>
                    </PlanLink>
                  }
                />
              )}
              {kept.map(itemRow)}
            </Fragment>
          );
        })}
      </RowList>
    </Part>
  );
}

// An observation does not say where an item stands, so nothing moves it.
function standsElsewhere(item: Item, word: string, entry: Event): boolean {
  return settles(word) && item.entry !== "" && item.entry !== entry.id;
}
