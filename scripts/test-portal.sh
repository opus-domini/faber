#!/usr/bin/env bash
# Create a portal, check its defaults and do on it what a reader does, at the width of a
# desk and of a phone. Then customize docs/index.html and check that the served site shows
# every choice, lets the reader do the same, waits for a script that arrives late, requests
# the web fonts first unless the team turned them off, never waits for them more than
# three seconds, and says so when Docsify cannot load. On the way, compile the heading and
# link cases of the contract tests with the Docsify the site loaded.
set -euo pipefail

mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/portal.XXXXXXXX")"
session="$(agent-browser session id --scope worktree --prefix faber-portal-test)"
browser() {
	agent-browser --session "$session" "$@"
}
server=""
late=""
trap 'browser close >/dev/null 2>&1 || true; for job in $server $late; do kill "$job" 2>/dev/null || true; done; rm -rf "$work"' EXIT

make build BIN_DIR="$work/bin"
faber="$work/bin/faber"
project="$work/orders"
mkdir -p "$project"
git -C "$project" init -q
"$faber" -C "$project" init --docs-lang pt-BR
"$faber" -C "$project" docs init

# The pages a reader acts on. The guide has three long sections, a code block in a shipped
# language, a diagram and an image, and the catalog has two decisions. Two headings carry
# a sign that Docsify takes out of the anchor and leaves two hyphens for.
"$faber" -C "$project" adr new prazo-rigido --title "Recusar reservas no prazo"
"$faber" -C "$project" adr new fila-unica --title "Usar uma fila única"
mkdir -p "$project/docs/assets/images"
printf '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><rect width="8" height="8" fill="#38bdf8"/></svg>\n' >"$project/docs/assets/images/marca.svg"
{
	printf '# Guia\n\nComo um pedido anda.\n\n## Primeira parte\n\n'
	printf '```go\npackage main\n\nfunc main() { println("pedido") }\n```\n\n'
	printf '```mermaid\nflowchart LR\n  A[Pedido] --> B[Separação] --> C[Entrega]\n```\n\n'
	printf '```mermaid\n---\nconfig:\n  layout: dagre\n---\nflowchart LR\n  A[Pedido] --> B[Separação] --> C[Entrega]\n```\n\n'
	printf "![Marca](assets/images/marca.svg ':size=120')\n\n"
	for _ in $(seq 1 25); do printf 'Um pedido entra, é separado e sai para entrega.\n\n'; done
	printf '## Custos & prazos\n\nA palavra sinalizador aparece só nesta parte.\n\n'
	for _ in $(seq 1 25); do printf 'Cada etapa registra quem a fez e quando.\n\n'; done
	printf '## Terceira parte — o fim\n\n'
	for _ in $(seq 1 25); do printf 'A entrega fecha o pedido.\n\n'; done
} >"$project/docs/guia.md"
sed -i 's|^- \[Visão geral\](/)$|&\n- [Guia](/guia.md)|' "$project/docs/_sidebar.md"
grep -q '^- \[Guia\](/guia.md)$' "$project/docs/_sidebar.md"
cp internal/contract/testdata/docsify.json "$project/docs/assets/docsify.json"

"$faber" -C "$project" docs serve --port 0 >"$work/serve.log" 2>&1 &
server=$!
for _ in $(seq 1 50); do
	grep -q '^Serving documentation at ' "$work/serve.log" && break
	sleep 0.1
done
site="$(sed -n 's|^Serving documentation at \(http[^ ]*\)/$|\1|p' "$work/serve.log")"
if [ -z "$site" ]; then
	cat "$work/serve.log" >&2
	exit 1
fi

# No error, and no warning that a setting of the portal is on its way out.
clean_console() {
	local errors
	errors="$(browser errors)"
	if [ -n "$errors" ]; then
		printf '%s\n' "$errors" >&2
		exit 1
	fi
	if browser console | grep -i 'deprecat' >&2; then
		exit 1
	fi
}

