import { Link } from "@tanstack/react-router";
import { useRef } from "react";
import type { Records } from "../../api.gen";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { isPlainClick } from "../../navigation/place";
import { useSpec } from "../../spec/context";
import { useLabels } from "../../i18n/labels";
import { DeclarationPill, declarationStyle } from "../../spec/marks";
import { revisitLine } from "./use-record-links";

export function DeclarationSource({ item }: { item: { id: string; line: number } }) {
  const l = useLabels();
  return (
    <Link
      from="/specs/$month/$day/read/$record"
      search={{ line: item.line, source: true }}
      id={`read-source-${item.id}`}
      className="inline-flex max-w-full rounded-xl hover:[&_code]:underline"
      aria-label={`${l.source} ${item.id}`}
      title={`${l.source} · ${item.id}`}
    >
      <DeclarationPill id={item.id} />
    </Link>
  );
}

type Reference = {
  id: string;
  title: string;
  record: "requirements" | "plan";
  line: number;
};

export function reference(records: Records, id: string): Reference | undefined {
  const { requirements } = records;
  const item = requirements.scope.find((item) => item.id === id);
  if (item) return { id, record: "requirements", line: item.line, title: item.text };
  const impact = requirements.impacts.find((item) => item.id === id);
  if (impact)
    return {
      id,
      record: "requirements",
      line: impact.line,
      title: impact.area ? `${impact.area} — ${impact.text}` : impact.text,
    };
  const task = records.plan.items.find((item) => item.id === id);
  if (task) return { id, record: "plan", line: task.line, title: task.text };
  const rule = requirements.rules[id];
  if (rule) return { id, record: "requirements", line: rule.line, title: rule.text };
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
  const show = (source: HTMLAnchorElement) => {
    const hint = title.current;
    if (!hint || hint.matches(":popover-open")) return;
    // A tall group of wrapped links can leave no room above or below it.
    const group = source.closest(".declaration-links");
    hint.toggleAttribute("data-anchor-link", !!group && group.clientHeight > innerHeight / 2);
    hint.showPopover({ source });
    hint.scrollTop = 0;
  };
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
        onKeyDown={(event) => {
          if (event.key !== "PageDown" && event.key !== "PageUp") return;
          const hint = title.current;
          if (!hint?.matches(":popover-open") || hint.scrollHeight <= hint.clientHeight) return;
          // Read a long hint without moving focus off the referring link.
          event.preventDefault();
          hint.scrollBy(0, (event.key === "PageDown" ? 1 : -1) * hint.clientHeight * 0.9);
        }}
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
      <span
        ref={title}
        id={`${id}-title`}
        role="tooltip"
        tabIndex={-1}
        popover="hint"
        className="criterion-hint"
      >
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
