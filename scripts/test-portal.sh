#!/usr/bin/env bash
# Create a portal, check its defaults, then customize docs/index.html and check that the
# served site shows every choice, waits for a script that arrives late, requests the web
# fonts first unless the team turned them off, never waits for them more than three
# seconds, and says so when Docsify cannot load.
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

clean_console() {
	local errors
	errors="$(browser errors)"
	if [ -n "$errors" ]; then
		printf '%s\n' "$errors" >&2
		exit 1
	fi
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
	expect("skip link", document.body.firstElementChild.textContent, "Pular para o conteúdo");
	expect("search label", document.querySelector(".search input").placeholder, "Buscar nos docs");
	if (!document.title.includes("orders")) throw Error("title: " + document.title);
	const fonts = document.querySelector("link[rel=stylesheet][href^=\"https://fonts.googleapis.com/css2\"]");
	if (!fonts || !fonts.sheet) throw Error("the style sheet of the web fonts did not load");
	if (!document.querySelector("link[rel=preconnect][href=\"https://fonts.gstatic.com\"]")) throw Error("no early connection to the host of the font files");
	if (![...document.fonts].some(face => face.family.includes("Inter"))) throw Error("Inter is not declared");
'
clean_console

# The team makes the site its own. Every choice lives in docs/index.html or in a file it
# names. Two slips are in the settings on purpose and must not take the site down: one
# plugin named outside a list, and an empty entry in the list of languages.
mkdir -p "$project/docs/assets/css" "$project/docs/assets/js" "$project/docs/assets/images"
printf ':root {\n  --accent: #f59e0b;\n  --warn-accent: #22c55e;\n}\n' >"$project/docs/assets/css/site.css"
printf '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><rect width="8" height="8"/></svg>\n' >"$project/docs/assets/images/logo.svg"
cat >"$project/docs/assets/js/team.js" <<'EOF'
window.$docsify.plugins = (window.$docsify.plugins || []).concat(hook => {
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
printf '# Exemplo\n\n```pedido\npedido 42 item 7\n```\n\n```c\nint main(void) { return 0; }\n```\n\n?> Uma nota do time.\n\n!> Um aviso do time.\n' >"$project/docs/exemplo.md"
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
	for (const [what, selector, mix] of [["tint of a note", "p.warn", "#f59e0b 6%"], ["wash of a warning", "p.tip", "#22c55e 8%"]]) {
		probe.style.background = "color-mix(in srgb, " + mix + ", transparent)";
		expect(what, getComputedStyle(document.querySelector(".markdown-section " + selector)).backgroundColor, getComputedStyle(probe).backgroundColor);
	}
	probe.remove();
	for (const tint of ["--accent-soft", "--accent-ring"]) {
		const value = getComputedStyle(document.documentElement).getPropertyValue(tint);
		if (!value.includes("#f59e0b")) throw Error(tint + " does not follow the accent: " + value);
	}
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
'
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

printf 'Verified the default portal, a customized one, the wait for a late script, the web fonts with their switch and the message without Docsify.\n'
