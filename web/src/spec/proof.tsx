import { Link } from "@tanstack/react-router";
import { Inline } from "../components/inline";
import type { SpecParams } from "./context";

// Only IDs validated for this claim can become links.
export function Proof({
  text,
  sources,
  params,
}: {
  text: string;
  sources: string[];
  params: SpecParams;
}) {
  if (!sources.length) return <Inline text={text} />;
  return text.split(/(\[(?:EV|EVAL)-\d+\]\([^)]*\))/).map((part, i) => {
    const id = part.slice(1, part.indexOf("]"));
    if (i % 2 === 0 || !sources.includes(id)) return <Inline key={i} text={part} />;
    const props = { params, className: "text-accent hover:underline" };
    return id.startsWith("EV-") ? (
      <Link key={id} {...props} to="/specs/$month/$day/evidence" search={{ entry: id }}>
        {id}
      </Link>
    ) : (
      <Link key={id} {...props} to="/specs/$month/$day/review" search={{ rv: id }}>
        {id}
      </Link>
    );
  });
}
