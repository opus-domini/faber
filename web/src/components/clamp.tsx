import { useLayoutEffect, useRef, useState } from "react";

// useClamp shows the first three lines of a text that a detail holds beside
// its main one, an entry of a history or a criterion, and the rest on
// request: the request is offered only when the text, at the width it has,
// needs more. A text that is always whole is never clamped.
export function useClamp<T extends HTMLElement>(always = false) {
  const [whole, setWhole] = useState(false);
  const [overflows, setOverflows] = useState(false);
  const ref = useRef<T>(null);
  const clamped = !always && !whole;
  useLayoutEffect(() => {
    const text = ref.current;
    if (!text || !clamped) return;
    const measure = () => setOverflows(text.scrollHeight > text.clientHeight + 1);
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(text);
    return () => observer.disconnect();
  }, [clamped]);
  return {
    ref,
    className: clamped ? "line-clamp-3" : "",
    offered: whole || (clamped && overflows),
    whole,
    toggle: () => setWhole(!whole),
  };
}

// moreButton asks for the entries or the rows that a part keeps behind their
// count.
export const moreButton =
  "inline-flex min-h-target items-center rounded-control text-sm font-medium text-accent underline underline-offset-4 desk:min-h-6";

// ClampToggle asks for the rest of a clamped text, or for less of it again.
export function ClampToggle({
  clamp,
  more,
  less,
}: {
  clamp: { whole: boolean; toggle: () => void };
  more: string;
  less: string;
}) {
  return (
    <button
      type="button"
      onClick={clamp.toggle}
      aria-expanded={clamp.whole}
      className="min-h-target rounded-control border border-line px-2 text-xs font-medium text-accent hover:bg-hover desk:min-h-7"
    >
      {clamp.whole ? less : more}
    </button>
  );
}
