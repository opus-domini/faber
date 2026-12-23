import type { ReactNode } from "react";
import { Icon } from "../components/icons";

// The class and the words of a link that leaves a tab for the one that holds
// the rest. The ID or the words it is about follow for a reader that hears the
// link alone.
export const exitLink =
  "inline-flex min-h-target items-center gap-1 rounded-control text-sm font-medium whitespace-nowrap text-accent hover:underline desk:min-h-6 [&>svg]:size-3.5";

export function ExitLabel({
  children,
  id,
  about,
}: {
  children: ReactNode;
  id?: string;
  about?: string;
}) {
  return (
    <>
      <span className="caps-middle">
        {children}
        {(id ?? about) && (
          <span className="sr-only" translate={id ? "no" : undefined}>
            {" "}
            {id ?? about}
          </span>
        )}
      </span>
      <Icon name="arrow-up-right" />
    </>
  );
}