# A heading reached by a link rests on its landing line, with nothing over it.
landed() {
	browser wait --fn "(heading => location.hash.endsWith('?id=$1') && heading && Math.abs(heading.getBoundingClientRect().top - parseFloat(getComputedStyle(heading).scrollMarginTop)) < 2)(document.getElementById('$1'))"
	browser eval "{
		const heading = document.getElementById('$1');
		const box = heading.getBoundingClientRect();
		const over = document.elementFromPoint(box.left + 4, box.top + 4);
		if (!heading.contains(over)) throw Error('the heading $1 landed under ' + over.tagName + '.' + over.className);
		const marked = [...document.querySelectorAll('.sidebar-nav .app-sub-sidebar li.active > a')].map(link => decodeURIComponent(link.getAttribute('href')));
		if (marked.length !== 1 || !marked[0].endsWith('?id=$1')) throw Error('the sidebar marks ' + JSON.stringify(marked) + ' with the reader at $1');
	}"
}

# Where the navigation is: open at the left edge, or away past it.
navigation() {
	browser wait --fn "(side => $1)(document.querySelector('.sidebar').getBoundingClientRect())"
	browser eval "{
		const control = document.querySelector('.sidebar-toggle-button');
		const state = [control.getAttribute('aria-label'), control.getAttribute('aria-expanded'), control.parentElement.getAttribute('aria-expanded')].join(', ');
		if (state !== '$2') throw Error('the control of the navigation says ' + state);
	}"
}

