import { useSuspenseQuery, type QueryClient } from "@tanstack/react-query";
import { Link, redirect, useLocation, useParams } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { specQuery } from "./api";
import type { Document, Spec } from "./api.gen";
import { entryOf, locks, recordKinds, views, type Lock, type RecordKind, type View } from "./facts";
import { Icon, type IconName } from "./icons";
import { fill, useLabels, useLanguage, type Labels } from "./labels";
import { RecordState } from "./marks";
import { Brand, Mark, Notice, Phrase, ReadAgain, page } from "./parts";
import { Theme } from "./theme";

export interface SpecParams {
  month: string;
  day: string;
}

export function idOf(params: SpecParams): string {
  return `${params.month}/${params.day}`;
}

// useSpec gives the spec the address names and the state of its reading.
export function useSpec() {
  const params = useParams({ from: "/specs/$month/$day" });
  return { params, ...useSuspenseQuery(specQuery(idOf(params))) };
}

// viewOf gives the view an address shows: the segment after the ID.
function viewOf(pathname: string): View {
  const segment = pathname.split("/")[4];
  return views.find((view) => view !== "overview" && view === segment) ?? "overview";
}

// readable is the record Read opens on: the first that exists.
export function readable(spec: Spec): RecordKind {
  return recordKinds.find((kind) => spec.records[kind].state !== "absent") ?? "requirements";
}

// guard sends an address that names a locked view to the entry of the spec,
// where the notice of the locks stands, with the address that named no view
// when one led there. The spec route read the spec before.
export function guard(client: QueryClient, params: SpecParams, view: View, nowhere?: string) {
  const spec = client.getQueryData(specQuery(idOf(params)).queryKey);
  if (!spec || !locks(spec)[view]) {
    return;
  }
  const { month, day } = params;
  const state = nowhere ? { nowhere } : {};
  if (entryOf(spec) === "read") {
    throw redirect({
      to: "/specs/$month/$day/read/$record",
      params: { month, day, record: readable(spec) },
      state,
      replace: true,
    });
  }
  throw redirect({ to: "/specs/$month/$day", params: { month, day }, state, replace: true });
}

// reasonOf says in words why a view is locked.
function reasonOf(lock: Lock, l: Labels): { label: string; record: string } {
  if ("evaluations" in lock) {
    return { label: l.lockNoEvaluation, record: "review.md" };
  }
  const label =
    lock.state === "absent"
      ? l.lockAbsent
      : lock.state === "unrecognized"
        ? l.lockUnrecognized
        : lock.state === "partial"
          ? l.lockPartial
          : l.lockInvalid;
  return { label, record: `${lock.record}.md` };
}

export function formatTime(ms: number, language: string): string {
  return new Intl.DateTimeFormat(language, {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  }).format(ms);
}

function openSources() {
  const dialog = document.getElementById("sources");
  if (dialog instanceof HTMLDialogElement && !dialog.open) {
    dialog.showModal();
  }
}

// SpecBar is the bar of a spec: the brand, the dated ID, the time of the last
// reading with the control to read again, Sources and Theme. At 760 px and
// under it holds the title in place of the ID, and the time under the rest.
export function SpecBar({ spec, readAt }: { spec: Spec; readAt: number }) {
  const l = useLabels();
  const language = useLanguage();
  return (
    <header className="border-b border-line bg-panel">
      <div
        className={`${page} flex flex-wrap items-center gap-1 px-2 desk:h-12 desk:flex-nowrap desk:gap-3`}
      >
        <Brand />
        <code className="hidden truncate text-xs text-grey-ink desk:block">{spec.id}</code>
        <h1
          className="line-clamp-2 min-w-0 flex-1 text-sm leading-[18px] font-semibold desk:hidden"
          data-written=""
        >
          {spec.title}
        </h1>
        <p
          className="order-last flex basis-full items-center gap-1 px-1 pb-1.5 text-xs text-grey-ink desk:order-none desk:ml-auto desk:basis-auto desk:p-0 desk:text-sm"
          data-read-at={readAt}
        >
          <Icon name="clock" />
          {fill(l.readAt, { time: formatTime(readAt, language) })}
        </p>
        <ReadAgain label={l.readAgain} />
        <button
          type="button"
          onClick={openSources}
          aria-label={l.sources}
          aria-haspopup="dialog"
          className="flex h-11 min-w-11 shrink-0 items-center justify-center gap-2 rounded-md px-2 text-sm font-medium text-ink hover:bg-hover"
          id="sources-button"
        >
          <Icon name="file-text" />
          <span className="hidden desk:inline">{l.sources}</span>
        </button>
        <Theme />
      </div>
    </header>
  );
}

// SpecLine is the line of the spec on a desk: its title and four indicators.
// A title too long for the rest of the line takes a second, and indicators
// that would leave it less than 15rem go under it, where they wrap if the
// window is narrower still.
export function SpecLine({ spec }: { spec: Spec }) {
  return (
    <div className="hidden min-h-14 flex-wrap items-center gap-x-4 gap-y-2 py-2 desk:flex">
      <h1
        className="line-clamp-2 min-w-0 flex-[1_1_15rem] text-xl leading-snug font-semibold"
        title={spec.title}
        data-written=""
      >
        {spec.title}
      </h1>
      <div className="max-w-full shrink-0">
        <Indicators spec={spec} place="line" />
      </div>
    </div>
  );
}

