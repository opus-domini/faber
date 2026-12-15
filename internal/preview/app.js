// The page owns navigation. No path, selector or command comes from record text.
const $ = (id) => document.getElementById(id);
const main = document.querySelector("main"),
  dialog = document.querySelector("dialog");
const { id, time } = document.body.dataset;
const stamp = time.replace("T", " · ").replace(/(:\d\d)([+-]|Z)/, " $2");
const utf8 = new TextDecoder("utf-8", { ignoreBOM: true });
function decode(encoded) {
  return utf8.decode(Uint8Array.from(atob(encoded), (ch) => ch.charCodeAt(0)));
}
const records = JSON.parse(decode($("records").content.textContent));
for (const record of Object.values(records)) record.source = decode(record.source_bytes);
const { requirements, plan, research, review } = records;
const kinds = ["requirements", "research", "plan", "review"];
const criteria = requirements.criteria || [],
  milestones = plan.milestones || [],
  items = plan.items || [],
  events = plan.events || [],
  reviews = review.reviews || [],
  raised = review.findings || [];
const final = (plan.final || []).map((item, i) => ({ ...item, id: "final." + (i + 1) }));
const latest = reviews.at(-1);
const pt = document.documentElement.lang === "pt-BR";
const t = (en, br) => (pt ? br : en);
const labels = {
  requirements: t("Requirements", "Requisitos"),
  research: t("Research", "Pesquisa"),
  read: t("Read", "Ler"),
  plan: t("Plan", "Plano"),
  trace: t("Trace", "Rastrear"),
  evidence: t("Evidence", "Evidências"),
  review: t("Review", "Revisão"),
  final: t("Final checks", "Verificações finais"),
  TASK: t("Tasks", "Tarefas"),
  VAL: t("Validations", "Validações"),
  CLOSE: t("Closure", "Encerramento"),
  Completed: t("Completed", "Concluído"),
  Reopened: t("Reopened", "Reaberto"),
  recognized: t("Recognized", "Reconhecido"),
  absent: t("Absent", "Ausente"),
  partial: t("Partial", "Parcial"),
  invalid: t("Invalid", "Inválido"),
  unrecognized: t("Unrecognized", "Não reconhecido"),
};
const icons = {
  read: "M12 5Q7 2 2 4v16q5-2 10 0 5-2 10 0V4q-5-2-10 1v15",
  plan: "M3 3h8v4H3z M8 11h8v4H8z M13 19h8v3h-8z M5 7v6h3m2 2v6h3",
  trace:
    "M8 11l8-5M8 13l8 5 M2 12a3 3 0 1 0 6 0 3 3 0 1 0-6 0 M16 5a3 3 0 1 0 6 0 3 3 0 1 0-6 0 M16 19a3 3 0 1 0 6 0 3 3 0 1 0-6 0",
  evidence: "M4 4v16m0-13h5m-5 10h5m4-10h8m-8 10h8",
  review: "M3 4h18v13H9l-6 4z M7 9h10m-10 4h6",
  final: "M2 6l2 2 4-5 M2 16l2 2 4-5M11 6h10M11 16h10",
  focus: "M8 3H3v5m13-5h5v5M3 16v5h5m13-5v5h-5",
  Completed: "M2 12a10 10 0 1 0 20 0 10 10 0 1 0-20 0M8 12l3 3 5-6",
  Reopened: "M3 5v6h6M3 11a9 9 0 1 1 2 7",
  open: "M2 12a10 10 0 1 0 20 0 10 10 0 1 0-20 0",
  source: "M6 2h8l5 5v15H6zM14 2v6h5M9 12h7m-7 4h7",
  clock: "M2 12a10 10 0 1 0 20 0 10 10 0 1 0-20 0M12 6v6l4 2",
  list: "M3 5h1M3 12h1M3 19h1M8 5h13M8 12h13M8 19h13",
  warning: "M12 3L2 21h20zM12 9v5m0 3v.1",
};
function icon(name) {
  const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  svg.setAttribute("viewBox", "0 0 24 24");
  svg.setAttribute("aria-hidden", "true");
  const path = document.createElementNS(svg.namespaceURI, "path");
  path.setAttribute("d", icons[name]);
  svg.append(path);
  return svg;
}
function el(tag, cls, ...parts) {
  const node = document.createElement(tag);
  node.className = cls;
  node.append(...parts.flat().filter((x) => x !== null && x !== undefined && x !== false));
  return node;
}
const div = (cls, ...children) => el("div", cls, ...children);
// A passage of a record is Markdown. Outside the reader it is text, so the two
// things a reader meets in every plan are handled here: code spans, and the
// character references that Markdown resolves everywhere else.
const reference = /&(?:#(\d{1,7})|#x([0-9a-f]{1,6})|(amp|lt|gt|quot|apos));/gi;
const named = { amp: "&", lt: "<", gt: ">", quot: '"', apos: "'" };
function resolve(text) {
  return text.replace(reference, (whole, decimal, hex, name) => {
    if (name) return named[name.toLowerCase()];
    const code = decimal ? Number(decimal) : parseInt(hex, 16);
    return code > 0 && code <= 0x10ffff && (code < 0xd800 || code > 0xdfff) ? String.fromCodePoint(code) : whole;
  });
}
// resolved marks a field whose references the inspection already resolved.
function rich(text, resolved = false) {
  const plain = resolved ? (s) => s : resolve;
  const parts = [];
  let at = 0;
  for (const span of text.matchAll(/(?<!`)(`+)(?!`)(.+?)(?<!`)\1(?!`)/g)) {
    parts.push(plain(text.slice(at, span.index)), el("code", "", span[2]));
    at = span.index + span[0].length;
  }
  parts.push(plain(text.slice(at)));
  return parts;
}
const span = (cls, ...children) => el("span", cls, ...children);
function key(node, id) {
  node.id = id;
  return node;
}
function button(cls, content, action, id) {
  const b = el("button", cls, content);
  if (id) b.id = id;
  b.onclick = action;
  return b;
}
function toggle(cls, content, on, action, id) {
  const b = button(cls, content, action, id);
  b.setAttribute("aria-pressed", String(on));
  return b;
}
function select(title, values, value, change, id) {
  const pick = key(el("select", ""), id);
  pick.setAttribute("aria-label", title);
  for (const [k, v] of values) pick.add(new Option(v, k, false, k === value));
  pick.onchange = () => change(pick.value);
  return pick;
}
const present = (k) => records[k].state !== "absent";
const first = kinds.find(present);
const ready = plan.state === "recognized";
const tabs = ["read", "plan", "trace", "evidence", "review"];
const home = ready ? "plan" : "read";
function initial() {
  const [hash, params] = location.hash.slice(1).split("?");
  const q = new URLSearchParams(params);
  const view = ["requirements", "research"].includes(hash) ? "read" : tabs.includes(hash) ? hash : home;
  const item = q.get("item") || "",
    m = q.get("m") || item.split(".")[0];
  const selected = milestones.find((m) => ofMilestone(m.id).some((i) => !i.checked)) || milestones[0];
  return {
    view,
    book: kinds.includes(hash) ? hash : kinds.includes(q.get("book")) ? q.get("book") : first,
    chapter: Number(q.get("chapter")) || 0,
    m: m || selected?.id,
    item,
    group: q.get("group") || "",
    ev: Number(q.get("ev")),
    node: q.get("node") || "",
    ac: q.get("ac") || criteria[0]?.id,
    rv: Number(q.get("rv")),
    only: false,
    focus: false,
    text: false,
    search: "",
    pickerTop: 0,
  };
}
const purpose = article(first).querySelector(":scope > p")?.textContent;
let state = initial(),
  origin;
function address() {
  const q = new URLSearchParams();
  const keys = {
    plan: ["m", "item", "group", "ev"],
    trace: ["ac", "node", "ev"],
    review: ["rv"],
    evidence: ["ev"],
    read: ["book", "chapter"],
  };
  for (const k of keys[state.view]) if (state[k]) q.set(k, state[k]);
  const hash =
    state.view === "read" && ["requirements", "research"].includes(state.book) ? state.book : state.view;
  history.replaceState(null, "", "#" + hash + (q.size ? "?" + q : ""));
}
function position() {
  const panels = {};
  for (const n of main.querySelectorAll(".scroll[id]")) panels[n.id] = n.scrollTop;
  const expanded = new Set([...main.querySelectorAll("details.entry[open]")].map((row) => row.id));
  return { panels, expanded, focus: document.activeElement?.id, top: window.scrollY };
}
function restore(pos, focus) {
  for (const row of main.querySelectorAll("details.entry")) row.open = pos.expanded.has(row.id);
  for (const [id, top] of Object.entries(pos.panels)) if ($(id)) $(id).scrollTop = top;
  window.scrollTo(0, pos.top);
  const target = $(focus || pos.focus);
  if (target) {
    target.focus({ preventScroll: true });
    if (document.activeElement.matches(":focus-visible")) target.scrollIntoView({ block: "nearest" });
  }
}
function change(patch, focus) {
  const pos = position();
  Object.assign(state, patch);
  draw();
  address();
  restore(pos, focus);
}
function visit(view, patch = {}, remember = false) {
  if (remember) origin = { state: { ...state }, position: position(), previous: origin };
  if (!remember) origin = null;
  if (state.view !== view) state.ev = 0;
  Object.assign(state, { view }, patch);
  draw();
  address();
  $("view-title").focus({ preventScroll: true });
  showView(true);
}
function showView(navigating = false) {
  window.scrollTo(0, 0);
  if (state.view === "evidence" && state.ev) $("log-" + state.ev)?.scrollIntoView({ block: "nearest" });
  else if (navigating && matchMedia("(max-width: 760px)").matches) main.querySelector("nav").scrollIntoView();
}
function back() {
  const { state: old, position: pos } = origin;
  origin = origin.previous;
  state = old;
  draw();
  address();
  restore(pos);
}
function read(k) {
  visit("read", { book: k, chapter: 0 }, true);
}
function trace(ac, node = "", ev = 0) {
  visit("trace", { ac, node, ev }, true);
}
function openPlan(i, ev = 0) {
  visit("plan", { m: i.id.split(".")[0], item: i.id, ev, group: groupOf(i) }, true);
}
function jump(k) {
  if (k === "review") visit("review", { rv: 0 });
  else if (k === "final") visit("plan", { m: "final", item: "", group: "", ev: 0 });
  else if (k === "requirements" || k === "research") visit("read", { book: k, chapter: 0 });
  else
    visit(k, k === "plan" && state.m === "final" ? { m: milestones[0]?.id, item: "", group: "", ev: 0 } : {});
}
function header() {
  const theme = select(
    t("Theme", "Tema"),
    [
      ["system", t("System", "Sistema")],
      ["light", t("Light", "Claro")],
      ["dark", t("Dark", "Escuro")],
    ],
    "system",
    (v) => (document.documentElement.dataset.theme = v),
    "theme",
  );
  const brand = button("brand", [span("anvil"), "FABER"], () => visit(home, { focus: false }), "brand");
  document
    .querySelector("header")
    .append(
      div(
        "frame bar",
        brand,
        span("mono path", id),
        span("spacer"),
        span("stamp", icon("clock"), stamp),
        button(
          "outline",
          [icon("source"), t("Sources", "Fontes"), span("count", kinds.filter(present).length)],
          sources,
          "sources",
        ),
        theme,
      ),
    );
  document.querySelector("footer").append(
    div(
      "frame bar",
      span("", t("Offline snapshot · Full spec", "Cópia offline · Especificação inteira"), " · ", id),
      button("link", t("Overview ↑", "Visão geral ↑"), () => visit(home, { focus: false })),
    ),
  );
}
function metric(kind, headline, sub, ico = kind) {
  return button(
    "metric",
    [
      div("row muted", icon(ico), span("label", labels[kind]), span("spacer"), "↗"),
      el("strong", "", headline),
      div("row meta", sub),
    ],
    () => jump(kind),
    "summary-" + kind,
  );
}
function progress(list, segments = false) {
  const n = marked(list);
  const bar = span("meter" + (segments ? " segmented" : ""));
  bar.setAttribute("aria-hidden", "true");
  if (segments) list.forEach((item) => bar.append(span(item.checked ? "filled" : "")));
  else {
    const fill = span("filled");
    fill.style.width = (100 * n) / list.length + "%";
    bar.append(fill);
  }
  return bar;
}
function overview() {
  // The first record names the spec as its heading wrote it. The folder name stands in for a record without one.
  const title =
    records[first].title ||
    id
      .slice(11)
      .replaceAll("-", " ")
      .replace(/^./, (c) => c.toUpperCase());
  const heading = div(
    "row",
    el("h1", "", rich(title)),
    span("spacer"),
    button(
      "link",
      [icon("read"), t("Read", "Ler") + " " + labels[present("plan") ? "plan" : first].toLowerCase()],
      () => read(present("plan") ? "plan" : first),
      "read-plan",
    ),
  );
  // A spec with no recognized record has nothing to count. Say so once.
  if (kinds.filter(present).every((k) => records[k].state === "unrecognized"))
    return div(
      "intro",
      heading,
      purpose && el("p", "purpose", purpose),
      button(
        "notice",
        [
          icon("warning"),
          span(
            "grow",
            t(
              "Faber does not recognize the format of these records, so this page shows each one as written. Progress, trace and review links need the current format.",
              "O Faber não reconhece o formato destes registros, então esta página mostra cada um como foi escrito. Progresso, rastreio e vínculos de revisão dependem do formato atual.",
            ),
          ),
          t("Show diagnostics ↗", "Ver diagnósticos ↗"),
        ],
        sources,
        "issues",
      ),
    );
  const summary = div(
    "summary panel",
    metric(
      "requirements",
      criteria.length
        ? criteria.length +
            (criteria.length === 1 ? t(" criterion", " critério") : t(" criteria", " critérios"))
        : labels[requirements.state],
      present("research") ? t("Research included", "Com pesquisa") : t("No research record", "Sem pesquisa"),
      "read",
    ),
  );
  for (const [k, list] of [
    ["plan", items],
    ["final", final],
  ]) {
    summary.append(
      metric(
        k,
        ready ? ratio(list) : labels[plan.state],
        ready
          ? [
              progress(list),
              openCount(list) + (k === "plan" ? " · " + milestones.length + t(" milestones", " marcos") : ""),
            ]
          : t("See sources", "Ver fontes"),
      ),
    );
  }
  summary.append(
    metric(
      "review",
      latest ? verdict(latest) : labels[review.state],
      latest
        ? [findings(latest), latest.phase, revisionLabel(latest)]
        : t("Review record", "Registro de revisão"),
    ),
  );
  const note = kinds.filter((k) => records[k].diagnostics?.length);
  return div(
    "intro",
    heading,
    purpose && el("p", "purpose", purpose),
    summary,
    note.length > 0
      ? button(
          "notice",
          [
            icon("warning"),
            note.map((k) => labels[k] + " · " + labels[records[k].state]).join(" / "),
            span("spacer"),
            t("Show diagnostics ↗", "Ver diagnósticos ↗"),
          ],
          sources,
          "issues",
        )
      : null,
    latest?.complete &&
      latest.open_findings.length > 0 &&
      button(
        "notice",
        [
          icon("warning"),
          findings(latest),
          span("muted", t("Reviewed revision", "Versão revisada")),
          revisionLabel(latest),
          t("Read review ↗", "Ler revisão ↗"),
        ],
        () => jump("review"),
        "open-findings",
      ),
  );
}
function draw() {
  const tabsBar = div(
    "tabs",
    tabs.map((k) => toggle("tab", [icon(k), labels[k]], k === state.view, () => jump(k), "tab-" + k)),
  );
  // The name stays. The pressed state says whether the overview is hidden.
  const focus = toggle(
    "link",
    [icon("focus"), t("Focus", "Foco")],
    state.focus,
    () => change({ focus: !state.focus }),
    "focus",
  );
  focus.title = t("Hide the overview above the tabs", "Ocultar o resumo acima das abas");
  const nav = el(
    "nav",
    "row",
    tabsBar,
    span("spacer"),
    origin && button("link", "← " + labels[origin.state.view], back, "back"),
    focus,
  );
  const view = {
    plan: planView,
    trace: traceView,
    review: reviewView,
    evidence: evidenceView,
    read: readView,
  }[state.view]();
  const body = key(el("section", "view", view), "view-title");
  body.tabIndex = -1;
  body.setAttribute("aria-label", labels[state.view]);
  main.className = "frame" + (state.focus ? " focused" : "");
  main.replaceChildren(...(state.focus ? [] : [overview()]), nav, body);
  for (const current of main.querySelectorAll(".scroll [aria-pressed=true]")) {
    const box = current.closest(".scroll");
    if (current.offsetTop + current.offsetHeight > box.offsetTop + box.clientHeight)
      box.scrollTop = current.offsetTop - box.offsetTop - 40;
  }
}
window.addEventListener("hashchange", () => {
  origin = null;
  state = initial();
  draw();
  showView();
});
header();
draw();
showView();
