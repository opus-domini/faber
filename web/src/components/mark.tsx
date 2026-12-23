import { Icon } from "./icons";
import { Pill } from "./pill";
import { inkClass, lookOf, type Look } from "./states";

// A mark pairs a label with the icon and tone of its original token.
export function Mark({
  token,
  label,
  look = lookOf(token),
  ground = true,
  title,
  count,
}: {
  token: string;
  label: string;
  look?: Look;
  ground?: boolean;
  title?: string;
  count?: number | undefined;
}) {
  const props = { "data-tone": look.tone, "data-token": token, title };
  const word = (
    <span className="caps-middle self-baseline" translate={label === token ? "no" : undefined}>
      {label}
    </span>
  );
  if (ground) {
    return (
      <Pill {...look} {...props}>
        {count !== undefined && <b>{count}</b>}
        {word}
      </Pill>
    );
  }
  return (
    <span
      {...props}
      className={`inline-flex items-center gap-1.5 font-semibold whitespace-nowrap ${look.tone === "grey" ? "text-ink" : inkClass[look.tone]}`}
    >
      <Icon name={look.icon} />
      {word}
    </span>
  );
}