# What a reader does on a site, at the width of a desk and then of a phone. Called with
# "source", it expects each diagram as the text of its source: Mermaid did not load.
reader() {
	browser open about:blank
	browser set viewport 1440 900
	browser open "$site/#/"
	browser wait --fn 'document.querySelector(".markdown-section h1") !== null'

	# One control skips to the content. It stays out of view until the keyboard reaches it,
	# it is the first stop of the keyboard and it speaks the language of the site.
	browser eval '
		window.skips = [...document.querySelectorAll("a, button")].filter(control => /^(skip to|pular para)/i.test(control.textContent.trim()));
		if (skips.length !== 1) throw Error(skips.length + " controls skip to the content");
		if (skips[0].textContent !== "Pular para o conteúdo") throw Error("skip label: " + skips[0].textContent);
		if (skips[0].getBoundingClientRect().bottom > 0) throw Error("the control that skips is in view before the keyboard reaches it");
	'
	browser press Tab
	browser eval 'if (document.activeElement !== skips[0] || skips[0].getBoundingClientRect().top < 0) throw Error("the first Tab does not show the control that skips")'
	browser press Enter
	browser eval 'if (!document.activeElement.matches("#main h1")) throw Error("skipping left the focus on " + document.activeElement.tagName)'

	# The sidebar opens a page and lists its sections, and a section lands on its line.
	browser click '.sidebar-nav a[href="#/guia"]'
	browser wait --fn 'document.querySelector(".markdown-section h1")?.textContent.trim() === "Guia"'
	browser eval '{
		const sections = [...document.querySelectorAll(".sidebar-nav .app-sub-sidebar a")].map(link => link.textContent.trim());
		if (sections.join("|") !== "Primeira parte|Custos & prazos|Terceira parte — o fim") throw Error("sections of the page: " + sections.join("|"));
	}'
	browser click '.sidebar-nav a[href$="?id=terceira-parte--o-fim"]'
	landed terceira-parte--o-fim

	# A click on the entry of the open page goes to its top and leaves its sections listed,
	# and the entry never claims to fold them.
	browser eval 'window.sections = () => { const entry = document.querySelector(".sidebar-nav a[href=\"#/guia\"]"); return entry.getAttribute("aria-expanded") + ", " + (entry.parentElement.querySelector(".app-sub-sidebar")?.offsetParent ? "listed" : "gone"); }'
	browser eval 'if (sections() !== "null, listed") throw Error("before a click the entry of the open page says " + sections())'
	for _ in 1 2; do
		browser click '.sidebar-nav a[href="#/guia"]'
		browser wait --fn 'location.hash === "#/guia" && scrollY === 0'
		browser wait 300
		browser eval 'if (sections() !== "null, listed") throw Error("after a click the entry of the open page says " + sections())'
	done

	# The sidebar marks the section being read: the last one whose heading reached the line
	# where a section lands. Docsify alone marks a heading as soon as it is in the upper
	# half of the window.
	browser eval '(async () => {
		for (const [from, reading] of [[300, "Primeira parte"], [40, "Custos & prazos"]]) {
			scrollTo({ top: scrollY + document.getElementById("custos--prazos").getBoundingClientRect().top - from, behavior: "instant" });
			await new Promise(settled => setTimeout(settled, 400));
			const marked = [...document.querySelectorAll(".sidebar-nav .app-sub-sidebar li.active > a")].map(link => link.textContent.trim()).join("|");
			if (marked !== reading) throw Error("with the second heading " + from + " px from the top the sidebar marks " + marked);
		}
	})()'

	# The search is reached from the keyboard and Enter follows its first result.
	browser press Control+k
	browser eval 'if (!document.activeElement.matches(".search input")) throw Error("Ctrl+K did not reach the search field")'
	browser keyboard type sinalizador
	browser wait --fn 'document.querySelector(".results-panel a") !== null'
	browser press Enter
	landed custos--prazos

	# Code in a shipped language is highlighted and its button copies it.
	browser eval 'if (!document.querySelectorAll("pre[data-lang=\"go\"] code .token").length) throw Error("the shipped language is not highlighted")'
	browser click 'pre[data-lang="go"] .code-copy-btn'
	browser wait --fn 'document.querySelector("pre[data-lang=\"go\"] .code-copy-btn").getAttribute("aria-label") === "Copiado"'

	# A diagram is drawn, or stays as the text of its source when Mermaid did not load.
	if [ "${1:-drawn}" = source ]; then
		browser wait --fn 'document.querySelectorAll("#main pre.mermaid.is-failed").length === 2'
		browser eval '{
			const flow = "flowchart LR\n  A[Pedido] --> B[Separação] --> C[Entrega]";
			const shown = [...document.querySelectorAll("#main pre.mermaid")].map(source => source.querySelector("svg") || !source.getBoundingClientRect().height ? "nothing" : source.textContent.trim());
			if (shown.join("|") !== flow + "|---\nconfig:\n  layout: dagre\n---\n" + flow) throw Error("without Mermaid the diagrams show " + shown.join("|"));
			if (document.querySelector("#main .mermaid-frame")) throw Error("a diagram got its controls without a drawing");
		}'
	else
		diagrams
	fi

	# An image opens enlarged and Escape closes it.
	browser click '#main img.zoomable-img'
	browser wait --fn 'document.querySelector(".image-lightbox:not([hidden]) img")?.alt === "Marca"'
	browser press Escape
	browser wait --fn 'document.querySelector(".image-lightbox:not([hidden])") === null'

	# The catalog of decisions lists both and its filter leaves one. The filter is kept
	# while the tab stays open, and its own control clears it.
	browser click '.sidebar-nav a[data-adr-index]'
	browser wait --fn 'document.querySelectorAll(".adr-catalog-table tbody tr").length === 2'
	browser fill '.adr-filter-input' 'fila'
	browser wait --fn 'document.querySelectorAll(".adr-catalog-table tbody tr").length === 1'
	browser eval '{
		const left = document.querySelector(".adr-catalog-table tbody tr").textContent;
		if (!left.includes("Usar uma fila única")) throw Error("the filter left " + left);
	}'
	browser click '.adr-filter-clear'
	browser wait --fn 'document.querySelectorAll(".adr-catalog-table tbody tr").length === 2 && document.querySelector(".adr-filter-input").value === ""'

	# The control of the navigation hides it and brings it back, and says which in words.
	# Its hint names the key that does the same outside a field.
	navigation 'side.left === 0' 'Ocultar navegação, true, true'
	browser eval '{
		const hint = document.querySelector(".sidebar-toggle").title;
		if (hint !== "Pressione \\ para alternar") throw Error("the hint of the control of the navigation says " + hint);
		document.activeElement.blur();
	}'
	browser press '\'
	navigation 'side.right <= 0' 'Mostrar navegação, false, false'
	browser click '.sidebar-toggle'
	navigation 'side.left === 0' 'Ocultar navegação, true, true'
	browser click '.sidebar-toggle'
	navigation 'side.right <= 0' 'Mostrar navegação, false, false'
	browser eval 'if (document.querySelector(".content").getBoundingClientRect().left !== 0) throw Error("the page did not take the room of the navigation")'
	browser click '.sidebar-toggle'
	navigation 'side.left === 0' 'Ocultar navegação, true, true'

	# A missing page is the one the site wrote for it.
	browser open about:blank
	browser open "$site/#/nao-existe"
	browser wait --fn 'document.querySelector(".markdown-section h1") !== null'
	browser eval '{
		const missing = document.querySelector(".markdown-section h1").textContent.trim();
		if (missing !== "Página Não Encontrada") throw Error("a missing page says " + missing);
	}'

	# On a phone the navigation is a drawer. A link that arrives from outside lands below
	# the bar at the top. The control opens the drawer and closes it, and so does a tap on
	# a page, on a section or beside the drawer. Docsify alone leaves it open over a page
	# that has sections.
	browser open about:blank
	browser set viewport 390 844
	browser open "$site/#/guia?id=custos--prazos"
	landed custos--prazos
	browser eval 'if (document.querySelector(".sidebar-nav a[aria-expanded]")) throw Error("an entry of the navigation claims to fold on a page opened by its address")'
	navigation 'side.right <= 0' 'Mostrar navegação, false, false'
	browser click '.sidebar-toggle'
	navigation 'side.left === 0' 'Ocultar navegação, true, true'
	browser click '.sidebar-toggle'
	navigation 'side.right <= 0' 'Mostrar navegação, false, false'
	browser click '.sidebar-toggle'
	navigation 'side.left === 0' 'Ocultar navegação, true, true'
	browser click '.sidebar-nav a[href="#/"]'
	browser wait --fn 'location.hash === "#/" && document.querySelector(".markdown-section h1")?.textContent.trim() !== "Guia"'
	navigation 'side.right <= 0' 'Mostrar navegação, false, false'
	browser click '.sidebar-toggle'
	navigation 'side.left === 0' 'Ocultar navegação, true, true'
	browser click '.sidebar-nav a[href="#/guia"]'
	browser wait --fn 'document.querySelector(".markdown-section h1")?.textContent.trim() === "Guia"'
	navigation 'side.right <= 0' 'Mostrar navegação, false, false'
	browser click '.sidebar-toggle'
	navigation 'side.left === 0' 'Ocultar navegação, true, true'
	browser click '.sidebar-nav a[href$="?id=terceira-parte--o-fim"]'
	landed terceira-parte--o-fim
	navigation 'side.right <= 0' 'Mostrar navegação, false, false'
	browser click '.sidebar-toggle'
	navigation 'side.left === 0' 'Ocultar navegação, true, true'
	browser mouse move 370 500
	browser mouse down left
	browser mouse up left
	navigation 'side.right <= 0' 'Mostrar navegação, false, false'
	browser set viewport 1440 900
}

