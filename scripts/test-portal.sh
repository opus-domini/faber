#!/usr/bin/env bash
# Create a portal, check its defaults, then customize the team's page and check that the
# served site shows every choice.
set -euo pipefail

mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/portal.XXXXXXXX")"
session="$(agent-browser session id --scope worktree --prefix faber-portal-test)"
browser() {
	agent-browser --session "$session" "$@"
}
server=""
trap 'browser close >/dev/null 2>&1 || true; [ -z "$server" ] || kill "$server" 2>/dev/null || true; rm -rf "$work"' EXIT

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

# The page as faber docs init writes it: the directory names the site and the docs
# language picks the labels.
browser open "$site/#/"
browser set viewport 1440 900
browser wait --fn 'document.querySelector(".markdown-section h1") !== null'
browser eval '
	const expect = (what, got, want) => { if (got !== want) throw Error(what + ": " + got); };
	expect("site name", document.querySelector(".app-name-link").textContent.trim(), "orders");
	expect("skip link", document.body.firstElementChild.textContent, "Pular para o conteúdo");
	expect("search label", document.querySelector(".search input").placeholder, "Buscar nos docs");
	if (!document.title.includes("orders")) throw Error("title: " + document.title);
'
clean_console

# The team makes the page its own. Every choice lives in docs/index.html or in a file it names.
mkdir -p "$project/docs/assets/css" "$project/docs/assets/js" "$project/docs/assets/images"
printf ':root {\n  --accent: #f59e0b;\n}\n' >"$project/docs/assets/css/site.css"
printf '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8"><rect width="8" height="8"/></svg>\n' >"$project/docs/assets/images/logo.svg"
cat >"$project/docs/assets/js/team.js" <<'EOF'
window.$docsify.plugins = (window.$docsify.plugins || []).concat(hook => {
  hook.doneEach(() => { document.documentElement.dataset.teamPlugin = 'ran'; });
});
EOF
# A language of the team loads after Docsify. It notes whether the page was already there.
cat >"$project/docs/assets/js/pedido.js" <<'EOF'
document.documentElement.dataset.renderedEarly = String(document.querySelector('.markdown-section h1') !== null);
Prism.languages.pedido = { keyword: /\b(?:pedido|item)\b/ };
EOF
printf '# Exemplo\n\n```pedido\npedido 42 item 7\n```\n\n```c\nint main(void) { return 0; }\n```\n' >"$project/docs/exemplo.md"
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
    window.$docsify = {
      name: 'Pedidos',
      logo: './assets/images/logo.svg',
      repo: 'https://github.com/acme/pedidos',
      search: { placeholder: 'Procurar' },
      portal: {
        plugins: ['assets/js/team.js'],
        languages: [
          'assets/js/pedido.js',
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
	expect("team label", document.querySelector(".search input").placeholder, "Procurar");
	expect("shipped label beside it", window.$docsify.search.noData, "Nenhum resultado encontrado");
	expect("team plugin", document.documentElement.dataset.teamPlugin, "ran");
	expect("page rendered before the languages", document.documentElement.dataset.renderedEarly, "false");
	if (!tokens("pedido")) throw Error("the language of the team is not highlighted");
	if (!tokens("c")) throw Error("the language with an integrity hash is not highlighted");
	if (!document.title.includes("Pedidos")) throw Error("title: " + document.title);
'
clean_console

printf 'Verified the default portal and a customized one.\n'
