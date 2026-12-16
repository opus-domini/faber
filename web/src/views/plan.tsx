import { Link, useSearch } from "@tanstack/react-router";
import { locks, milestoneOf } from "../facts";
import { Locked, useSpec } from "../frame";
import { useLabels } from "../labels";
import { Mark, Notice, Panel, Phrase, useTitle } from "../parts";
import { item as itemLook } from "../states";

// Plan shows the milestones, the checklist of the chosen one and the detail of
// the chosen item. Each choice is an entry of the history.
export function Plan() {
  const { data: spec, params } = useSpec();
  const l = useLabels();
  const search = useSearch({ from: "/specs/$month/$day/plan" });
  useTitle(l.plan, spec.title);
  if (locks(spec).plan) {
    return <Locked title={l.plan} />;
  }
  const plan = spec.records.plan;
  const ids = plan.milestones.map((m) => m.id);
  const item = search.item ? plan.items.find((each) => each.id === search.item) : undefined;
  const named = search.m === "final" || (search.m !== undefined && ids.includes(search.m));
  const milestone = item ? milestoneOf(item.id) : named ? search.m! : (ids[0] ?? "final");
  const rows =
    milestone === "final"
      ? plan.final
      : plan.items.filter((each) => milestoneOf(each.id) === milestone);
  return (
    <main className="space-y-4">
      <h2 id="view-title" tabIndex={-1} className="sr-only">
        {l.plan}
      </h2>
      {search.item && !item && (
        <Notice data="missing">
          <Phrase label={l.noItem} values={{ id: <code>{search.item}</code> }} />
        </Notice>
      )}
      {search.m && !named && !item && (
        <Notice data="missing">
          <Phrase label={l.noMilestone} values={{ id: <code>{search.m}</code> }} />
        </Notice>
      )}
      <div className="grid grid-cols-1 gap-4 desk:grid-cols-[16rem_minmax(0,1fr)] trio:grid-cols-[16rem_minmax(0,1fr)_minmax(0,1fr)]">
        <Panel title={l.milestones} id="plan-milestones">
          <ul className="p-1.5">
            {[
              ...plan.milestones.map((m) => ({ id: m.id, text: m.text })),
              { id: "final", text: l.finalChecks },
            ].map((m) => (
              <li key={m.id}>
                <Link
                  to="/specs/$month/$day/plan"
                  params={params}
                  search={{ m: m.id }}
                  resetScroll={false}
                  id={`plan-m-${m.id}`}
                  className="flex min-h-11 items-center gap-2 rounded-md px-2.5 text-sm text-ink hover:bg-sunk"
                  data-chosen={m.id === milestone ? "" : undefined}
                  data-plan-milestone={m.id}
                >
                  {m.id !== "final" && <code className="text-blue-ink">{m.id}</code>}
                  <span
                    className="min-w-0 flex-1 truncate"
                    data-written={m.id === "final" ? undefined : ""}
                  >
                    {m.text}
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        </Panel>
        <Panel title={milestone === "final" ? l.finalChecks : milestone} id="plan-checklist">
          <ul className="p-1.5" data-checklist={milestone}>
            {rows.map((row) => (
              <li key={row.line}>
                {row.id ? (
                  <Link
                    to="/specs/$month/$day/plan"
                    params={params}
                    search={{ m: milestone, item: row.id }}
                    resetScroll={false}
                    id={`plan-item-${row.id}`}
                    className="flex min-h-11 items-center gap-2 rounded-md px-2.5 text-sm text-ink hover:bg-sunk"
                    data-chosen={row.id === item?.id ? "" : undefined}
                    data-plan-item={row.id}
                  >
                    <Mark
                      token={row.checked ? "[x]" : "[ ]"}
                      look={row.checked ? itemLook.marked : itemLook.open}
                      ground={false}
                    />
                    <code>{row.id}</code>
                    <span className="min-w-0 flex-1 truncate" data-written="">
                      {row.text}
                    </span>
                  </Link>
                ) : (
                  <span className="flex min-h-11 items-center gap-2 px-2.5 text-sm">
                    <Mark
                      token={row.checked ? "[x]" : "[ ]"}
                      look={row.checked ? itemLook.marked : itemLook.open}
                      ground={false}
                    />
                    <span className="min-w-0 flex-1" data-written="">
                      {row.text}
                    </span>
                  </span>
                )}
              </li>
            ))}
          </ul>
        </Panel>
        {item && (
          <Panel title={item.id} id="plan-detail">
            <div className="space-y-2 px-4 py-3" data-detail={item.id}>
              <Mark
                token={item.checked ? "[x]" : "[ ]"}
                look={item.checked ? itemLook.marked : itemLook.open}
              />
              <p data-written="">{item.text}</p>
              <Link
                to="/specs/$month/$day/read/$record"
                params={{ ...params, record: "plan" }}
                search={{ line: item.line }}
                className="font-mono text-sm text-blue-ink"
              >
                plan.md L{item.line}
              </Link>
            </div>
          </Panel>
        )}
      </div>
    </main>
  );
}