# Mermaid chooses the layout of a diagram. ELK draws the first one in straight runs. The
# second one asks for dagre in its frontmatter and gets its curves. Then a diagram follows
# the pointer, grows and opens in full screen.
diagrams() {
	browser wait --fn 'document.querySelectorAll("#main .mermaid-frame .mermaid > svg").length === 2'
	browser eval '(async () => {
		const curved = [...document.querySelectorAll("#main .mermaid-frame .mermaid > svg")].map(svg => {
			const edges = [...svg.querySelectorAll(".edgePaths path")];
			return edges.filter(edge => /C/.test(edge.getAttribute("d"))).length + " of " + edges.length;
		});
		if (curved.join(", ") !== "0 of 2, 2 of 2") throw Error("curved edges of the two diagrams: " + curved.join(", "));
		const layout = (await window.mermaidReady).mermaidAPI.getSiteConfig().layout;
		if (layout !== "elk") throw Error("the layout of a diagram that names none: " + layout);
	})()'
	browser eval '
		window.diagram = document.querySelector("#main .mermaid-frame .mermaid");
		diagram.scrollIntoView({block: "center", behavior: "instant"});
		window.drawing = () => diagram.querySelector("svg").getBoundingClientRect();
		window.start = drawing();
	'
	local x y
	x="$(browser eval 'Math.round(start.x + start.width/2)')"
	y="$(browser eval 'Math.round(start.y + start.height/2)')"
	browser mouse move "$x" "$y"
	browser mouse down left
	browser mouse move "$((x + 40))" "$((y + 24))" --steps 8
	browser mouse up left
	browser eval '
		if (Math.abs(drawing().x - start.x - 40) > 1 || Math.abs(drawing().y - start.y - 24) > 1) throw Error("the diagram did not follow the pointer");
		window.moved = drawing();
	'
	browser find role button click --name "Aumentar zoom"
	browser eval 'if (!(drawing().width > moved.width)) throw Error("the diagram did not grow")'
	browser find role button click --name "Abrir em tela cheia com zoom"
	browser wait --fn 'document.querySelector(".mermaid-lightbox:not([hidden])") !== null'
	browser press Escape
	browser wait --fn 'document.querySelector(".mermaid-lightbox:not([hidden])") === null'
}

