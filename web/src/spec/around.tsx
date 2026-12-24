import { useLinkProps, type LinkProps } from "@tanstack/react-router";
import type { ComponentProps } from "react";
import { fill, useLabels } from "../i18n/labels";
import { Icon } from "../components/icons";

type To = Omit<LinkProps, "children">;

// Around leads from the chosen row of a list to the ones before and after it,
// from the head of its detail. A faint arrow stands where there is none, so
// neither moves. On a phone the detail is a screen of its own, and a view can
// draw them beside the way back.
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
  if (ids.length < 2) return null;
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
      className={screen ? "-mr-2 flex shrink-0" : "ml-auto hidden gap-1 desk:flex"}
      data-around=""
    >
      {arrow("previous")}
      {arrow("next")}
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
