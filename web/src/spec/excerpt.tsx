import { useLocation } from "@tanstack/react-router";
import { useMemo, useState } from "react";
import { flushSync } from "react-dom";
import type { Fragment } from "../api.gen";
import { useLabels } from "../i18n/labels";
import { useNavigation } from "../navigation/place";
import { openingOf } from "./nested";
import { RecordContent } from "./record-content";

// Excerpt shows how a long passage of a record begins, up to the end of a block,
// and the rest on request. Back finds it as the reader left it.
export function Excerpt({
  id,
  content,
  className = "text-sm/record",
}: {
  id: string;
  content: Fragment;
  className?: string;
}) {
  const l = useLabels();
  const navigation = useNavigation();
  const entry = useLocation({
    select: (location) => location.state.__TSR_key ?? location.state.key,
  });
  const place = `${entry} ${id}`;
  const [open, setOpen] = useState(() => navigation.traversed && navigation.opened.has(place));
  const opening = useMemo(() => openingOf(content.html), [content.html]);
  function toggle(button: HTMLElement) {
    const passage = button.parentElement!.firstElementChild!;
    const before = passage.children.length;
    flushSync(() => setOpen(!open));
    if (open) {
      navigation.opened.delete(place);
      button.scrollIntoView({ block: "nearest" });
      return;
    }
    navigation.opened.add(place);
    // The rest stands before the button, which it pushes down.
    const next = passage.children[before] as HTMLElement;
    next.tabIndex = -1;
    next.focus({ preventScroll: true });
  }
  return (
    <div className="space-y-1.5" data-excerpt={id}>
      <RecordContent content={open ? content : opening} className={className} data-written="" />
      {!opening.whole && (
        <button
          type="button"
          id={id}
          aria-expanded={open}
          onClick={({ currentTarget }) => toggle(currentTarget)}
          className="inline-flex min-h-target cursor-pointer items-center rounded-control text-sm font-medium text-accent hover:underline desk:min-h-0"
        >
          {open ? l.readLess : l.readAll}
        </button>
      )}
    </div>
  );
}
