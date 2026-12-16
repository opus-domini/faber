#!/usr/bin/env bash
# Serve the specs of scratch projects with faber ui and read them in a browser. Every check
# runs under the policy of the server: after each one, nothing was refused and no request
# left the address the page came from. CHECK=<name> runs one check alone.
set -euo pipefail
mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/ui.XXXXXXXX")"
session="$(agent-browser session id --scope worktree --prefix faber-ui-test)"
browser() { agent-browser --session "$session" "$@"; }
servers=()
cleanup() {
	browser close >/dev/null 2>&1 || true
	for pid in "${servers[@]}"; do kill "$pid" 2>/dev/null || true; done
	rm -rf "$work"
}
trap cleanup EXIT
# shellcheck source=scripts/ui-specs.sh
. scripts/ui-specs.sh

# --- Projects and servers --------------------------------------------------------------

new_project() {
	project="$work/$1"
	git init -q "$project"
	bin/faber -C "$project" init --specs-lang "$2" >/dev/null
}

# serve <name>: start faber ui for the current project on a free port, and set the
# variable <name> to its address. It runs in this shell, so the server is stopped on exit.
serve() {
	local log address
	log="$(mktemp "$work/serve.XXXXXXXX")"
	bin/faber -C "$project" ui --port 0 >"$log" 2>&1 &
	servers+=($!)
	for _ in $(seq 1 50); do
		grep -q '^Serving the interface at ' "$log" && break
		sleep 0.1
	done
	address="$(sed -n 's|^Serving the interface at \(http://127\.0\.0\.1:[0-9]*\)/$|\1|p' "$log")"
	if [ -z "$address" ]; then
		cat "$log" >&2
		exit 1
	fi
	printf -v "$1" '%s' "$address"
}

# expect_state <id> <record> <state>: a synthetic spec reads as its checks expect.
expect_state() {
	local line
	line="$(bin/faber -C "$project" status "$1" | grep " $2 " || true)"
	if ! grep -q " $3 " <<<"$line "; then
		printf 'In the scratch project, %s of %s is not %s: %s\n' "$2" "$1" "$3" "$line" >&2
		exit 1
	fi
}

new_project orders en
busy_orders
rotate_keys
legacy_notes
expect_state 2026-12/15-check-busy-orders plan.md recognized
expect_state 2026-12/15-check-busy-orders review.md partial
expect_state 2026-12/14-rotate-keys requirements.md recognized
expect_state 2026-11/03-legacy-notes requirements.md unrecognized
serve orders
new_project empty en
serve empty

# --- Checking --------------------------------------------------------------------------

# Every refusal of the policy is kept from the first line of each page, before any of its
# scripts runs, because Chrome reports one to neither the console nor the errors it gives.
cat >"$work/refusals.js" <<'JS'
window.refusals = [];
document.addEventListener("securitypolicyviolation", (e) => window.refusals.push(e.violatedDirective + " " + (e.blockedURI || "inline")));
JS
export AGENT_BROWSER_INIT_SCRIPTS="$work/refusals.js"

check() { browser eval "(() => { if (!($1)) throw Error('$2'); })()" >/dev/null; }
# until_true <expression> <reason>: wait until the page makes it true, or fail for the reason.
until_true() {
	if ! browser wait --fn "$1" >/dev/null 2>"$work/wait.log"; then
		printf 'Waited in vain: %s\n' "$2" >&2
		cat "$work/wait.log" >&2
		exit 1
	fi
}
open_page() {
	browser open "$1" >/dev/null
	until_true 'document.querySelector("#view-title") !== null' "The page of $1 draws its title"
}

# policy: no error, nothing refused, and no request left the address of the page.
policy() {
	local errors
	errors="$(browser errors)"
	if [ -n "$errors" ]; then
		printf '%s\n' "$errors" >&2
		exit 1
	fi
	check 'window.refusals.length === 0' 'The policy refused part of the page'
	check 'performance.getEntriesByType("resource").every(e => e.name.startsWith(location.origin + "/"))' 'A request left the server'
}

ran=0
run() {
	local name="$1"
	if [ -n "${CHECK:-}" ] && [ "$CHECK" != "$name" ]; then
		return
	fi
	printf 'check %s\n' "$name"
	"$name"
	policy
	ran=$((ran + 1))
}

# The page comes with its policy, and its own sheet is applied.
served() {
	local headers
	headers="$(curl -fsS -D - -o /dev/null "$orders/")"
	if ! grep -qi "^content-security-policy: default-src 'self'; script-src 'self'; style-src 'self';" <<<"$headers"; then
		printf 'The page is served without its policy:\n%s\n' "$headers" >&2
		exit 1
	fi
	browser set viewport 1440 900 >/dev/null
	open_page "$orders/"
	check '[...document.styleSheets].some(s => s.href?.startsWith(location.origin + "/assets/")) && document.querySelector("header").getBoundingClientRect().height === 48' 'The sheet of the interface is applied'
	check 'document.querySelector("header").textContent.includes("orders") && document.title === "Specs · orders · Faber"' 'The frame and the title name the project the server reads'
}

