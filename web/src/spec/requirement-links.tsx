import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Criterion } from "../api.gen";
import { Icon } from "../components/icons";
import { isPlainClick } from "../navigation/place";
import { useSpec } from "./context";

// Back needs to reopen the criterion and, in Review, its group of results.
export function returningToCriterion(focus: string, id: string) {
  return focus.startsWith(`requirement-${id}-`);
}

const inlineLink =
  "inline-flex min-h-target items-center gap-1 rounded-control text-sm text-accent hover:underline desk:min-h-6";

export function RequirementLinks({
  criterion,
  mode = "inline",
}: {
  criterion: Criterion;
  mode?: "inline" | "read" | "preview";
}) {
  const lines = useSpec().data.records.requirements.requirement_lines;
  return (
    <span
      className={
        mode === "inline"
          ? "flex flex-wrap items-center gap-x-3 font-mono text-sm"
          : "contents font-mono"
      }
      translate="no"
    >
      {criterion.requirements.map((id) => (
        <DeclarationLink
          key={id}
          line={lines[id]!}
          id={`${mode === "preview" ? "preview-" : ""}requirement-${criterion.id}-${id}`}
          className={
            mode === "inline"
              ? inlineLink
              : id.startsWith("NFR-")
                ? "font-semibold text-context"
                : "font-semibold text-accent"
          }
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
  className = inlineLink,
}: {
  line: number;
  children: ReactNode;
  id?: string;
  className?: string;
}) {
  const { params } = useSpec();
  return (
    <Link
      to="/specs/$month/$day/read/$record"
      params={{ ...params, record: "requirements" }}
      search={{ line }}
      id={id}
      resetScroll={false}
      className={className}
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
