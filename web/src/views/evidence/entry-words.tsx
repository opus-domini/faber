import { Icon } from "../../components/icons";
import { inkClass, lookOf } from "../../components/states";
import { takesAway } from "../../domain/entries";
import { useLabels } from "../../i18n/labels";
import { statusLabel } from "../../i18n/status";

// EntryWords is what an entry did, as the words it writes behind one icon. An
// entry that took a mark away has the color of that in its icon, and in its
// word too while an item it left open waits for its mark.
export function EntryWords({ words, open }: { words: string[]; open: boolean }) {
  const l = useLabels();
  const took = words.find(takesAway);
  const look = lookOf(took ?? words[0] ?? "");
  const ink = took ? inkClass[look.tone] : "";
  return (
    <span
      className={`inline-flex items-baseline gap-1.5 whitespace-nowrap ${open ? ink : ""}`}
      data-entry-words={words.join()}
    >
      <span className={`flex self-center [&>svg]:size-3.5 ${ink}`}>
        <Icon name={look.icon} />
      </span>
      <span>{words.map((word) => statusLabel(l, word)).join(" · ")}</span>
    </span>
  );
}