# The list of AC-11: newest first, the count of a plan, the tone of a verdict, no zero.
list() {
	browser set viewport 1440 900 >/dev/null
	open_page "$orders/"
	check '(ids => ids.length === 3 && ids.every((id, i) => i === 0 || ids[i - 1] > id))([...document.querySelectorAll("[data-spec]")].map(a => a.dataset.spec))' 'The specs are listed newest first'
	check '(row => row.querySelector("[data-count]")?.textContent === "9 of 12" && row.querySelector("[data-verdict] [data-tone]")?.dataset.tone === "amber" && row.querySelector("[data-verdict] [data-tone]")?.textContent === "CHANGES_REQUESTED")(document.querySelector("[data-spec=\"2026-12/15-check-busy-orders\"]"))' 'The busy spec shows 9 of 12 and an amber CHANGES_REQUESTED'
	check '(row => row.textContent.includes("Rotate keys") && row.querySelector("[data-count]") === null && row.querySelector("[data-verdict]") === null)(document.querySelector("[data-spec=\"2026-12/14-rotate-keys\"]"))' 'The spec with requirements alone shows no count'
	check '(row => row.textContent.includes("unrecognized") && !/\b0\b/.test(row.textContent))(document.querySelector("[data-spec=\"2026-11/03-legacy-notes\"]"))' 'The spec with no recognized record shows unrecognized and no zero'
}

# The filter of AC-11 leaves the matching row, and the brand of a spec leads back to it.
filter() {
	browser set viewport 1440 900 >/dev/null
	open_page "$orders/"
	# A part of the title that the ID does not hold.
	browser fill 'input[type=search]' 'Busy Ord' >/dev/null
	until_true 'document.querySelectorAll("[data-spec]").length === 1' 'The filter leaves the matching row'
	check 'document.querySelector("[data-spec]").dataset.spec === "2026-12/15-check-busy-orders" && new URLSearchParams(location.search).get("q") === "Busy Ord"' 'The filter leaves the matching row and is in the address'
	browser click '[data-spec="2026-12/15-check-busy-orders"]' >/dev/null
	until_true 'location.pathname === "/specs/2026-12/15-check-busy-orders"' 'The row opens its spec'
	browser click 'header a[href^="/"]' >/dev/null
	until_true 'location.pathname === "/" && document.querySelectorAll("[data-spec]").length === 1' 'The brand leads back with the filter as it was'
	check 'document.querySelector("input[type=search]").value === "Busy Ord"' 'The brand leads back with the filter as it was'
}

# A project with no spec names faber spec new.
empty_project() {
	browser set viewport 1440 900 >/dev/null
	open_page "$empty/"
	check 'document.querySelector("[data-empty]")?.textContent.includes("faber spec new")' 'The empty project names faber spec new'
}

# Theme keeps its choice after a reload, and System follows the system again.
theme() {
	browser set viewport 1440 900 >/dev/null
	open_page "$orders/?q=busy"
	browser click 'button[popovertarget="theme-menu"]' >/dev/null
	until_true 'document.querySelector("#theme-menu").matches(":popover-open")' 'Theme opens its menu'
	browser click '#theme-menu label:has(input[value="dark"])' >/dev/null
	check 'document.documentElement.dataset.theme === "dark" && getComputedStyle(document.documentElement).colorScheme === "dark"' 'Dark applies at once'
	check 'new URLSearchParams(location.search).get("q") === "busy"' 'Theme keeps the filter'
	browser reload >/dev/null
	until_true 'document.querySelector("#view-title") !== null' 'The list draws again after the reload'
	check 'document.documentElement.dataset.theme === "dark" && document.querySelector("#theme-menu input[value=dark]").checked' 'Dark is kept after a reload'
	browser click 'button[popovertarget="theme-menu"]' >/dev/null
	until_true 'document.querySelector("#theme-menu").matches(":popover-open")' 'Theme opens its menu'
	browser click '#theme-menu label:has(input[value="system"])' >/dev/null
	check 'document.documentElement.dataset.theme === undefined && localStorage.getItem("faber.theme") === "system"' 'System follows the system again'
}

run served
run list
run filter
run empty_project
run theme

if [ "$ran" -eq 0 ]; then
	printf 'No check is named %s.\n' "${CHECK:-}" >&2
	exit 1
fi
printf 'The interface passed %d checks in a browser.\n' "$ran"
