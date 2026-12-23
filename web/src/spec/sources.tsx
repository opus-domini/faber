import { Link, useParams } from "@tanstack/react-router";
import type { Spec } from "../api.gen";
import { Icon } from "../components/icons";
import { recordKinds } from "../domain/facts";
import { useLabels } from "../i18n/labels";
import { RecordState } from "./marks";

export function openSources() {
  const dialog = document.getElementById("sources");
  if (dialog instanceof HTMLDialogElement && !dialog.open) {
    dialog.showModal();
  }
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
      className="m-auto max-h-[85dvh] w-[min(44rem,calc(100vw-1rem))] rounded-panel border border-line bg-panel p-0 text-ink backdrop:bg-page/80"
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
          className="flex size-target items-center justify-center rounded-control hover:bg-hover"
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
                <dt className="text-muted">{l.path}</dt>
                <dd>
                  <code className="break-all">{record.path}</code>
                </dd>
                {record.state !== "absent" && record.state !== "unreadable" && (
                  <>
                    <dt className="text-muted">{l.digest}</dt>
                    <dd>
                      <code className="text-xs break-all" data-digest="">
                        {record.digest}
                      </code>
                    </dd>
                    <dt className="text-muted">{l.lines}</dt>
                    <dd data-lines="">{record.lines}</dd>
                  </>
                )}
                {record.retired.length > 0 && (
                  <>
                    <dt className="text-muted">{l.retired}</dt>
                    <dd className="flex flex-wrap gap-x-3">
                      {record.retired.map(({ id, line }) => (
                        <Link
                          key={id}
                          to="/specs/$month/$day/read/$record"
                          params={{ month, day, record: kind }}
                          search={{ line, source: true }}
                          onClick={close}
                          className="inline-flex min-h-target items-center font-mono text-accent hover:underline desk:min-h-6"
                          data-retired={id}
                          translate="no"
                        >
                          {id} · L{line}
                        </Link>
                      ))}
                    </dd>
                  </>
                )}
              </dl>
              {record.state !== "absent" &&
                (record.diagnostics.length === 0 ? (
                  <p className="text-sm text-muted">{l.noDiagnostic}</p>
                ) : (
                  <ul className="space-y-1" aria-label={l.diagnostics}>
                    {record.diagnostics.map((diagnostic, i) => (
                      <li key={i}>
                        <Link
                          to="/specs/$month/$day/read/$record"
                          params={{ month, day, record: kind }}
                          search={record.state === "unreadable" ? {} : { line: diagnostic.line }}
                          onClick={close}
                          className="-mx-2 flex min-h-target flex-wrap content-center items-baseline gap-2 rounded-control px-2 py-1 text-sm text-ink hover:bg-hover"
                          data-diagnostic={diagnostic.line}
                        >
                          {record.state !== "unreadable" && (
                            <code className="text-accent">L{diagnostic.line}</code>
                          )}
                          <code className="text-muted">{diagnostic.code}</code>
                          <span className="min-w-0 flex-1" translate="no" lang="en">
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
