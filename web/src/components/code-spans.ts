// The text of an item, a criterion or an entry is Markdown that the server
// gives as written. Its code spans are the one part the interface draws: each
// becomes an element of code, a passage between two pairs of asterisks is
// strong, and the rest stays text. Nothing else of the Markdown is read, so no
// text of a record ever becomes markup.

export interface Span {
  code: boolean;
  text: string;
}

export interface Passage {
  strong: boolean;
  spans: Span[];
}

// passages splits a text where a pair of asterisks outside its code opens or
// closes a strong passage. A text with a pair that nothing closes, or with one
// that stands between spaces, keeps its asterisks.
export function passages(text: string): Passage[] {
  const all = spans(text);
  // Code counts as a letter here: it can stand at either end of a passage.
  const plain = all.map((span) => (span.code ? "x" : span.text)).join("");
  const marks = [...plain.matchAll(/\*\*+/g)];
  const paired = marks.every(({ 0: mark, index }, i) => {
    const inner = i % 2 === 0 ? plain[index + 2] : plain[index - 1];
    return mark === "**" && inner !== undefined && /\S/.test(inner);
  });
  if (marks.length === 0 || marks.length % 2 === 1 || !paired) {
    return [{ strong: false, spans: all }];
  }
  const out: Passage[] = [{ strong: false, spans: [] }];
  for (const span of all) {
    if (span.code) {
      out.at(-1)!.spans.push(span);
      continue;
    }
    span.text.split("**").forEach((part, i) => {
      if (i > 0) out.push({ strong: !out.at(-1)!.strong, spans: [] });
      if (part !== "") out.at(-1)!.spans.push({ code: false, text: part });
    });
  }
  return out.filter((passage) => passage.spans.length > 0);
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
