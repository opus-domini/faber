import { Link } from "@tanstack/react-router";
import { useRef } from "react";
import type { Records } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { isPlainClick } from "../../navigation/place";
import { useSpec } from "../../spec/context";
import { declarationStyle } from "../../spec/marks";
import { revisitLine } from "./use-record-links";

type Reference = {
  id: string;
  title: string;
  record: "requirements" | "plan";
  line: number;
};

export function reference(records: Records, id: string): Reference | undefined {
  const { requirements } = records;
  const line = requirements.requirement_lines[id];
  if (line) {
    const text = requirements.source.split("\n")[line - 1]!;
    return { id, record: "requirements", line, title: text.slice(text.indexOf(":") + 1).trim() };
  }
  const criterion = requirements.criteria.find((c) => c.id === id);
  if (criterion) return { id, record: "requirements", line: criterion.line, title: criterion.text };
  for (const record of ["requirements", "plan"] as const) {
    const choice = records[record].choices.find((c) => c.id === id);
    if (choice) return { id, record, line: choice.line, title: choice.title };
  }
  return undefined;
}

export function RelatedLink({
  id,
  target,
  relation,
  preview,
}: {
  id: string;
  target: Reference;
  relation: string;
  preview?: (id: string) => void;
}) {
  const { params } = useSpec();
  const title = useRef<HTMLSpanElement>(null);
  const show = (source: HTMLAnchorElement) => title.current?.showPopover({ source });
  const hide = () => title.current?.hidePopover();

  return (
    <span className="flex" onPointerLeave={hide}>
      <Link
        to="/specs/$month/$day/read/$record"
        params={{ ...params, record: target.record }}
        resetScroll={false}
        search={{ line: target.line }}
        id={id}
        aria-haspopup={preview ? "dialog" : undefined}
        aria-describedby={`${id}-title`}
        onPointerEnter={(event) => show(event.currentTarget)}
        onPointerCancel={hide}
        onFocus={(event) => {
          if (event.currentTarget.matches(":focus-visible")) show(event.currentTarget);
        }}
        onBlur={hide}
        onClick={(event) => {
          if (!isPlainClick(event)) return;
          hide();
          if (!preview) {
            event.currentTarget.closest("dialog")?.close();
            revisitLine(event, target.record, target.line);
            return;
          }
          event.preventDefault();
          preview(target.id);
        }}
        className={declarationStyle(target.id).ink}
      >
        <span className="font-mono font-semibold" translate="no">
          {target.id}
        </span>
        <Icon name="arrow-up-right" />
      </Link>
      <span ref={title} id={`${id}-title`} role="tooltip" popover="hint" className="criterion-hint">
        <span>
          <span className="mb-1 block text-xs font-semibold text-muted">{relation}</span>{" "}
          <span data-written="">
            <Inline text={target.title} />
          </span>
        </span>
      </span>
    </span>
  );
}
