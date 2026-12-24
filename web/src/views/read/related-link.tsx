import { Link, useParams } from "@tanstack/react-router";
import { useRef, type ReactNode } from "react";
import type { Item, Records } from "../../api.gen";
import type { Tone } from "../../components/states";
import { Inline } from "../../components/inline";
import type { RecordKind } from "../../domain/facts";
import { isPlainClick } from "../../navigation/place";
import { useSpec } from "../../spec/context";
import { useLabels } from "../../i18n/labels";
import { DeclarationPill } from "../../spec/marks";
import { revisitLine } from "./use-record-links";

export function DeclarationSource({
  item,
  children = <DeclarationPill id={item.id} />,
}: {
  item: { id: string; line: number };
  children?: ReactNode;
}) {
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
      {children}
    </Link>
  );
}

export type LinkTone = Tone | "accent";

export type Reference = {
  id: string;
  title: string;
  record: RecordKind;
  line: number;
};

export function planItem({ plan }: Records, id: string) {
  return [...plan.items, ...plan.final].find((item) => item.id === id);
}

export function itemReference({ id, mark, text }: Item): Reference {
  return { id, record: "execution", line: mark, title: text };
}

// reference finds what an ID names. The execution repeats the items of the
// plan, so a link inside it stays there.
export function reference(records: Records, id: string, from?: string): Reference | undefined {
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
  const task = planItem(records, id);
  if (task && from === "execution" && task.mark) return itemReference(task);
  if (task) return { id, record: "plan", line: task.line, title: task.text };
  const event = records.execution.events.find((event) => event.id === id);
  if (event) return { id, record: "execution", line: event.line, title: event.title };
  const { recommendations, references } = records.research;
  const point = recommendations.find((each) => each.id === id);
  if (point) return { id, record: "research", line: point.line, title: point.title };
  const source = references.find((each) => each.id === id);
  if (source) return { id, record: "research", line: source.line, title: source.text };
  const { evaluations, findings } = records.review;
  const part = [...evaluations, ...findings].find((each) => each.id === id);
  if (part) return { id, record: "review", line: part.line, title: part.title };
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

// A link to another record is drawn as one that leads away. The family of an ID
// tells its file, except for a decision, which either of two records can hold.
function Token({
  target,
  name = target.id,
  tone,
}: {
  target: Reference;
  name?: string | undefined;
  tone?: LinkTone | undefined;
}) {
  const { record } = useParams({ strict: false });
  const away = target.record !== record;
  return (
    <>
      <span className="relation-token" data-away={away ? "" : undefined}>
        <DeclarationPill id={target.id} name={name} size="sm" {...(tone ? { tone } : {})} />
      </span>
      {away && target.id.startsWith("DEC-") && (
        <span className="font-mono text-xs text-muted" translate="no">
          {target.record}.md L{target.line}
        </span>
      )}
    </>
  );
}

// A row of a folded group shows the text itself, so it needs no hint.
export function CompactLink({ id, target }: { id: string; target: Reference }) {
  const { params } = useSpec();
  return (
    <Link
      to="/specs/$month/$day/read/$record"
      params={{ ...params, record: target.record }}
      resetScroll={false}
      search={{ line: target.line }}
      id={id}
      onClick={(event) => {
        if (!isPlainClick(event)) return;
        event.currentTarget.closest<HTMLElement>("[popover]")?.hidePopover();
        event.currentTarget.closest("dialog")?.close();
        revisitLine(event, target.record, target.line);
      }}
      className="grid min-h-target grid-cols-[5rem_minmax(0,1fr)] items-start gap-2 rounded-control p-1.5 text-sm text-ink hover:bg-hover"
    >
      <Token target={target} />
      <span className="col-start-2 row-start-1 line-clamp-2" data-written="">
        <Inline text={target.title} />
      </span>
    </Link>
  );
}

export function RelatedLink({
  id,
  target,
  name,
  tone,
  relation,
  preview,
}: {
  id: string;
  target: Reference;
  // The ID as the record writes it, where one name stands for a run of them.
  name?: string;
  tone?: LinkTone;
  relation: string;
  preview?: (id: string) => void;
}) {
  const { params } = useSpec();
  const { record } = useParams({ strict: false });
  const title = useRef<HTMLSpanElement>(null);
  const show = (source: HTMLAnchorElement) => {
    const hint = title.current;
    if (!hint || hint.matches(":popover-open")) return;
    // A link outside a group stands alone. A tall group of wrapped links can
    // leave no room above or below it.
    const group = source.closest(".declaration-links");
    hint.toggleAttribute("data-anchor-link", !group || group.clientHeight > innerHeight / 2);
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
        className="relation-link"
      >
        <Token target={target} name={name} tone={tone} />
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
          <span className="mb-1 block text-xs font-semibold text-muted">
            {relation}
            {target.record !== record && (
              <span className="font-normal" translate="no">
                {" "}
                · {target.record}.md L{target.line}
              </span>
            )}
          </span>{" "}
          <span data-written="">
            <Inline text={target.title} />
          </span>
        </span>
      </span>
    </span>
  );
}
