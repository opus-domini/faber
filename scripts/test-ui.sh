#!/usr/bin/env bash
# Serve the specs of a scratch project with faber ui and read them in a browser: the
# interface draws under the policy of the server, with nothing refused and no error.
set -euo pipefail
mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/ui.XXXXXXXX")"
session="$(agent-browser session id --scope worktree --prefix faber-ui-test)"
browser() { agent-browser --session "$session" "$@"; }
server=""
trap 'browser close >/dev/null 2>&1 || true; [ -z "$server" ] || kill "$server" 2>/dev/null || true; rm -rf "$work"' EXIT
check() { browser eval "(() => { if (!($1)) throw Error('$2'); })()"; }
# Every refusal of the policy is kept from the first line of each page, before any of its
# scripts runs, because Chrome reports one to neither the console nor the errors it gives.
cat >"$work/refusals.js" <<'JS'
window.refusals = [];
document.addEventListener("securitypolicyviolation", (e) => window.refusals.push(e.violatedDirective + " " + (e.blockedURI || "inline")));
JS
export AGENT_BROWSER_INIT_SCRIPTS="$work/refusals.js"
clean_console() {
	local errors
	errors="$(browser errors)"
	if [ -n "$errors" ]; then
		printf '%s\n' "$errors" >&2
		exit 1
	fi
	browser eval 'window.refusals.join(", ")'
	check 'window.refusals.length === 0' 'The policy refused part of the page'
}

project="$work/orders"
git init -q "$project"
bin/faber -C "$project" init --specs-lang en >/dev/null
bin/faber -C "$project" spec new check-busy-orders >/dev/null

bin/faber -C "$project" ui --port 0 >"$work/ui.log" 2>&1 &
server=$!
for _ in $(seq 1 50); do
	grep -q '^Serving the interface at ' "$work/ui.log" && break
	sleep 0.1
done
address="$(sed -n 's|^Serving the interface at \(http://127\.0\.0\.1:[0-9]*\)/$|\1|p' "$work/ui.log")"
if [ -z "$address" ]; then
	cat "$work/ui.log" >&2
	exit 1
fi

# The policy the server sends is the one the page draws under.
headers="$(curl -fsS -D - -o /dev/null "$address/")"
if ! grep -qi "^content-security-policy: default-src 'self'; script-src 'self'; style-src 'self';" <<<"$headers"; then
	printf 'The page is served without its policy:\n%s\n' "$headers" >&2
	exit 1
fi

browser set viewport 1440 900
browser open "$address/"
browser wait --fn 'document.querySelector("main h1")?.textContent === "Specs"'
check 'document.querySelector("header a[href=\"/\"]")?.textContent === "Faber"' 'The brand leads to the list'
check 'document.querySelector("header").textContent === "Faberorders"' 'The frame names the project the server reads'
check 'document.title === "Faber"' 'The page names Faber'
check '[...document.styleSheets].some(s => s.href?.startsWith(location.origin + "/assets/")) && document.querySelector("header").getBoundingClientRect().height === 48' 'The sheet of the interface is applied'
clean_console

kill "$server"
wait "$server" 2>/dev/null || true
server=""
echo "The interface reads the specs of a project in a browser."