const chip =
  "inline-flex min-h-11 min-w-0 flex-wrap items-center gap-x-1.5 rounded-md border border-line bg-panel px-2.5 py-1 text-sm text-ink hover:bg-hover desk:min-h-9 desk:flex-nowrap";

// Indicators show the criteria, the plan, the final checks and the review,
// each with its count or its verdict, and each leads to its view. A record the
// inspection could not read shows its state, and leads to Read, never a zero.
export function Indicators({ spec, place }: { spec: Spec; place: "line" | "overview" }) {
  const l = useLabels();
  const { month, day } = useParams({ from: "/specs/$month/$day" });
  const lock = locks(spec);
  const id = (name: string) => `${place}-indicator-${name}`;
  if (lock.overview) {
    return (
      <button
        type="button"
        onClick={openSources}
        aria-haspopup="dialog"
        title={l.seeDiagnostics}
        className={`${chip} text-grey-ink`}
        data-unread-spec=""
      >
        <Icon name="lock" />
        {l.notRecognized}
      </button>
    );
  }
  const { requirements, plan, review } = spec.records;
  const { summary } = spec;
  const evaluations = review.evaluations;
  const latest = evaluations[summary.latest];
  const shown = latest ?? evaluations.at(-1);
  return (
    <div
      className="grid grid-cols-2 gap-2 desk:flex desk:flex-wrap desk:items-center"
      data-indicators={place}
    >
      {requirements.state === "recognized" ? (
        lock.trace ? (
          <Link
            to="/specs/$month/$day/read/$record"
            params={{ month, day, record: "requirements" }}
            id={id("criteria")}
            className={chip}
          >
            {l.criteria} <b>{requirements.criteria.length}</b>
          </Link>
        ) : (
          <Link
            to="/specs/$month/$day/trace"
            params={{ month, day }}
            id={id("criteria")}
            className={chip}
          >
            {l.criteria} <b>{requirements.criteria.length}</b>
          </Link>
        )
      ) : (
        <Unread record={requirements} label={l.criteria} id={id("criteria")} />
      )}
      {summary.plan ? (
        <>
          <Link
            to="/specs/$month/$day/plan"
            params={{ month, day }}
            id={id("plan")}
            className={chip}
          >
            {l.plan}{" "}
            <b>
              {fill(l.itemsMarked, { marked: summary.items.marked, total: summary.items.total })}
            </b>
          </Link>
          {summary.final.total > 0 && (
            <Link
              to="/specs/$month/$day/plan"
              params={{ month, day }}
              search={{ m: "final" }}
              id={id("final")}
              className={`${chip} col-span-2`}
            >
              {l.finalChecks}{" "}
              <b>
                {fill(l.itemsMarked, { marked: summary.final.marked, total: summary.final.total })}
              </b>
            </Link>
          )}
        </>
      ) : (
        <Unread record={plan} label={l.plan} id={id("plan")} />
      )}
      {shown ? (
        <Link
          to="/specs/$month/$day/review"
          params={{ month, day }}
          search={{ rv: shown.line }}
          id={id("review")}
          className={`${chip} col-span-2`}
        >
          {l.review} <Mark token={shown.verdict} ground={false} />
          {latest && <b>· {fill(l.openCount, { n: latest.open.length })}</b>}
        </Link>
      ) : (
        <Unread record={review} label={l.review} id={id("review")} wide />
      )}
    </div>
  );
}

