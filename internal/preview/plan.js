function marked(list) {
  return list.filter((x) => x.checked).length;
}
function openCount(list) {
  return list.length - marked(list) + t(" open", " em aberto");
}
function ratio(list) {
  return marked(list) + t(" of ", " de ") + list.length + t(" marked", " marcados");
}
function ofMilestone(m) {
  return m === "final" ? final : items.filter((i) => i.id.startsWith(m + "."));
}
function groupOf(i) {
  return i.id.startsWith("final.") ? "" : i.id.split(".")[1].replace(/\d+$/, "");
}
function mark(i) {
  return span(
    "badge " + (i.checked ? "green" : "muted"),
    i.checked ? t("Marked", "Marcado") : t("Open", "Em aberto"),
  );
}
function historyOf(i) {
  return events.filter((e) => e.ids.includes(i.id));
}
function eventFor(list, line) {
  return list.find((e) => e.line === line) || list.findLast((e) => e.action === "Reopened") || list.at(-1);
}
function choose(m) {
  if (dialog.open) {
    state.pickerTop = $("picker-list").scrollTop;
    dialog.close();
  }
  change({ m, group: "", item: "", ev: 0 }, "choose-" + m);
  if (!$("choose-" + m)?.offsetWidth) $("index-open")?.focus();
}
function indexList(prefix) {
  const list = key(
    div(
      "scroll",
      milestones.map((m) => {
        const rows = ofMilestone(m.id);
        return toggle(
          "milestone",
          [
            span("mono", m.id),
            span("clamp", rich(m.text)),
            div("mini", marked(rows) + " / " + rows.length, progress(rows)),
          ],
          state.m === m.id,
          () => choose(m.id),
          prefix + m.id,
        );
      }),
    ),
    prefix + "list",
  );
  const search = key(el("input", ""), prefix + "search");
  search.type = "search";
  search.placeholder = t("Find by ID or title", "Buscar por ID ou título");
  search.setAttribute("aria-label", search.placeholder);
  search.value = state.search;
  const empty = div("empty", t("No matching milestones", "Nenhum marco encontrado"));
  function filter() {
    if (state.search !== search.value) state.pickerTop = 0;
    state.search = search.value;
    let n = 0;
    for (const row of list.children) {
      const m = milestones[n++];
      row.hidden = !(m.id + " " + m.text).toLowerCase().includes(state.search.trim().toLowerCase());
    }
    empty.hidden = [...list.children].some((node) => !node.hidden);
  }
  search.oninput = filter;
  filter();
  return div(
    "index",
    div("pad", el("h3", "", labels.plan + " · " + milestones.length + t(" milestones", " marcos")), search),
    list,
    empty,
    toggle(
      "milestone final-row",
      [icon("final"), labels.final, span("meta", openCount(final))],
      state.m === "final",
      () => choose("final"),
      prefix + "final",
    ),
  );
}
function planView() {
  if (!ready) return unavailable("plan");
  const m = milestones.find((x) => x.id === state.m);
  if (state.m !== "final" && !m) {
    const stale = state.m;
    state.m = milestones[0].id;
    return div("", missing(stale), planView());
  }
  const list = ofMilestone(state.m),
    isFinal = state.m === "final";
  const target = list.find((x) => x.id === state.item);
  const stale = !target && state.item;
  const groups = ["TASK", "VAL", "CLOSE"];
  const first = list.find((x) => !x.checked) || list[0];
  const group = isFinal
    ? ""
    : target
      ? groupOf(target)
      : groups.includes(state.group)
        ? state.group
        : groupOf(first);
  const all = list.filter((i) => groupOf(i) === group);
  const shown = all.filter((i) => !state.only || !i.checked || i === target);
  const current = target || shown.find((i) => !i.checked) || shown[0];
  Object.assign(state, { item: current?.id || "", group });
  const buttons = div(
    "switch",
    [false, true].map((only) =>
      toggle(
        "",
        only ? t("Open only", "Em aberto") : t("All", "Todos"),
        only === state.only,
        () => change({ only, item: current && !current.checked ? current.id : "", ev: 0 }),
        "filter-" + only,
      ),
    ),
  );
  const title = div(
    "plan-title",
    button(
      "outline index-open",
      [icon("list"), milestones.length + t(" milestones", " marcos"), "⌄"],
      () => {
        modal(t("Milestones", "Marcos"), indexList("picker-"));
        $("picker-search").focus();
        const list = $("picker-list");
        list.scrollTop = state.pickerTop;
        list.querySelector('[aria-pressed="true"]:not([hidden])')?.scrollIntoView({ block: "nearest" });
        list.onscroll = () => {
          if (dialog.open) state.pickerTop = list.scrollTop;
        };
      },
      "index-open",
    ),
    div(
      "grow",
      el("h2", "row", m && span("badge blue mono", m.id), m ? span("", rich(m.text)) : labels.final),
      div("meta", ratio(list) + " · " + openCount(list)),
    ),
    button(
      "link read-section",
      [icon("read"), t("Read section", "Ler seção")],
      () => source("plan", m?.line || list[0].line),
      "read-section",
    ),
    buttons,
  );
  const cards = isFinal
    ? div(
        "pad muted",
        t("Final checks cover the entire plan.", "As verificações finais cobrem o plano inteiro."),
      )
    : div(
        "groups",
        groups.map((k) => {
          const rows = list.filter((i) => groupOf(i) === k);
          return toggle(
            "group",
            [
              span("", labels[k]),
              div("fraction", el("b", "", marked(rows)), " / " + rows.length),
              progress(rows, true),
              span("meta", openCount(rows)),
            ],
            k === group,
            () => change({ group: k, item: "", ev: 0 }),
            "group-" + k,
          );
        }),
      );
  const waiting = list.filter((i) => !i.checked && ["TASK", "VAL"].includes(groupOf(i))).length;
  const held = waiting > 0 && group === "CLOSE";
  const rows = shown.map((i) => {
    const reopen = historyOf(i).some((e) => e.action === "Reopened");
    return toggle(
      "checklist-row",
      [
        span(i.checked ? "green" : "muted", icon(i.checked ? "Completed" : "open")),
        div(
          "grow",
          div(
            "row",
            span("mono", isFinal ? "L" + i.line : i.id.split(".")[1]),
            reopen && span("badge amber", t("Reopened earlier", "Já reaberto")),
            held && span("badge amber", t("Waiting", "Aguardando")),
          ),
          span("clamp", rich(i.text)),
        ),
      ],
      i === current,
      () => {
        change({ item: i.id, ev: 0 }, "row-" + i.id);
        // In one column the detail sits below the whole list, so the focus goes there with the reader.
        if (matchMedia("(max-width: 760px)").matches) {
          const head = $("item-head");
          head.tabIndex = -1;
          head.focus({ preventScroll: true });
          main.querySelector(".detail").scrollIntoView({ block: "start" });
        }
      },
      "row-" + i.id,
    );
  });
  const checklist = div(
    "checklist",
    cards,
    held &&
      div(
        "waiting",
        t(
          "All closure checks must remain open until tasks and validations are marked.",
          "Todos os itens de encerramento devem ficar em aberto até a conclusão das tarefas e validações.",
        ),
      ),
    key(
      div(
        "scroll",
        rows.length
          ? rows
          : div("empty", t("No open items in this group.", "Nenhum item em aberto neste grupo.")),
      ),
      "rows-" + state.m + group,
    ),
  );
  const detail = current
    ? itemDetail(current)
    : div(
        "empty",
        t("Select another group or show all items.", "Escolha outro grupo ou mostre todos os itens."),
      );
  return div(
    "",
    stale && missing(stale),
    div("workbench panel", div("rail", indexList("choose-")), title, checklist, detail),
  );
}
function itemDetail(i) {
  const cls = i.checked && state.only;
  const list = historyOf(i),
    selected = eventFor(list, state.ev);
  const name = div(
    "row",
    span("mono bright", i.id.startsWith("final.") ? labels.final : i.id),
    mark(i),
    span("spacer"),
    src("plan", i.line, "item-line"),
  );
  name.id = "item-head";
  const section = div(
    "detail",
    cls &&
      div(
        "waiting",
        t(
          "This linked item is marked and outside the open filter.",
          "Este item vinculado está marcado e fora do filtro de abertos.",
        ),
      ),
    name,
    excerpt(rich(i.text), 2, "item-description"),
  );
  if (i.id.startsWith("final.")) return section;
  const acs = i.criteria || [];
  const head = div("row trail-title", icon("evidence"), el("strong", "", labels.evidence), span("spacer"));
  for (const ac of acs) {
    head.append(
      button(
        "link",
        [span("badge violet mono", ac), t("Full trace →", "Rastrear →")],
        () => trace(ac, i.id, selected?.line),
        "trace-" + ac,
      ),
    );
  }
  if (!acs.length)
    head.append(
      button(
        "link",
        t("Evidence log →", "Histórico →"),
        () => visit("evidence", { ev: selected?.line }, true),
        "to-evidence",
      ),
    );
  section.append(head);
  if (list.length) {
    const steps = div(
      "steps",
      list.map((e) => eventButton(e, e === selected, () => change({ ev: e.line }), "step-" + e.line)),
    );
    const event = eventDetail(selected);
    const next = list.find((e) => e.line > selected.line && e.action === "Completed");
    if (selected.action === "Reopened" && next)
      event.append(
        button(
          "link",
          t("Marked again", "Marcado novamente") + " · L" + next.line + " →",
          () => change({ ev: next.line }, "step-" + next.line),
          "next-event",
        ),
      );
    const reopening = list.findLast((e) => e.action === "Reopened");
    if (reopening && reopening !== selected)
      event.append(
        button(
          "link",
          t("Latest reopening", "Última reabertura") + " · L" + reopening.line,
          () => change({ ev: reopening.line }, "step-" + reopening.line),
          "why",
        ),
      );
    section.append(div("timeline " + (list.length > 3 ? "long" : "short"), steps, event));
  } else
    section.append(
      div("empty", t("No recorded evidence for this item.", "Nenhuma evidência registrada para este item.")),
    );
  if (!acs.length)
    section.append(
      el("p", "meta", t("No criterion declared for this item.", "Este item não declara um critério.")),
    );
  return section;
}
function eventButton(e, on, action, id) {
  const color = e.action === "Completed" ? "green" : "amber";
  return toggle(
    "event " + color,
    [icon(e.action), span("", labels[e.action]), span("mono", "L" + e.line)],
    on,
    action,
    id,
  );
}
function eventMetadata(e) {
  return e.phase
    ? [e.date, e.phase, e.revision].join(" · ")
    : e.date + t(" · Ambiguous fields shown together", " · Campos ambíguos exibidos juntos");
}
function eventDetail(e) {
  const reopened = e.action === "Reopened";
  return div(
    "reason",
    div(
      "row",
      span(reopened ? "amber" : "green", icon(e.action)),
      el(
        "strong",
        "",
        reopened
          ? t("Why it was reopened", "Motivo da reabertura")
          : t("Completion evidence", "Evidência de conclusão"),
      ),
      span("spacer"),
      src("plan", e.line, "event-line"),
    ),
    excerpt(e.text, 6, "event-body"),
    div("meta", eventMetadata(e)),
  );
}
