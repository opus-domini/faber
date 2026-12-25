import { useLinkProps, type LinkProps } from "@tanstack/react-router";
import { use, type ComponentProps } from "react";
import { Icon } from "../components/icons";
import { BesideDetail } from "../components/list-choice";
import { fill, useLabels } from "../i18n/labels";

type To = Omit<LinkProps, "children">;

// Around leads from the chosen row of a list to the ones before and after it,
// from the head of its detail. A faint arrow stands where there is none, so
// neither moves. On a phone the detail is a screen of its own, and a view can
// draw them beside the way back. Where the reader can hide the list, the button
// for it stands before them: the right edge of the detail does not move, so
// pressing again in the same place brings the list back, but where the page has
// to leave its top for the text or the row. While the list is hidden, the place of
// the row in it stands there too.
export function Around({
  origin,
  ids,
  id,
  linkTo,
  screen = false,
}: {
  // The start of the DOM IDs of the two arrows.
  origin: string;
  // The rows of the list, in its order.
  ids: string[];
  id: string;
  linkTo: (id: string) => To;
  // Whether they stand beside the way back of a phone.
  screen?: boolean;
}) {
  const l = useLabels();
  const beside = use(BesideDetail);
  const list = screen ? undefined : beside;
  if (ids.length < 2 && !list) return null;
  const at = ids.indexOf(id);
  const arrow = (which: "previous" | "next") => {
    const other = at < 0 ? undefined : ids[which === "previous" ? at - 1 : at + 1];
    return (
      <Arrow
        id={`${origin}-${which}`}
        icon={which === "previous" ? "chevron-left" : "chevron-right"}
        link={linkTo(other ?? id)}
        label={
          other
            ? fill(which === "previous" ? l.previousItem : l.nextItem, { id: other })
            : which === "previous"
              ? l.firstOfList
              : l.lastOfList
        }
        leads={other !== undefined}
        size={screen ? "size-target" : "size-7"}
      />
    );
  };
  return (
    <span
      className={
        screen ? "-mr-2 flex shrink-0" : "ml-auto hidden shrink-0 gap-1 self-start desk:flex"
      }
      data-around=""
    >
      {list?.hidden && at >= 0 && (
        <span className="mr-1 self-center text-muted" data-at={at + 1}>
          {fill(l.someOf, { n: at + 1, total: ids.length })}
        </span>
      )}
      {list && (
        <button
          type="button"
          onClick={list.toggle}
          id="list-toggle"
          aria-label={list.hidden ? l.showList : l.hideList}
          title={list.hidden ? l.showList : l.hideList}
          aria-expanded={!list.hidden}
          className="flex size-7 items-center justify-center rounded-control text-accent hover:bg-hover"
        >
          <Icon name="panel-left" />
        </button>
      )}
      {ids.length > 1 && (
        <>
          {arrow("previous")}
          {arrow("next")}
        </>
      )}
    </span>
  );
}

// Arrow stays the same element at an end of the list, where it leads nowhere,
// so it keeps the focus of the press that got there.
function Arrow({
  id,
  icon,
  link,
  label,
  leads,
  size,
}: {
  id: string;
  icon: "chevron-left" | "chevron-right";
  link: To;
  label: string;
  leads: boolean;
  size: string;
}) {
  // A link to the row itself, at an end, would count as the current page.
  const {
    "aria-current": _current,
    disabled: _disabled,
    ...props
  } = useLinkProps({ ...link, resetScroll: false, disabled: !leads }) as ComponentProps<"a"> & {
    disabled?: boolean;
  };
  return (
    <a
      {...props}
      id={id}
      aria-label={label}
      title={label}
      tabIndex={leads ? undefined : -1}
      className={`flex items-center justify-center rounded-control ${size} ${leads ? "text-accent hover:bg-hover" : "text-muted opacity-50"}`}
    >
      <Icon name={icon} />
    </a>
  );
}
