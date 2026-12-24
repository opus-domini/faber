import { useEffect, useState, type ReactNode } from "react";
import { fill, useLabels } from "../i18n/labels";

// A short menu needs no filter: its choices fit on the screen together.
const filteredFrom = 9;

export const pickLink =
  "block min-h-target rounded-control px-2.5 py-2 text-sm text-ink hover:bg-hover desk:min-h-0";

// PickMenu is the list of milestones that a button opens, under the part of the
// page with the class menu-anchor. A long one is filtered by ID or by title, and
// opens whole each time.
export function PickMenu<Row extends { id: string; text: string }>({
  id,
  rows,
  apart,
  children,
}: {
  id: string;
  rows: Row[];
  // The row that a line sets apart from the ones before it.
  apart: string;
  // The link of a row, which closes the menu.
  children: (row: Row, close: () => void) => ReactNode;
}) {
  const l = useLabels();
  const [q, setQ] = useState("");
  const [open, setOpen] = useState(false);
  // The menu would cover what takes the focus after it or after its button.
  useEffect(() => {
    if (!open) return;
    const leave = ({ target }: FocusEvent) => {
      const menu = document.getElementById(id);
      const inside = target instanceof Element && target.closest(`#${id}, [popovertarget="${id}"]`);
      if (!inside) menu?.hidePopover();
    };
    document.addEventListener("focusin", leave);
    return () => document.removeEventListener("focusin", leave);
  }, [id, open]);
  const wanted = q.toLocaleLowerCase();
  const matching = rows.filter(
    (row) => !wanted || `${row.id} ${row.text}`.toLocaleLowerCase().includes(wanted),
  );
  const close = () => document.getElementById(id)?.hidePopover();
  return (
    <div
      id={id}
      popover="auto"
      onToggle={(event) => {
        setOpen(event.newState === "open");
        if (event.newState === "closed") setQ("");
      }}
      className="anchored-menu overflow-y-auto rounded-control border border-line bg-panel p-1.5 text-ink shadow-lg"
    >
      {rows.length >= filteredFrom && (
        <input
          type="search"
          value={q}
          onChange={(event) => setQ(event.target.value)}
          placeholder={l.filterSpecs}
          aria-label={l.filterSpecs}
          className="mb-1 min-h-target w-full rounded-control border border-line bg-panel px-3 placeholder:text-muted"
        />
      )}
      {matching.length === 0 ? (
        <p className="px-2 py-2 text-sm text-muted">{fill(l.noMilestoneMatch, { q })}</p>
      ) : (
        <ul className="space-y-0.5">
          {matching.map((row) => (
            <li key={row.id} className={row.id === apart ? "mt-1 border-t border-line pt-1" : ""}>
              {children(row, close)}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
