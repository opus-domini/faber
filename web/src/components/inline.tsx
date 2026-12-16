import { Fragment } from "react";
import { pieces, spans } from "./code-spans";

// Inline draws a text of a record with its code spans as code, and the rest
// as text. A code span is drawn in pieces that hold no break of their own, so
// a line breaks at a space or after a slash, never at a hyphen, and the clamp
// of a row drops a piece whole; only a piece wider than its line breaks inside.
export function Inline({ text }: { text: string }) {
  return (
    <>
      {spans(text).map((span, i) =>
        span.code ? (
          <code
            key={i}
            className="rounded-chip bg-code px-1 text-inline-code box-decoration-clone [overflow-wrap:anywhere]"
          >
            {pieces(span.text).map((piece, j, all) =>
              piece.startsWith(" ") ? (
                piece
              ) : (
                <Fragment key={j}>
                  {j > 0 && !all[j - 1]!.startsWith(" ") && <wbr />}
                  <span className="inline-block max-w-full">{piece}</span>
                </Fragment>
              ),
            )}
          </code>
        ) : (
          <Fragment key={i}>{span.text}</Fragment>
        ),
      )}
    </>
  );
}
