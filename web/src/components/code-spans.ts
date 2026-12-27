// The text of an item, a criterion or an entry is Markdown that the server
// gives as written. Its code spans become elements of code and a passage
// between two pairs of asterisks is strong. A link is the text it shows. A
// character that the writer escaped stands alone, and the rest stays text, so no text of a record ever becomes
// markup.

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
  const all = spans(unlinked(text));
  // Code counts as a letter here: it can stand at either end of a passage.
  const plain = all.map((span) => (span.code ? "x" : span.text)).join("");
  const marks = [...plain.matchAll(/\*\*+/g)];
  const paired = marks.every(({ 0: mark, index }, i) => {
    const inner = i % 2 === 0 ? plain[index + 2] : plain[index - 1];
    return mark === "**" && inner !== undefined && /\S/.test(inner);
  });
  if (marks.length === 0 || marks.length % 2 === 1 || !paired) {
    return [{ strong: false, spans: all.map((s) => (s.code ? s : { ...s, text: bare(s.text) })) }];
  }
  const out: Passage[] = [{ strong: false, spans: [] }];
  for (const span of all) {
    if (span.code) {
      out.at(-1)!.spans.push(span);
      continue;
    }
    span.text.split("**").forEach((part, i) => {
      if (i > 0) out.push({ strong: !out.at(-1)!.strong, spans: [] });
      if (part !== "") out.at(-1)!.spans.push({ code: false, text: bare(part) });
    });
  }
  return out.filter((passage) => passage.spans.length > 0);
}

// plain gives a text without its marks, for a place that draws none.
export function plain(text: string): string {
  return passages(text)
    .flatMap((passage) => passage.spans.map((span) => span.text))
    .join("");
}

// unlinked keeps the text of each link, since the interface draws its own ways
// between the records. A link written inside code stays as it is.
function unlinked(text: string): string {
  return text.replace(
    /(\\.|(`+)(?!`)[^]*?[^`]\2(?!`))|!?\[((?:\\.|[^[\]\\])*)\]\((?:\\.|[^()\s\\])*(?: "[^"]*")?\)/g,
    (whole, kept: string | undefined, _ticks, label: string) => (kept ? whole : label),
  );
}

// bare drops the backslash of each escaped character.
function bare(text: string): string {
  return text.replace(/\\([!-/:-@[-`{-~])/g, "$1");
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
      i += text[i] === "\\" ? 2 : 1;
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

// longestPiece is how many characters of code fit a line of the narrowest text of
// the interface. A longer piece breaks where its line ends, as the server has it in
// a record.
const longestPiece = 32;

export const isLong = (piece: string) => piece.length > longestPiece;
