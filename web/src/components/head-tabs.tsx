import { Children, type ReactNode } from "react";

// HeadTabs is the head of a list that chooses what the list holds. Every choice
// is a name and a count in a part of its own, all as wide, so none weighs more
// than another. Up to seven stand on one line where the list has the width for
// the longest name in each part. More of them, or a narrow list, make even rows.
export function HeadTabs({
  label,
  data,
  children,
}: {
  label: string;
  data: string;
  children: ReactNode;
}) {
  return (
    <nav aria-label={label} className="border-b border-line px-1.5" data-segments={data}>
      <ul className={`-mb-px grid ${rowsOf(Children.count(children))}`}>{children}</ul>
    </nav>
  );
}

function rowsOf(choices: number): string {
  if (choices <= few) return "auto-cols-fr grid-flow-col";
  if (choices === 5) return "grid-cols-3 @min-[20rem]:grid-cols-5";
  if (choices === 6) return "grid-cols-3 @min-[24rem]:grid-cols-6";
  if (choices === 7) return "grid-cols-4 @min-[27rem]:grid-cols-7";
  return "grid-cols-4";
}

// A few choices keep the count beside the name where the list has the width,
// and more of them keep it under the name.
const few = 4;

export function headTab(current: boolean, choices: number): string {
  const beside =
    choices > few ? "" : "@min-[23rem]:flex-row @min-[23rem]:gap-1.5 @min-[23rem]:text-sm";
  return `flex min-h-13 flex-col items-center justify-center border-y-2 border-transparent px-1 text-xs font-medium whitespace-nowrap ${beside} ${
    current ? "border-b-accent text-accent" : "text-muted hover:text-ink"
  }`;
}

export function HeadTabLabel({ name, n, current }: { name: string; n: number; current: boolean }) {
  return (
    <>
      <span className="caps-middle">{name}</span>{" "}
      <b
        className={`text-sm caps-middle ${n === 0 ? "font-normal" : "font-semibold"} ${current || n === 0 ? "" : "text-ink"}`}
        data-filter-count=""
      >
        {n}
      </b>
    </>
  );
}
