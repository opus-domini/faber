import { Link } from "@tanstack/react-router";
import { Inline } from "../components/inline";
import type { SpecParams } from "./context";

// Only IDs validated for this claim can become links.
export function Proof({
  origin,
  text,
  sources,
  params,
}: {
  origin: string;
  text: string;
  sources: string[];
  params: SpecParams;
}) {
  // The server resolves citations in the full Markdown document. Render each
  // verified target once. Examples in code and comments are never controls.
  let narrative = text.trimEnd();
  for (const id of sources.toReversed()) {
    const path = id.startsWith("EV-") ? "execution.md" : "";
    const citation = `[${id}](${path}#${id.toLowerCase()})`;
    if (!narrative.endsWith(` ${citation}`)) break;
    narrative = narrative.slice(0, -citation.length).trimEnd();
  }
  return (
    <>
      <Inline text={narrative} />
      {sources.map((id) => {
        const props = {
          id: `proof-${origin}-${id}`,
          params,
          className: "ms-1 inline-block font-mono text-xs text-accent hover:underline",
        };
        return id.startsWith("EV-") ? (
          <Link key={id} {...props} to="/specs/$month/$day/evidence" search={{ entry: id }}>
            {id}
          </Link>
        ) : (
          <Link key={id} {...props} to="/specs/$month/$day/review" search={{ rv: id }}>
            {id}
          </Link>
        );
      })}
    </>
  );
}
