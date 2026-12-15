// The left tree represents declared plan links. Reviews never attach to events.
function traceView() {
  if (!criteria.length) return unavailable("requirements");
  const ac = criteria.find((c) => c.id === state.ac) || criteria[0];
  const at = criteria.indexOf(ac);
  const validations = items.filter((i) => i.criteria?.includes(ac.id));
  const selected = validations.find((i) => i.id === state.node) || validations[0];
  const event = selected && historyOf(selected).find((e) => e.line === state.ev);
  function pick(id) {
    change({ ac: id, node: "", ev: 0 }, "criterion");
  }
  function inspect(node, ev) {
    change({ node, ev });
    // A clamped passage gains its control one frame after it is drawn, and the scroll waits for it.
    if (matchMedia("(max-width: 760px)").matches)
      requestAnimationFrame(() => main.querySelector(".inspector > .row")?.scrollIntoView({ block: "nearest" }));
  }
  const arrow = (dir) => {
    const b = button("", dir === 1 ? "›" : "‹", () => pick(criteria[at + dir].id));
    b.disabled = !criteria[at + dir];
    b.setAttribute(
      "aria-label",
      dir === 1 ? t("Next criterion", "Próximo critério") : t("Previous criterion", "Critério anterior"),
    );
    return b;
  };
  const title = t("Acceptance criterion", "Critério de aceitação");
  const selector = div(
    "switch",
    arrow(-1),
    select(
      title,
      criteria.map((c) => [c.id, c.id]),
      ac.id,
      pick,
      "criterion",
    ),
    arrow(1),
  );
  const mode = div(
    "switch",
    [false, true].map((text) =>
      toggle(
        "",
        text ? t("Text", "Texto") : t("Diagram", "Diagrama"),
        text === state.text,
        () => change({ text }),
        "mode-" + text,
      ),
    ),
  );
  const header = div(
    "panel pad ac",
    div(
      "row",
      el("h2", "", title),
      selector,
      src("requirements", ac.line, "ac-line"),
      ready && span("meta", ratio(validations)),
      span("spacer"),
      mode,
    ),
    excerpt(rich(ac.text), 3, "criterion-text"),
  );
  const tree = div(
    "tree" + (state.text ? " textual" : ""),
    div(
      "row",
      span("badge violet mono", icon("trace"), ac.id),
      span("spacer"),
      span("meta legend", icon("Completed"), labels.Completed, icon("Reopened"), labels.Reopened),
    ),
  );
  key(tree, "branches-" + ac.id);
  tree.classList.add("scroll");
  for (const i of validations) {
    const list = historyOf(i),
      active = i === selected;
    const chooseNode = () => inspect(i.id, 0);
    const card = div(
      "branch-card",
      toggle(
        "node",
        [
          div("row", span("mono violet", i.id), span("spacer"), mark(i)),
          span("", rich(milestones.find((m) => i.id.startsWith(m.id + ".")).text)),
        ],
        active && !event,
        chooseNode,
        "node-" + i.id,
      ),
    );
    if (list.length) {
      const chain = div("chain" + (list.length === 1 ? " single" : ""));
      for (const e of list) {
        const b = eventButton(
          e,
          active && event === e,
          () => inspect(i.id, e.line),
          "node-" + i.id + "-" + e.line,
        );
        b.title = labels[e.action] + " · L" + e.line;
        chain.append(b);
      }
      card.append(chain);
    } else card.append(div("pad meta", t("No evidence recorded", "Sem evidência registrada")));
    tree.append(div("branch" + (active ? " chosen" : ""), card));
  }
  const inspector = div("inspector");
  if (selected) {
    const passage = event
      ? eventDetail(event)
      : div(
          "pad",
          div(
            "row",
            el("h3", "", t("Validation", "Validação")),
            mark(selected),
            span("spacer"),
            src("plan", selected.line, "validation-line"),
          ),
          el("p", "", rich(selected.text)),
        );
    inspector.append(
      div("row pad", span("mono violet", selected.id), event && span("meta", "· L" + event.line)),
      passage,
      button(
        "link to-plan",
        t("Open in plan", "Abrir no plano") + " · " + selected.id + " →",
        () => openPlan(selected, event?.line),
        "from-trace",
      ),
    );
  }
  const revisions = div(
    "panel revisions",
    div(
      "row pad",
      icon("review"),
      el("h3", "", t("Review by revision", "Revisão por versão")),
      span("count", reviews.length),
    ),
  );
  reviews.forEach((r, j) => {
    const result = r.results?.find((c) => c.id === ac.id);
    const b = button(
      "revision",
      [
        div("row", revisionLabel(r), r.phase, " ↗"),
        div("row", ac.id, span("spacer"), span("mono " + tone(result?.status), result?.status || "—")),
        div("row", t("Verdict", "Veredito"), span("spacer"), verdictBadge(r)),
        findings(r),
      ],
      () => visit("review", { rv: r.line, ac: ac.id }, true),
      "revision-" + j,
    );
    b.title = r.revision;
    revisions.append(b);
  });
  if (!reviews.length) revisions.append(unavailable("review"));
  const bad =
    state.ac !== ac.id
      ? state.ac
      : state.node && state.node !== selected?.id
        ? state.node
        : state.ev && !event
          ? "L" + state.ev
          : "";
  return div(
    "",
    bad && missing(bad),
    header,
    div("trace-grid", selected ? div("panel diagram", tree, inspector) : unavailable("plan"), revisions),
  );
}
