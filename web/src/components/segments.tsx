import type { ReactNode } from "react";

// Segments is a filter of a list: one choice of a few, each a link that the
// address carries, with the count it holds.
export const segment =
  "flex min-h-target min-w-target items-center justify-center gap-1.5 rounded-chip px-3 text-sm font-medium whitespace-nowrap text-ink hover:bg-panel desk:min-h-8 desk:min-w-0";

export function Segments({
  label,
  labelledBy,
  data,
  children,
}: {
  label?: string;
  labelledBy?: string;
  data?: string;
  children: ReactNode;
}) {
  return (
    <span
      role="group"
      aria-label={label}
      aria-labelledby={labelledBy}
      className="inline-flex flex-wrap gap-0.5 rounded-control border border-line bg-sunk p-0.5"
      data-segments={data}
    >
      {children}
    </span>
  );
}
