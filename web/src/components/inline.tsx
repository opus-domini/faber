import { Fragment } from "react";
import { isLong, passages, pieces, type Span } from "./code-spans";

// Inline draws a text of a record with its code spans as code, its strong
// passages as strong, and the rest as text.
export function Inline({ text }: { text: string }) {
  return passages(text).map(({ strong, spans }, i) =>
    strong ? (
      <strong key={i} className="font-semibold">
        <Spans spans={spans} />
      </strong>
    ) : (
      <Spans key={i} spans={spans} />
    ),
  );
}

// A code span is drawn in pieces that hold no break of their own, so a line
// breaks at a space or after a slash, never at a hyphen, and the clamp of a row
// drops a piece whole. One that can be wider than its line is plain text, which goes
// on in the next line, and so does the ground of its code, with no gap.
function Spans({ spans }: { spans: Span[] }) {
  return (
    <>
      {spans.map((span, i) =>
        span.code ? (
          <code
            key={i}
            className={`rounded-chip bg-code px-1 text-inline-code [overflow-wrap:anywhere] ${pieces(span.text).some(isLong) ? "box-decoration-slice" : "box-decoration-clone"}`}
          >
            {pieces(span.text).map((piece, j, all) =>
              piece.startsWith(" ") ? (
                piece
              ) : (
                <Fragment key={j}>
                  {j > 0 && !all[j - 1]!.startsWith(" ") && <wbr />}
                  {isLong(piece) ? piece : <span className="inline-block max-w-full">{piece}</span>}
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