# A refused request for the web fonts ends the loader's wait at once. This comes first,
# while the browser holds no copy of the style sheet to answer with.
browser open about:blank
browser set viewport 1440 900
browser network route 'https://fonts.googleapis.com/**' --abort
browser open "$site/#/"
browser wait --fn 'document.querySelector(".markdown-section h1") !== null'
browser eval '
	const fonts = document.querySelector("link[rel=stylesheet][href^=\"https://fonts.googleapis.com/css2\"]");
	if (!fonts || document.fonts.size) throw Error("the request for the fonts was not refused: " + document.fonts.size + " faces");
	const started = performance.getEntriesByType("resource")
		.filter(entry => entry.name.includes("/assets/faber/") && entry.name.endsWith(".js") && !entry.name.endsWith("/portal.js"))
		.map(entry => Math.round(entry.startTime));
	if (!started.length || !(Math.min(...started) < 1000)) throw Error("after a refused request the first script started at " + Math.min(...started) + " ms");
'
browser network unroute

# The page as faber docs init writes it: the directory names the site and the docs
# language picks the labels.
browser open about:blank
browser open "$site/#/"
browser wait --fn 'document.querySelector(".markdown-section h1") !== null'
browser eval '
	const expect = (what, got, want) => { if (got !== want) throw Error(what + ": " + got); };
	expect("site name", document.querySelector(".app-name-link").textContent.trim(), "orders");
	expect("search label", document.querySelector(".search input").placeholder, "Buscar nos docs");
	if (!document.title.includes("orders")) throw Error("title: " + document.title);
	const fonts = document.querySelector("link[rel=stylesheet][href^=\"https://fonts.googleapis.com/css2\"]");
	if (!fonts || !fonts.sheet) throw Error("the style sheet of the web fonts did not load");
	if (!document.querySelector("link[rel=preconnect][href=\"https://fonts.gstatic.com\"]")) throw Error("no early connection to the host of the font files");
	if (![...document.fonts].some(face => face.family.includes("Inter"))) throw Error("Inter is not declared");
'
reader
clean_console

# The team makes the site its own. Every choice lives in docs/index.html or in a file it
# names. Two slips are in the settings on purpose and must not take the site down: one
# plugin named outside a list, and an empty entry in the list of languages.
mkdir -p "$project/docs/assets/css" "$project/docs/assets/js" "$project/docs/assets/images"
printf ':root {\n  --accent: #f59e0b;\n  --warn-accent: #22c55e;\n}\n' >"$project/docs/assets/css/site.css"
printf '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><rect width="8" height="8"/></svg>\n' >"$project/docs/assets/images/logo.svg"
cat >"$project/docs/assets/js/team.js" <<'EOF'
window.$docsify.plugins = (window.$docsify.plugins || []).concat((hook, docsify) => {
  window.docsifyOfThePage = docsify;
  hook.doneEach(() => { document.documentElement.dataset.teamPlugin = 'ran'; });
});
EOF
# A language of the team loads after Docsify. It notes whether the page was already there.
cat >"$work/pedido.js" <<'EOF'
document.documentElement.dataset.renderedEarly = String(document.querySelector('.markdown-section h1') !== null);
Prism.languages.pedido = { keyword: /\b(?:pedido|item)\b/ };
EOF
# That language arrives late on purpose. Docsify fetches a page of this site in a few
# milliseconds, so a loader that does not hold the first page renders the code block
# before its language, every time. A file from a CDN proves nothing here: how late it
# arrives depends on the network and on the browser's cache.
python3 - "$work/pedido.js" "$work/late.port" <<'PYTHON' &
import http.server
import pathlib
import sys
import time

body = pathlib.Path(sys.argv[1]).read_bytes()


