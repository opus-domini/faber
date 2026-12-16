import { Icon } from "./icons";
import { inkClass, lookOf, severityOf, toneClass, type Look } from "./states";

// Mark draws a state: its icon and its word, in its tone. The word is the
// token as the record writes it, so the tone is never the only sign.
export function Mark({
  token,
  look = lookOf(token),
  ground = true,
  word = false,
}: {
  token: string;
  look?: Look;
  ground?: boolean;
  // A word of the interface follows the language of the labels; a token is
  // printed as the record writes it, and never translated.
  word?: boolean;
}) {
  return (
    <span
      className={`inline-flex items-baseline gap-1 font-medium whitespace-nowrap ${ground ? `rounded-chip px-1.5 py-0.5 text-sm ${toneClass[look.tone]}` : inkClass[look.tone]}`}
      data-tone={look.tone}
      data-icon-of={look.icon}
      data-grounded={ground ? "" : undefined}
    >
      <span className="flex self-center">
        <Icon name={look.icon} />
      </span>
      <span translate={word ? undefined : "no"}>{token}</span>
    </span>
  );
}

export function Severity({ token }: { token: string }) {
  return <Mark token={token} look={severityOf(token)} />;
}