// Unread is the indicator of a record the inspection could not read: its
// state, leading to the record in Read.
function Unread({
  record,
  label,
  id,
  wide = false,
}: {
  record: Document;
  label: string;
  id: string;
  wide?: boolean;
}) {
  const { month, day } = useParams({ from: "/specs/$month/$day" });
  return (
    <Link
      to="/specs/$month/$day/read/$record"
      params={{ month, day, record: record.kind }}
      id={id}
      className={wide ? `${chip} col-span-2` : chip}
    >
      {label} <RecordState state={record.state} ground={false} />
    </Link>
  );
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
    "flex h-14 flex-col items-center justify-center gap-0.5 text-[11px] font-medium desk:h-11 desk:flex-row desk:gap-2 desk:border-b-2 desk:px-3 desk:text-sm";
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
                  className={`${base} cursor-not-allowed text-grey-ink desk:border-transparent`}
                  aria-disabled="true"
                  title={text}
                  data-view={view}
                  data-locked=""
                >
                  <Icon name="lock" />
                  <span>{name}</span>
                  <span className="sr-only">
                    , {l.locked}: {text}
                  </span>
                </span>
              </li>
            );
          }
          const chosen = view === current;
          const look = chosen
            ? "text-blue-ink desk:border-blue-ink"
            : "text-grey-ink hover:text-ink desk:border-transparent";
          const inner: ReactNode = (
            <>
              <Icon name={icons[view]} />
              <span
                className={
                  chosen ? "underline decoration-2 underline-offset-4 desk:no-underline" : ""
                }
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

// LockNotice says which views are locked and why, and leads to the
// diagnostics in Sources. It stands on the entry of the spec.
export function LockNotice({ spec }: { spec: Spec }) {
  const l = useLabels();
  const lock = locks(spec);
  const locked = views.filter((view) => lock[view]);
  if (locked.length === 0) {
    return null;
  }
  const see = (
    <button
      type="button"
      onClick={openSources}
      className="min-h-11 rounded-md px-2 align-baseline font-medium text-blue-ink underline-offset-4 hover:underline desk:min-h-6 desk:px-0.5"
    >
      {l.seeDiagnostics}
    </button>
  );
  if (lock.overview) {
    return (
      <Notice tone="grey" icon="lock" data="locks">
        <span>{l.nothingRecognized}</span> {see}
      </Notice>
    );
  }
  const reasons = new Map<string, ReturnType<typeof reasonOf>>();
  for (const view of locked) {
    const reason = reasonOf(lock[view]!, l);
    reasons.set(`${reason.label}${reason.record}`, reason);
  }
  return (
    <Notice tone="grey" icon="lock" data="locks">
      <span>{fill(l.lockedViews, { views: locked.map((view) => l[view]).join(", ") })}</span>{" "}
      {[...reasons.values()].map((reason) => (
        <span key={`${reason.label}${reason.record}`}>
          <Phrase label={reason.label} values={{ record: <code>{reason.record}</code> }} />{" "}
        </span>
      ))}
      {see}
    </Notice>
  );
}

// Sources shows the path, state, digest, lines and diagnostics of each record.
// A diagnostic leads to its line in Read.
export function Sources({ spec }: { spec: Spec }) {
  const l = useLabels();
  const { month, day } = useParams({ from: "/specs/$month/$day" });
  const close = () => {
    const dialog = document.getElementById("sources");
    if (dialog instanceof HTMLDialogElement && dialog.open) {
      dialog.close();
    }
  };
  return (
    <dialog
      id="sources"
      aria-labelledby="sources-title"
      closedby="any"
      className="m-auto max-h-[85dvh] w-[min(44rem,calc(100vw-1rem))] rounded-lg border border-line bg-panel p-0 text-ink backdrop:bg-page/80"
    >
      <div className="sticky top-0 flex items-center justify-between border-b border-line bg-panel py-1 pr-1 pl-4">
        <h2 id="sources-title" className="font-semibold">
          {l.sources}
        </h2>
        <button
          type="button"
          onClick={close}
          aria-label={l.close}
          title={l.close}
          className="flex size-11 items-center justify-center rounded-md hover:bg-hover"
        >
          <Icon name="x" />
        </button>
      </div>
      <div className="divide-y divide-line">
        {recordKinds.map((kind) => {
          const record = spec.records[kind];
          return (
            <section key={kind} className="space-y-2 px-4 py-3" data-source={kind}>
              <h3 className="flex flex-wrap items-center gap-2">
                <Icon name="file-text" />
                <code className="font-semibold">{kind}.md</code>
                <RecordState state={record.state} />
              </h3>
              <dl className="grid grid-cols-[5rem_minmax(0,1fr)] gap-x-4 gap-y-1 text-sm">
                <dt className="text-grey-ink">{l.path}</dt>
                <dd>
                  <code className="break-all">{record.path}</code>
                </dd>
                {record.state !== "absent" && (
                  <>
                    <dt className="text-grey-ink">{l.digest}</dt>
                    <dd>
                      <code className="text-xs break-all" data-digest="">
                        {record.digest}
                      </code>
                    </dd>
                    <dt className="text-grey-ink">{l.lines}</dt>
                    <dd data-lines="">{record.lines}</dd>
                  </>
                )}
              </dl>
              {record.state !== "absent" &&
                (record.diagnostics.length === 0 ? (
                  <p className="text-sm text-grey-ink">{l.noDiagnostic}</p>
                ) : (
                  <ul className="space-y-1" aria-label={l.diagnostics}>
                    {record.diagnostics.map((diagnostic, i) => (
                      <li key={i}>
                        <Link
                          to="/specs/$month/$day/read/$record"
                          params={{ month, day, record: kind }}
                          search={{ line: diagnostic.line }}
                          onClick={close}
                          className="-mx-2 flex min-h-11 items-baseline gap-2 rounded-md px-2 py-1 text-sm text-ink hover:bg-hover"
                          data-diagnostic={diagnostic.line}
                        >
                          <code className="text-blue-ink">L{diagnostic.line}</code>
                          <code className="text-grey-ink">{diagnostic.code}</code>
                          <span translate="no" lang="en">
                            {diagnostic.message}
                          </span>
                        </Link>
                      </li>
                    ))}
                  </ul>
                ))}
            </section>
          );
        })}
      </div>
    </dialog>
  );
}

// Locked stands in place of a view that a new reading locked while it was
// open: the view stays, and says why it has nothing to show.
export function Locked({ title }: { title: string }) {
  const { data: spec } = useSpec();
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {title}
      </h2>
      <LockNotice spec={spec} />
    </main>
  );
}
