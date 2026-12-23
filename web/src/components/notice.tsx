import type { ReactNode } from "react";
import { Icon, type IconName } from "./icons";
import { toneClass, type Tone } from "./states";

// Notice says one thing the reader must know about the page, in a live region.
// data names what it is about, for the suite.
export function Notice({
  children,
  tone = "amber",
  icon,
  data = "",
}: {
  children: ReactNode;
  tone?: Tone;
  icon?: IconName;
  data?: string;
}) {
  return (
    <div
      role="status"
      className={`flex items-start gap-2 rounded-panel px-4 py-2.5 ${toneClass[tone]}`}
      data-notice={data}
      data-tone={tone}
    >
      {icon && (
        <span className="mt-1">
          <Icon name={icon} />
        </span>
      )}
      <div className="caps-middle min-w-0 flex-1">{children}</div>
    </div>
  );
}
