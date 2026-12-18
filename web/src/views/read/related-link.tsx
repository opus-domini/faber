import { Link } from "@tanstack/react-router";
import { useRef } from "react";
import { Icon } from "../../components/icons";
import { Inline } from "../../components/inline";
import { isPlainClick } from "../../navigation/place";
import { useSpec } from "../../spec/context";

export type Reference = {
  id: string;
  title: string;
  record: "requirements" | "plan";
  line: number;
};
export function RelatedLink({
  origin,
  target,
  preview,
}: {
  origin: string;
  target: Reference;
  preview?: (id: string) => void;
}) {
  const { params } = useSpec();
  const id = `read-${origin}-to-${target.id}`;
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
        onPointerEnter={(event) => {
          if (event.pointerType !== "touch") show(event.currentTarget);
        }}
        onFocus={(event) => {
          if (event.currentTarget.matches(":focus-visible")) show(event.currentTarget);
        }}
        onBlur={hide}
        onClick={(event) => {
          if (!isPlainClick(event)) return;
          hide();
          if (!preview) {
            const passage = document.querySelector<HTMLElement>(
              `[data-rendered-of="${target.record}"] :is(article,li)[data-line="${target.line}"]`,
            );
            if (passage && event.currentTarget.getAttribute("aria-current") === "page") {
              passage.scrollIntoView({ block: "start" });
              requestAnimationFrame(() => {
                passage.tabIndex = -1;
                passage.focus({ preventScroll: true });
              });
            }
            return;
          }
          event.preventDefault();
          preview(target.id);
        }}
        className="text-accent"
      >
        <span className="font-mono font-semibold" translate="no">
          {target.id}
        </span>
        <Icon name="arrow-up-right" />
      </Link>
      <span ref={title} id={`${id}-title`} role="tooltip" popover="hint" className="criterion-hint">
        <span data-written="">
          <Inline text={target.title} />
        </span>
      </span>
    </span>
  );
}
