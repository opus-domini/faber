function modal(title, content) {
  dialog.replaceChildren(
    div(
      "row dialog-head",
      key(el("h2", "", title), "dialog-title"),
      span("spacer"),
      button("outline", t("Close", "Fechar") + " ×", () => dialog.close(), "close-dialog"),
    ),
    content,
  );
  if (!dialog.open) dialog.showModal();
}
function encodingNotice(k) {
  if (!records[k].invalid_utf8) return null;
  return el(
    "details",
    "notice encoding",
    el(
      "summary",
      "",
      t(
        "Invalid UTF-8. Some characters were replaced for display. View original bytes (Base64).",
        "UTF-8 inválido. Alguns caracteres foram substituídos na exibição. Ver bytes originais (Base64).",
      ),
    ),
    el("code", "", records[k].source_bytes),
  );
}
function source(k, line = 1) {
  const pane = div("raw", encodingNotice(k));
  records[k].source.split("\n").forEach((s, j) => {
    const row = div("line" + (j + 1 === line ? " highlight" : ""), s);
    row.dataset.line = j + 1;
    pane.append(row);
  });
  pane.tabIndex = 0;
  modal(records[k].path + " · L" + line, pane);
  pane.querySelector(".highlight")?.scrollIntoView({ block: "center" });
}
function src(k, line, id) {
  return button("link src", k + ".md · L" + line + " ↗", () => source(k, line), id);
}
function sources() {
  const body = div(
    "source-box",
    el(
      "p",
      "",
      t(
        "Disposable offline snapshot of the full spec. Every included file contains the original Markdown. Reload after running",
        "Cópia offline temporária da especificação inteira, com o Markdown original de cada arquivo. Recarregue após executar",
      ),
    ),
    el("code", "command", "faber preview render " + id),
    el("p", "meta", stamp),
  );
  kinds.forEach((k) => {
    const r = records[k];
    body.append(
      div(
        "source-file",
        div(
          "row",
          el("b", "", r.path),
          span("badge", labels[r.state]),
          span("spacer"),
          present(k) && button("link", "Markdown ↗", () => source(k)),
        ),
        r.digest && div("mono", r.digest),
        encodingNotice(k),
        diagnostics(k),
      ),
    );
  });
  modal(t("Snapshot sources", "Fontes da cópia"), body);
}
// A diagnostic is the line faber status prints, so it stays in English.
function diagnostics(k) {
  const rows = (records[k].diagnostics || []).map((d) => {
    const message = span("", d.message);
    message.lang = "en";
    return button("diagnostic", [span("amber mono", "L" + d.line), message], () => source(k, d.line));
  });
  return pt && rows.length ? [el("p", "meta", "Diagnósticos do faber status, em inglês:"), ...rows] : rows;
}
function unavailable(k) {
  return div(
    "panel pad",
    el("h2", "", labels[k] + " · " + labels[records[k].state]),
    present(k)
      ? [
          el(
            "p",
            "muted",
            t(
              "Read the source to inspect this record. Derived totals and links are unavailable.",
              "Leia o registro original. Totais e vínculos indisponíveis.",
            ),
          ),
          button("link", t("Read record →", "Ler registro →"), () => read(k), "go-read"),
          ...diagnostics(k),
        ]
      : el(
          "p",
          "muted",
          t("This record is absent from the snapshot.", "Este registro está ausente nesta cópia."),
        ),
  );
}
function missing(value) {
  return div(
    "notice",
    icon("warning"),
    t("Target missing in this snapshot", "Destino ausente nesta cópia") + " · " + value,
  );
}
function excerpt(text, lines, id) {
  const p = el("p", "clamp", text);
  p.style.setProperty("--lines", lines);
  const wrap = div("excerpt", p);
  requestAnimationFrame(() => {
    if (!p.isConnected || p.scrollHeight <= p.clientHeight + 2) return;
    const b = button(
      "link",
      t("Read more", "Ler mais"),
      () => {
        const closed = p.classList.toggle("clamp");
        b.textContent = closed ? t("Read more", "Ler mais") : t("Show less", "Mostrar menos");
        b.setAttribute("aria-expanded", String(!closed));
      },
      id,
    );
    wrap.append(b);
  });
  return wrap;
}
function article(k) {
  const body = el("article", "");
  // The HTML here comes exclusively from formatRecord. All other strings are text nodes.
  body.innerHTML = records[k].html;
  const marker = body.firstElementChild;
  if (marker?.tagName === "PRE" && /^<!-- faber:\w+ v1 -->\s*$/.test(marker.textContent)) marker.remove();
  return body;
}
function readView() {
  const k = state.book;
  const files = div(
    "switch files",
    kinds.map((kind) =>
      toggle(
        "",
        [kind + ".md", !present(kind) && span("muted", labels.absent)],
        kind === k,
        () => change({ book: kind, chapter: 0 }),
        "book-" + kind,
      ),
    ),
  );
  if (!present(k)) return div("", files, unavailable(k));
  const body = article(k);
  const sections = [...body.querySelectorAll(":scope > h2,:scope > h3")];
  const toc = div(
    "toc scroll panel",
    div("pad", el("h3", "", labels[k]), span("meta", labels[records[k].state])),
    button("link", "Markdown ↗", () => source(k), "markdown"),
  );
  toc.id = "chapters-" + k;
  const link = (text, num, sub = false) =>
    toggle(
      "chapter" + (sub ? " sub" : ""),
      text,
      state.chapter === num,
      () => {
        change({ chapter: num });
        const heading = main.querySelector("article :is(h1,h2,h3)") || main.querySelector("article");
        heading.tabIndex = -1;
        heading.focus({ preventScroll: true });
        heading.scrollIntoView({ block: "start" });
      },
      "chapter-" + num,
    );
  toc.append(link(t("Full record", "Registro inteiro"), 0));
  sections.forEach((s, i) => toc.append(link(s.textContent, i + 1, s.tagName === "H3")));
  if (state.chapter && sections[state.chapter - 1]) {
    const start = sections[state.chapter - 1];
    let keep = false;
    for (const n of [...body.children]) {
      if (n === start) keep = true;
      else if (n.tagName === "H2" || (n.tagName === "H3" && start.tagName === "H3")) keep = false;
      if (!keep) n.remove();
    }
  }
  for (const li of body.querySelectorAll("li[data-criterion]")) {
    const ac = li.dataset.criterion;
    li.append(" ", button("link", labels.trace + " " + ac + " →", () => trace(ac), "read-" + ac));
  }
  return div("", files, div("reading", toc, div("panel pad", encodingNotice(k), diagnostics(k), body)));
}
function evidenceView() {
  if (!present("plan")) return unavailable("plan");
  const output = div("panel log");
  if (!plan.sections?.length)
    return div(
      "panel pad",
      el("h2", "", labels.evidence),
      el("p", "muted", t("No evidence sections recorded.", "Nenhuma seção de evidências registrada.")),
      button("link", labels.plan + " →", () => read("plan")),
    );
  const lines = plan.source.split("\n");
  plan.sections.forEach(({ start: n, end }, index) => {
    output.append(
      div("row pad", el("h2", "", labels.evidence + " · " + (index + 1)), span("spacer"), src("plan", n)),
    );

    for (let l = n + 1; l < (end || lines.length + 1); l++) {
      const text = lines[l - 1];
      if (!text.trim()) continue;
      const e = events.find((entry) => entry.line === l);
      if (!e) {
        output.append(div("note", src("plan", l), el("p", "", rich(text))));
        continue;
      }
      const row = key(
        el(
          "details",
          "entry",
          el(
            "summary",
            "",
            span(e.action === "Completed" ? "green" : "amber", labels[e.action]),
            " · L" + l + " · " + e.ids.join(", "),
          ),
          div(
            "row",
            e.ids.map((code) =>
              button(
                "link",
                code + " →",
                () =>
                  openPlan(
                    items.find((i) => i.id === code),
                    l,
                  ),
                "log-" + l + "-" + code,
              ),
            ),
          ),
          el("p", "", e.text),
          div("row meta", eventMetadata(e), span("spacer"), src("plan", l)),
        ),
        "log-" + l,
      );
      row.open = l === state.ev;
      output.append(row);
    }
  });
  return output;
}
function revisionLabel(r) {
  const label = span(
    "mono clamp scope",
    r.revision ? rich(r.revision, true) : t("Missing revision", "Versão ausente"),
  );
  label.title = label.textContent;
  return label;
}
function tone(status) {
  return ["APPROVED", "PASS"].includes(status) ? "green" : "amber";
}
function verdictBadge(r, cls = "mono") {
  const token = r.complete || r.verdict === "PENDING" ? r.verdict : labels.partial;
  return span(cls + " " + tone(token), token);
}
function verdict(r) {
  if (!r.complete && r.verdict !== "PENDING") return labels.partial;
  return (
    {
      APPROVED: t("Approved", "Aprovada"),
      PENDING: t("Pending", "Pendente"),
      BLOCKED: t("Blocked", "Bloqueada"),
      CHANGES_REQUESTED: t("Changes requested", "Alterações solicitadas"),
    }[r.verdict] || t("Draft", "Rascunho")
  );
}
function findings(r) {
  if (!r.complete) return span("muted", t("Draft", "Rascunho"));
  const n = r.open_findings.length;
  return span(
    n ? "amber" : "muted",
    (n === 1 ? r.open_findings[0] : n) + t(" open at review", " em aberto na revisão"),
  );
}
function severity(f) {
  return span("mono " + (["BLOCKER", "MAJOR"].includes(f.severity) ? "amber" : "muted"), f.severity);
}
// A finding is a chapter of the review. Read it there, with the way back.
function readFinding(f) {
  const chapters = [...article("review").querySelectorAll(":scope > h2,:scope > h3")];
  const chapter = chapters.findIndex((h) => h.textContent.startsWith(f.id + ":")) + 1;
  visit("read", { book: "review", chapter }, true);
}
function openFindings(r) {
  const list = div(
    "findings",
    div(
      "row",
      el("h3", "", t("Open at this review", "Em aberto nesta revisão")),
      span("count", r.open_findings.length),
    ),
  );
  for (const code of r.open_findings) {
    const f = raised.find((x) => x.id === code);
    list.append(
      f
        ? div(
            "finding",
            div(
              "row",
              button("link", [icon("read"), f.id], () => readFinding(f), "finding-" + f.id),
              severity(f),
              span("spacer"),
              src("review", f.line, "finding-line-" + f.id),
            ),
            el("p", "", rich(f.text)),
          )
        : div("finding", span("mono amber", code)),
    );
  }
  return list;
}
function reviewView() {
  if (!reviews.length) return unavailable("review");
  const selected = reviews.find((r) => r.line === state.rv) || latest;
  const index = div(
    "panel revisions",
    div(
      "pad",
      el("h3", "", t("Reviews in file order", "Revisões na ordem do arquivo")),
      button("link", t("Read full review →", "Ler revisão completa →"), () => read("review"), "review-read"),
    ),
  );
  reviews.forEach((r, i) =>
    index.append(
      toggle(
        "revision",
        [
          div("row", revisionLabel(r), r.phase),
          verdictBadge(r),
          findings(r),
        ],
        r === selected,
        () => change({ rv: r.line }),
        "review-" + i,
      ),
    ),
  );
  const body = div(
    "panel pad review",
    div(
      "row",
      el("h2", "", [selected.phase, verdict(selected)].filter(Boolean).join(" · ")),
      span("spacer"),
      src("review", selected.line, "review-line"),
    ),
    el("p", "", selected.revision ? rich(selected.revision, true) : t("Missing revision", "Versão ausente")),
    div("row", verdictBadge(selected, "badge"), findings(selected)),
    el(
      "p",
      "meta",
      selected.complete
        ? t(
            "This verdict applies to the recorded revision as a whole.",
            "O veredito vale para a versão revisada como um todo.",
          )
        : t(
            "Incomplete evaluation. Read the full review for the recorded text.",
            "Avaliação incompleta. Leia a revisão inteira para consultar o texto registrado.",
          ),
    ),
  );
  if (selected.complete && selected.open_findings.length) body.append(openFindings(selected));
  const results = selected.results || [];
  for (const r of results) {
    body.append(
      div(
        "result",
        div(
          "row",
          button("link", [icon("trace"), r.id], () => trace(r.id), "result-" + r.id),
          span("mono " + tone(r.status), r.status),
          span("spacer"),
          src("review", r.line, "result-line-" + r.id),
        ),
        el("p", "", rich(r.text)),
      ),
    );
  }
  if (origin?.state.view === "trace" && state.ac) {
    requestAnimationFrame(() => $("result-" + state.ac)?.scrollIntoView({ block: "nearest" }));
  }
  return div("reading", index, body);
}
