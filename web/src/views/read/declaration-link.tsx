import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { isPlainClick } from "../../navigation/place";
import { useSpec } from "../../spec/context";

export function DeclarationLink({ line, children }: { line: number; children: ReactNode }) {
  const { params } = useSpec();
  return (
    <Link
      to="/specs/$month/$day/read/$record"
      params={{ ...params, record: "requirements" }}
      search={{ line }}
      resetScroll={false}
      className="inline-flex min-h-target items-center gap-1 rounded-control text-sm text-accent hover:underline desk:min-h-6"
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
