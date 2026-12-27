import { useLocation } from "@tanstack/react-router";
import { useEffect, useState, type ReactNode } from "react";
import { flushSync } from "react-dom";
import { Inline } from "../components/inline";
import { fill, useLabels } from "../i18n/labels";
import { useNavigation } from "../navigation/place";

// The parts of a detail list what they name in rows of one shape: an ID, the
// title behind it, and at the end what the record says of it.
export function RowList({ children, more }: { children: ReactNode; more?: ReactNode }) {
  return (
    <div className="-mt-1 space-y-1.5">
      <ul className="-mx-2 text-sm">{children}</ul>
      {more}
    </div>
  );
}

// rowLink is the link of a row, on its ID. It covers the row, under the links
// that the end of the row holds. On a phone its own box is a whole target too,
// and takes no more room in the row for that.
export const rowLink =
  "-my-3.5 inline-block min-w-target rounded-control py-3.5 before:absolute before:inset-0 before:rounded-control hover:before:bg-hover desk:my-0 desk:min-w-0 desk:py-0";

// endLink is a link at the end of a row. Its target grows over its own row.
export const endLink =
  "pointer-events-auto -mt-7 inline-block min-w-target pt-7 text-accent hover:underline desk:mt-0 desk:min-w-0 desk:pt-0";

export function NamedRow({
  link,
  title,
  end,
  past = false,
  children,
  ...data
}: {
  // The ID, in the link to what it names.
  link: ReactNode;
  // The title as its record writes it, or a label of the interface.
  title: string | { label: string };
  end?: ReactNode;
  past?: boolean;
  // What the row opens, under its title and out of the reach of its link.
  children?: ReactNode;
  [name: `data-${string}`]: string;
}) {
  const row = (
    <>
      <span className="font-mono text-xs font-semibold" translate="no">
        {link}
      </span>
      <span
        className="pointer-events-none relative min-w-0 break-words"
        data-written={typeof title === "string" ? "" : undefined}
      >
        {typeof title === "string" ? <Inline text={title} /> : title.label}
      </span>
      {end && (
        <span className="pointer-events-none relative z-1 col-start-2 text-xs text-muted @md:col-start-3">
          {end}
        </span>
      )}
    </>
  );
  const shape =
    "relative grid min-h-target grid-cols-[4rem_minmax(0,1fr)] items-baseline gap-x-3 px-2 py-1.5 desk:min-h-0 desk:py-1 @md:grid-cols-[4rem_minmax(0,1fr)_fit-content(50%)]";
  const ink = past ? "text-muted" : "";
  return children === undefined ? (
    <li className={`${shape} ${ink}`} data-past={past ? "" : undefined} {...data}>
      {row}
    </li>
  ) : (
    <li className={ink} data-past={past ? "" : undefined} {...data}>
      <div className={shape}>{row}</div>
      {children}
    </li>
  );
}

// useFold keeps the first rows of a long list and the others behind a button.
// A list never hides just one or two. A chosen row among the hidden ones, which
// wanted names, opens the list. Its name is its own in the view: each entry of the
// history remembers by it whether the list was open, and Back and Forward put that
// back, so the page has the length it was left with.
export function useFold<T>(all: T[], first: number, name: string, wanted?: string) {
  const { folds, traversed } = useNavigation();
  const entry = useLocation({ select: ({ state }) => state.__TSR_key ?? state.key });
  const place = `${entry} ${name}`;
  const [open, setOpen] = useState(false);
  const [at, setAt] = useState<{ place?: string; wanted: string | undefined }>({
    wanted: undefined,
  });
  if (place !== at.place || wanted !== at.wanted) {
    setAt({ place, wanted });
    const left = traversed && place !== at.place ? folds.get(place) : undefined;
    setOpen(left ?? (open || (wanted !== undefined && wanted !== at.wanted)));
  }
  useEffect(() => {
    folds.set(place, open);
  }, [folds, open, place]);
  const hidden = all.length > first + 2 ? all.length - first : 0;
  return {
    name,
    shown: hidden && !open ? all.slice(0, first) : all,
    hidden,
    open,
    toggle: () => setOpen(!open),
  };
}

// More is the button of a fold, right after its list.
export function More({
  fold: { name, hidden, open, toggle },
  className = "",
}: {
  fold: Omit<ReturnType<typeof useFold>, "shown">;
  className?: string;
}) {
  const l = useLabels();
  return hidden > 0 ? (
    <button
      type="button"
      onClick={({ currentTarget }) => {
        const list = currentTarget.previousElementSibling!;
        const before = list.children.length;
        flushSync(toggle);
        // The new rows push the button down, and stand before it. The ones that
        // go leave it where the reader can press it again.
        if (open) currentTarget.scrollIntoView({ block: "nearest" });
        else list.children[before]?.querySelector("a")?.focus();
      }}
      aria-expanded={open}
      id={`${name}-toggle`}
      className={`inline-flex min-h-target items-center rounded-control text-sm font-medium text-accent hover:underline desk:min-h-0 ${className}`}
    >
      {open ? l.showFewer : fill(l.showMore, { n: hidden })}
    </button>
  ) : null;
}