class Late(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        time.sleep(1.5)
        self.send_response(200)
        self.send_header("Content-Type", "text/javascript")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


server = http.server.HTTPServer(("127.0.0.1", 0), Late)
pathlib.Path(sys.argv[2]).write_text(str(server.server_port))
server.serve_forever()
PYTHON
late=$!
for _ in $(seq 1 50); do
	[ -s "$work/late.port" ] && break
	sleep 0.1
done
if [ ! -s "$work/late.port" ]; then
	printf 'The server of the late language did not start.\n' >&2
	exit 1
fi
printf '# Exemplo\n\n```pedido\npedido 42 item 7\n```\n\n```c\nint main(void) { return 0; }\n```\n\n?> Uma nota do time.\n\n!> Um aviso do time.\n\n> [!WARNING]\n> Um alerta do time.\n\n> ### Um título que abre a citação\n> O texto da citação.\n\n> [!NOTE]\n> ### Um título depois do rótulo\n> O texto da nota.\n\n```\nsem linguagem\n```\n' >"$project/docs/exemplo.md"
cat >"$project/docs/index.html" <<'EOF'
<!DOCTYPE html>
<html lang="pt-BR">
<head>
  <meta charset="UTF-8">
  <title>Serviço de Pedidos</title>
  <meta name="description" content="Como o serviço de pedidos funciona">
  <meta name="viewport" content="width=device-width, initial-scale=1.0, minimum-scale=1.0">
  <meta property="og:title" content="Serviço de Pedidos">
  <meta property="og:image" content="https://example.com/pedidos.png">
  <link rel="icon" href="assets/images/logo.svg">
  <link rel="stylesheet" href="assets/faber/theme.css">
  <link rel="stylesheet" href="assets/css/site.css">
</head>
<body>
  <div id="app"></div>
  <script>
    // Which came first, the answer about the web fonts or the first script the loader adds,
    // and when that script came. With ?silent in the address the answer never reaches the
    // loader, as from a host that takes the connection and says nothing.
    const silent = new URLSearchParams(location.search).has('silent');
    let fontsAnswered = false;
    for (const type of ['load', 'error']) {
      document.addEventListener(type, event => {
        if (event.target.tagName !== 'LINK' || !event.target.href.startsWith('https://fonts.googleapis.com/')) return;
        if (silent) event.stopPropagation();
        else fontsAnswered = true;
      }, true);
    }
    new MutationObserver((records, observer) => {
      const added = records.flatMap(record => [...record.addedNodes]);
      if (!added.some(node => node.tagName === 'SCRIPT' && !node.src.endsWith('/assets/faber/portal.js'))) return;
      document.documentElement.dataset.fontsAnsweredFirst = String(fontsAnswered);
      document.documentElement.dataset.firstScriptAt = String(Math.round(performance.now()));
      observer.disconnect();
    }).observe(document.body, { childList: true });

    window.$docsify = {
      name: 'Pedidos',
      logo: './assets/images/logo.svg',
      repo: 'https://github.com/acme/pedidos',
      search: { placeholder: 'Procurar' },
      portal: {
        plugins: 'assets/js/team.js',
        languages: [
          null,
          'http://127.0.0.1:LATE_PORT/pedido.js',
          {
            src: 'https://cdn.jsdelivr.net/npm/prismjs@1.29.0/components/prism-c.min.js',
            integrity: 'sha384-gaD4ncierlmWk42Z3BmTp37/z+Dqt8V4Wf74UjTvFeo+M+SgnEI6Ysd98pWhksQv'
          }
        ]
      }
    };
  </script>
  <script src="assets/faber/portal.js"></script>
</body>
</html>
EOF
sed -i "s/LATE_PORT/$(cat "$work/late.port")/" "$project/docs/index.html"

browser open about:blank
browser open "$site/#/exemplo"
browser wait --fn 'document.querySelector(".markdown-section h1") !== null'
browser eval '
	const expect = (what, got, want) => { if (got !== want) throw Error(what + ": " + got); };
	const tokens = language => document.querySelectorAll(`pre[data-lang="${language}"] code .token`).length;
	expect("site name", document.querySelector(".app-name-link img").alt, "Pedidos");
	expect("logo", new URL(document.querySelector(".app-name-link img").src).pathname, "/assets/images/logo.svg");
	expect("repository link", document.querySelector("a.github-corner").href, "https://github.com/acme/pedidos");
	expect("accent", getComputedStyle(document.documentElement).getPropertyValue("--accent").trim(), "#f59e0b");
	// One value moves every tint: a note and a warning are drawn over the colors of the team.
	const probe = document.body.appendChild(document.createElement("span"));
	for (const [what, selector, mix] of [["tint of a note", "p.callout.tip", "#f59e0b 6%"], ["wash of a warning", "p.callout.important", "#22c55e 8%"], ["wash of a callout", "div.callout.warning", "#22c55e 8%"]]) {
		probe.style.background = "color-mix(in srgb, " + mix + ", transparent)";
		expect(what, getComputedStyle(document.querySelector(".markdown-section " + selector)).backgroundColor, getComputedStyle(probe).backgroundColor);
	}
	probe.remove();
	for (const tint of ["--accent-soft", "--accent-ring"]) {
		const value = getComputedStyle(document.documentElement).getPropertyValue(tint);
		if (!value.includes("#f59e0b")) throw Error(tint + " does not follow the accent: " + value);
	}
	// A callout written as on GitHub says its kind in the language of the site, and a block
	// that names no language has no label.
	expect("label of a callout", document.querySelector(".markdown-section div.callout.warning > .callout-label").textContent, "Aviso");
	// A quote starts at its first line. A heading that opens it, or that follows the label of
	// a callout, keeps none of the space it has above it on the page.
	const opening = document.querySelector(".markdown-section blockquote > h3:first-child");
	const quote = opening.parentElement;
	const inside = opening.getBoundingClientRect().top - quote.getBoundingClientRect().top - parseFloat(getComputedStyle(quote).paddingTop) - parseFloat(getComputedStyle(quote).borderTopWidth);
	if (Math.abs(inside) > 0.5) throw Error("a heading that opens a quote sits " + inside + " px below its first line");
	const label = document.querySelector(".markdown-section div.callout.note > .callout-label");
	const after = label.nextElementSibling;
	expect("what follows the label of a note", after.tagName, "H3");
	const gap = after.getBoundingClientRect().top - label.getBoundingClientRect().bottom - parseFloat(getComputedStyle(label).marginBottom);
	if (Math.abs(gap) > 0.5) throw Error("a heading after the label of a callout sits " + gap + " px below it");
	expect("label of a block without a language", document.querySelector("pre[data-lang=\"markup\"] .code-block-lang").textContent, "");
	expect("team label", document.querySelector(".search input").placeholder, "Procurar");
	expect("shipped label beside it", window.$docsify.search.noData, "Nenhum resultado encontrado");
	expect("team plugin, named outside a list", document.documentElement.dataset.teamPlugin, "ran");
	expect("page rendered before the late language", document.documentElement.dataset.renderedEarly, "false");
	expect("web fonts answered before the first script", document.documentElement.dataset.fontsAnsweredFirst, "true");
	const at = Number(document.documentElement.dataset.firstScriptAt);
	if (!(at < 1500)) throw Error("the fonts had loaded and the first script still came at " + at + " ms");
	if (!tokens("pedido")) throw Error("the late language of the team is not highlighted");
	if (!tokens("c")) throw Error("the language with an integrity hash is not highlighted");
	if (!document.title.includes("Pedidos")) throw Error("title: " + document.title);
	// The site asked for one Docsify, and the only language from another version of Prism
	// is the one the team wrote that way.
	const asked = performance.getEntriesByType("resource").map(entry => entry.name);
	const docsify = asked.filter(name => name.includes("/docsify@"));
	if (docsify.length !== 1 || docsify[0].includes("/docsify@4.")) throw Error("requests for Docsify: " + docsify.join(", "));
	const prism = name => name.match(/\/prismjs@([^/]+)\/components\/prism-(.+)\.min\.js$/);
	const shipped = prism(asked.find(name => prism(name)?.[2] === "go"))[1];
	const others = asked.filter(name => prism(name) && prism(name)[1] !== shipped).map(name => prism(name)[2]);
	if (others.join() !== "c") throw Error("languages from another version of Prism: " + others.join());
	// Mermaid comes in several files, all of one version, and none of them is Mermaid 11.
	const mermaid = [...new Set(asked.map(name => name.match(/\/mermaid@([^/]+)\//)?.[1]).filter(Boolean))];
	if (mermaid.length !== 1 || mermaid[0].startsWith("11.")) throw Error("versions of Mermaid requested: " + mermaid.join(", "));
'
clean_console

# The cases of the contract tests, compiled by the Docsify this page loaded. A heading gets
# the anchor the file names, and a link or an image reaches the file and the heading the
# file names. The Go port answers from the same file, so the two agree.
browser eval '(async () => {
	const docsify = window.docsifyOfThePage;
	const cases = await (await fetch("assets/docsify.json")).json();
	const compiled = source => new DOMParser().parseFromString(docsify.compiler.compile(source), "text/html");
	const wrong = [];
	for (const item of cases.headings) {
		window.Docsify.slugify.clear();
		const ids = [...compiled(item.headings.map(text => "## " + text + "\n\n").join("")).querySelectorAll("h2")].map(heading => heading.id);
		if (JSON.stringify(ids) !== JSON.stringify(item.docsify)) wrong.push(item.name + ": Docsify gives " + JSON.stringify(ids) + " and the file says " + JSON.stringify(item.docsify));
	}
	const at = route => new Promise(resolve => {
		if (docsify.route.path === route) return resolve();
		window.addEventListener("hashchange", () => setTimeout(resolve, 0), { once: true });
		location.hash = "#" + route;
	});
	const site = location.pathname.replace(/[^/]*$/, "");
	const fileOf = address => new URL(address, location.href).pathname.slice(site.length);
	for (const item of cases.links) {
		await at("/" + item.page.replace(/(^|\/)README\.md$/, "$1").replace(/\.md$/, ""));
		const element = compiled(item.link).querySelector("a, img");
		const got = {};
		if (element.tagName === "IMG") {
			got.file = fileOf(element.getAttribute("src"));
		} else {
			got.href = element.getAttribute("href");
			const route = docsify.router.parse(location.origin + location.pathname + got.href);
			got.file = fileOf(docsify.router.getFile(route.path));
			got.anchor = route.query.id;
		}
		const want = { href: item.href, file: item.file, anchor: item.anchor };
		if (JSON.stringify(got, Object.keys(want)) !== JSON.stringify(want, Object.keys(want))) wrong.push(item.name + ": Docsify gives " + JSON.stringify(got) + " and the file says " + JSON.stringify(want));
	}
	if (!cases.headings.length || !cases.links.length) throw Error("the file of cases is empty");
	if (wrong.length) throw Error(wrong.join("\n"));
})()'
reader
clean_console

# The wait for the fonts ends in three ways. A refused request ended it at the start of
# this script and the style sheet that loaded ended it above. A host that says nothing
# holds the site for three seconds and no longer.
browser open about:blank
browser open "$site/?silent#/exemplo"
browser wait --fn 'document.querySelector(".markdown-section h1") !== null'
browser eval '
	const at = Number(document.documentElement.dataset.firstScriptAt);
	if (!(at >= 3000 && at < 4000)) throw Error("without an answer about the fonts the first script came at " + at + " ms");
	if (!document.querySelectorAll("pre[data-lang=\"pedido\"] code .token").length) throw Error("the page lost its highlighting");
'

# A team that may not call Google Fonts turns them off with one setting. Nothing is
# requested from there, and the theme falls back to the fonts of the system.
sed -i 's/^      portal: {$/      portal: {\n        fonts: false,/' "$project/docs/index.html"
grep -q '^        fonts: false,$' "$project/docs/index.html"
browser open about:blank
browser open "$site/#/exemplo"
browser wait --fn 'document.querySelector(".markdown-section h1") !== null'
browser eval '
	if (document.querySelector("link[href*=\"//fonts.g\"]")) throw Error("a link to the web fonts is in the page");
	const asked = performance.getEntriesByType("resource").map(entry => entry.name).filter(name => /\/\/fonts\.(googleapis|gstatic)\.com\//.test(name));
	if (asked.length) throw Error("requested " + asked.join(", "));
	if (document.fonts.size) throw Error(document.fonts.size + " web font faces are declared");
	if (!document.querySelectorAll("pre[data-lang=\"pedido\"] code .token").length) throw Error("the page lost its highlighting");
'
clean_console

# Without Mermaid a diagram stays as the text of its source and the site says why in the
# console. Everything else a reader does still works.
browser open about:blank
browser network route '**/mermaid@*' --abort
reader source
clean_console
browser console | grep 'failed to load Mermaid' >/dev/null
browser network unroute

# Without Docsify there is no page to show. The reader is told why, in the language of
# the site, where a blank screen would say nothing.
browser open about:blank
browser network route '**/docsify@*' --abort
browser open "$site/#/exemplo"
browser wait --fn 'document.querySelector("#app .noscript-message") !== null'
browser eval '
	const told = document.querySelector("#app .noscript-message").textContent;
	if (!told.startsWith("Este site não conseguiu carregar o Docsify")) throw Error("message: " + told);
	if (document.querySelector(".markdown-section")) throw Error("a page rendered without Docsify");
'
browser network unroute

printf 'Verified the default portal, a customized one, what a reader does on both and without Mermaid, the cases of the contract tests, the wait for a late script, the web fonts with their switch and the message without Docsify.\n'
