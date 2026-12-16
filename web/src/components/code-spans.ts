// The text of an item, a criterion or an entry is Markdown that the server
// gives as written. Its code spans are the one part the interface draws: each
// becomes an element of code, and the rest stays text. Nothing else of the
// Markdown is read, so no text of a record ever becomes markup.

export interface Span {
  code: boolean;
  text: string;
}

// run gives the length of the run of backticks that starts at i.
function run(text: string, i: number): number {
  let n = 0;
  while (text[i + n] === "`") {
    n++;
  }
  return n;
}

// spans splits a text into its code spans and the text between them, as
// CommonMark reads a code span: a run of backticks closed by the next run of
// the same length. A run that nothing closes is text.
export function spans(text: string): Span[] {
  const out: Span[] = [];
  let from = 0;
  let i = 0;
  while (i < text.length) {
    if (text[i] !== "`") {
      i++;
      continue;
    }
    const n = run(text, i);
    let close = -1;
    for (let j = i + n; j < text.length;) {
      const m = run(text, j);
      if (m === n) {
        close = j;
        break;
      }
      j += Math.max(m, 1);
    }
    if (close < 0) {
      i += n;
      continue;
    }
    if (i > from) {
      out.push({ code: false, text: text.slice(from, i) });
    }
    let inner = text.slice(i + n, close).replace(/\n/g, " ");
    if (inner.startsWith(" ") && inner.endsWith(" ") && inner.trim() !== "") {
      inner = inner.slice(1, -1);
    }
    out.push({ code: true, text: inner });
    i = close + n;
    from = i;
  }
  if (from < text.length) {
    out.push({ code: false, text: text.slice(from) });
  }
  return out;
}

// pieces splits a code span where a line may break, as the server does in a
// record: each run of spaces is a piece of its own, and a word ends a piece
// after a slash that closes a part of a path, so a leading or a trailing slash
// never stands alone and a hyphen never ends a piece.
export function pieces(code: string): string[] {
  return code
    .split(/( +)|(?<=[^/ ]\/+)(?=[^ /])/)
    .filter((piece) => piece !== undefined && piece !== "");
}
