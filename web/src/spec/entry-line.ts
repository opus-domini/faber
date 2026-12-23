// A line of an entry is its word, what it is about, and a text after the first
// colon. An ID and a link hold no colon, so the text of a line starts there.
export interface LineParts {
  word: ChildNode | undefined;
  // about holds the IDs as the record writes them.
  about: Node[];
  text: Node[];
  // cut is the piece of text the split divided, with its whole.
  cut?: { node: Text; whole: string };
}

export function lineParts(line: Element): LineParts {
  const [word, ...rest] = line.childNodes;
  const at = rest.findIndex((node) => node instanceof Text && node.data.includes(":"));
  if (at < 0) return { word, about: rest, text: [] };
  const node = rest[at] as Text;
  const whole = node.data;
  const colon = whole.indexOf(":");
  node.data = whole.slice(colon + 1).trimStart();
  return {
    word,
    about: [...rest.slice(0, at), document.createTextNode(whole.slice(0, colon))],
    text: rest.slice(at),
    cut: { node, whole },
  };
}
