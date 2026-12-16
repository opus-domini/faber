import { Fragment, type ReactNode } from "react";

// Phrase writes a label with an element in the place of each {name}, so that
// an ID or a revision keeps its own element inside a sentence of the language.
export function Phrase({ label, values }: { label: string; values: Record<string, ReactNode> }) {
  const parts = label.split(/\{(\w+)\}/);
  return (
    <>
      {parts.map((part, i) =>
        i % 2 === 0 ? (
          part
        ) : (
          <Fragment key={i}>{part in values ? values[part] : `{${part}}`}</Fragment>
        ),
      )}
    </>
  );
}
