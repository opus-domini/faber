import { Link, useLocation, useParams } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Spec } from "../api.gen";
import { Icon, type IconName } from "../components/icons";
import { locks, views, type View } from "../domain/facts";
import { fill, useLabels } from "../i18n/labels";
import { readable } from "./access";
import { reasonOf } from "./locks";

// viewOf gives the view an address shows: the segment after the ID.
function viewOf(pathname: string): View {
  const segment = pathname.split("/")[4];
  return views.find((view) => view !== "overview" && view === segment) ?? "overview";
}

const icons: Record<View, IconName> = {
  overview: "layout-dashboard",
  read: "book-open",
  plan: "list-checks",
  trace: "waypoints",
  evidence: "scroll-text",
  review: "clipboard-check",
};

// Tabs lead to the six views in their order. On a desk they stand under the
// line of the spec, stay at the top of the screen while a view scrolls, and the
// current one is underlined; at 760 px and under they are a bar fixed to the
// bottom of the screen. A locked view is not a link: it
// carries a lock and says why.
export function Tabs({ spec }: { spec: Spec }) {
  const l = useLabels();
  const { month, day } = useParams({ from: "/specs/$month/$day" });
  const pathname = useLocation({ select: (location) => location.pathname });
  const current = viewOf(pathname);
  const lock = locks(spec);
  const record = useParams({ strict: false }).record ?? readable(spec);
  const base =
    "flex h-mobile-tabs flex-col items-center justify-center gap-0.5 text-tab font-medium desk:h-target desk:flex-row desk:gap-2 desk:border-b-2 desk:px-3 desk:text-sm";
  return (
    <nav
      aria-label={l.views}
      className="fixed inset-x-0 bottom-0 z-10 border-t border-line bg-panel desk:sticky desk:top-0 desk:bottom-auto desk:border-t-0 desk:border-b desk:bg-page"
    >
      <ul className="grid grid-cols-6 desk:flex desk:gap-1">
        {views.map((view) => {
          const name = l[view];
          const why = lock[view];
          if (why) {
            const reason = reasonOf(why, l);
            const text = fill(reason.label, { record: reason.record });
            return (
              <li key={view}>
                <span
                  className={`${base} cursor-not-allowed text-muted desk:border-transparent`}
                  aria-disabled="true"
                  title={text}
                  data-view={view}
                  data-locked=""
                >
                  <Icon name="lock" />
                  <span className="caps-middle">{name}</span>
                  <span className="sr-only">
                    , {l.locked}: {text}
                  </span>
                </span>
              </li>
            );
          }
          const chosen = view === current;
          const look = chosen
            ? "text-accent desk:border-accent"
            : "text-muted hover:text-ink desk:border-transparent";
          const inner: ReactNode = (
            <>
              <Icon name={icons[view]} />
              <span
                className={`caps-middle ${chosen ? "underline decoration-2 underline-offset-4 desk:no-underline" : ""}`}
              >
                {name}
              </span>
            </>
          );
          const props = {
            id: `tab-${view}`,
            className: `${base} ${look}`,
            "aria-current": chosen ? ("page" as const) : undefined,
            "data-view": view,
          };
          return (
            <li key={view}>
              {view === "overview" ? (
                // The Overview is the parent of the other views: only its own
                // address makes it the current tab.
                <Link
                  to="/specs/$month/$day"
                  params={{ month, day }}
                  activeOptions={{ exact: true }}
                  {...props}
                >
                  {inner}
                </Link>
              ) : view === "read" ? (
                <Link
                  to="/specs/$month/$day/read/$record"
                  params={{ month, day, record }}
                  {...props}
                >
                  {inner}
                </Link>
              ) : (
                <Link to={`/specs/$month/$day/${view}`} params={{ month, day }} {...props}>
                  {inner}
                </Link>
              )}
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
