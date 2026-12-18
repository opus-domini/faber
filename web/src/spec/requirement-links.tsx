import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Criterion } from "../api.gen";
import { Icon } from "../components/icons";
import { isPlainClick } from "../navigation/place";
import { useSpec } from "./context";
import { declarationStyle } from "./marks";

// Back needs to reopen the criterion and, in Review, its group of results.
export function returningToCriterion(focus: string, id: string) {
  return focus.startsWith(`requirement-${id}-`);
}

const inlineLink =
  "inline-flex min-h-target items-center gap-1 rounded-control text-sm hover:underline desk:min-h-6";

export function RequirementLinks({ criterion }: { criterion: Criterion }) {
  const lines = useSpec().data.records.requirements.requirement_lines;
  return (
    <span className="flex flex-wrap items-center gap-x-3 font-mono text-sm" translate="no">
      {criterion.requirements.map((id) => (
        <DeclarationLink
          key={id}
          ink={declarationStyle(id).ink}
          line={lines[id]!}
          id={`requirement-${criterion.id}-${id}`}
        >
          {id} <Icon name="arrow-up" />
        </DeclarationLink>
      ))}
    </span>
  );
}

export function DeclarationLink({
  line,
  children,
  id,
  ink = "text-accent",
}: {
  line: number;
  children: ReactNode;
  id?: string;
  ink?: string;
}) {
  const { params } = useSpec();
  return (
    <Link
      to="/specs/$month/$day/read/$record"
      params={{ ...params, record: "requirements" }}
      search={{ line }}
      id={id}
      resetScroll={false}
      className={`${inlineLink} ${ink}`}
      onClick={(event) => {
        if (!isPlainClick(event)) return;
        event.currentTarget.closest("dialog")?.close();
        // For an in-document jump, move the keyboard to the same passage.
        const item = document.querySelector<HTMLElement>(
          `[data-rendered-of="requirements"] li[data-line="${line}"]`,
        );
        if (!item) return;
        // The URL may already name this line when the reader has scrolled away.
        if (event.currentTarget.getAttribute("aria-current") === "page") {
          event.preventDefault();
          item.scrollIntoView({ block: "start" });
        }
        requestAnimationFrame(() => {
          item.tabIndex = -1;
          item.focus({ preventScroll: true });
        });
      }}
    >
      {children}
    </Link>
  );
}
