import type { Nested } from "./nested";

// Lists draws the lists that an item of a record holds under its first line,
// as the record renders them.
export function Lists({
  lists,
  className = "",
}: {
  lists: Nested | undefined;
  className?: string;
}) {
  return lists ? (
    <div
      className={`record text-sm ${className}`}
      data-nested=""
      dangerouslySetInnerHTML={{ __html: lists.html }}
    />
  ) : null;
}
