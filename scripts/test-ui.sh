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

# serve <name> [port]: start faber ui for the current project on the port, or on a free
# one, and set the variable <name> to its address. It runs in this shell, so the server is
# stopped on exit.
serve() {
	local log served
	log="$(mktemp "$work/serve.XXXXXXXX")"
	bin/faber -C "$project" ui --port "${2:-0}" >"$log" 2>&1 &
	servers+=($!)
	for _ in $(seq 1 50); do
		grep -q '^Serving the interface at ' "$log" && break
		sleep 0.1
	done
	served="$(sed -n 's|^Serving the interface at \(http://127\.0\.0\.1:[0-9]*\)/$|\1|p' "$log")"
	if [ -z "$served" ]; then
		cat "$log" >&2
		exit 1
	fi
	printf -v "$1" '%s' "$served"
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

# serve sets each address.
orders="" reservas="" empty=""
new_project orders en
orders_dir="$project"
busy_orders
rotate_keys
unmarked_plan
hostile_markup
legacy_notes
expect_state 2026-12/15-check-busy-orders plan.md recognized
expect_state 2026-12/15-check-busy-orders review.md partial
expect_state 2026-12/14-rotate-keys requirements.md recognized
expect_state 2026-12/13-hold-seats plan.md unrecognized
expect_state 2026-12/13-hold-seats review.md recognized
expect_state 2026-12/12-hostile-markup requirements.md recognized
expect_state 2026-11/03-legacy-notes requirements.md unrecognized
serve orders
new_project reservas pt-BR
busy_orders
rotate_keys
legacy_notes
serve reservas
new_project empty en
serve empty
busy=/specs/2026-12/15-check-busy-orders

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
	check '(ids => ids.length === 5 && ids.every((id, i) => i === 0 || ids[i - 1] > id))([...document.querySelectorAll("[data-spec]")].map(a => a.dataset.spec))' 'The specs are listed newest first'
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

# --- One spec ---------------------------------------------------------------------------

# line_of <file> <text>: the number of the first line of the file that starts with the text.
line_of() { awk -v text="$2" 'index($0, text) == 1 { print NR; exit }' "$1"; }
# json_of <file>: the file as a string of JavaScript.
json_of() { python3 -c 'import json, sys; print(json.dumps(open(sys.argv[1], encoding="utf-8").read()))' "$1"; }

# starts_by <limit> <path>: the view of the path starts at most <limit> px from the top.
starts_by() {
	local top
	open_page "$orders$2"
	top="$(browser eval 'Math.round(document.querySelector("main").getBoundingClientRect().top + scrollY)')"
	if [ "$top" -gt "$1" ]; then
		printf 'The view of %s starts %s px from the top, more than %s.\n' "$2" "$top" "$1" >&2
		exit 1
	fi
}

# AC-12: the view starts at most 180 px from the top at 1366 × 768, and at most 200 px at
# 360 × 640 with a title of two lines.
start() {
	browser set viewport 1366 768 >/dev/null
	starts_by 180 "$busy"
	starts_by 180 "$busy/read/requirements"
	browser set viewport 360 640 >/dev/null
	starts_by 200 "$busy"
	check '(h => Math.round(h.getBoundingClientRect().height / parseFloat(getComputedStyle(h).lineHeight)) === 2)(document.querySelector("header h1"))' 'The title takes two lines in the bar of a phone'
	starts_by 200 "$busy/read/requirements"
}

# leads <id> <path> [search]: the part opens its view, and Back returns to the Overview with
# the focus on the part.
leads() {
	browser click "[id=\"$1\"]" >/dev/null
	until_true "location.pathname === \"$2\" && location.search === \"${3:-}\"" "$1 opens $2${3:-}"
	browser back >/dev/null
	until_true "location.pathname === \"$busy\" && document.activeElement?.id === \"$1\"" "Back returns to the Overview with the focus on $1"
}

# AC-13: each indicator of the spec line and each part of the Overview opens its view.
overview() {
	local dir="$orders_dir$busy" second third purpose entry
	second="$(line_of "$dir/review.md" "## Re-evaluation (2026-12-16)")"
	third="$(line_of "$dir/review.md" "## Re-evaluation (2026-12-17)")"
	purpose="$(line_of "$dir/requirements.md" "Check busy orders before")"
	entry="$(line_of "$dir/plan.md" "- 2026-12-15 · Completed M02")"
	browser set viewport 1440 900 >/dev/null
	open_page "$orders$busy"
	leads line-indicator-criteria "$busy/trace"
	leads line-indicator-plan "$busy/plan"
	leads line-indicator-final "$busy/plan" "?m=final"
	leads line-indicator-review "$busy/review" "?rv=$second"
	leads overview-standing-latest "$busy/review" "?rv=$second"
	leads overview-standing-pending "$busy/review" "?rv=$third"
	leads overview-finding-REV-001 "$busy/review" "?rv=$second&finding=REV-001"
	leads overview-purpose-line "$busy/read/requirements" "?line=$purpose"
	leads overview-read-requirements "$busy/read/requirements"
	leads overview-milestone-M02 "$busy/plan" "?m=M02"
	leads overview-final "$busy/plan" "?m=final"
	leads overview-record-review "$busy/read/review"
	leads overview-evaluation-2 "$busy/review" "?rv=2"
	leads "overview-entry-$entry" "$busy/evidence" "?entry=$entry"
	leads overview-all-entries "$busy/evidence"
}

# ground_is <selector> <tone> <reason>: the element has the tone and its ground.
ground_is() {
	check "(el => { const probe = document.createElement('div'); probe.className = 'bg-$2-ground'; document.body.append(probe); const ground = getComputedStyle(probe).backgroundColor; probe.remove(); return el.dataset.tone === '$2' && getComputedStyle(el).backgroundColor === ground; })(document.querySelector('$1'))" "$3"
}

# AC-14: the sentence of the latest completed evaluation, its open findings above the
# purpose, the pending evaluation in grey, and the approval on its own row.
standing() {
	browser set viewport 1440 900 >/dev/null
	open_page "$orders$busy"
	check '(s => s === document.querySelector("main [data-standing]") && s.textContent.includes("The latest review asks for changes.") && s.textContent.includes("Evaluation 2 read f0254f2 and left 2 findings open.") && s.querySelector("[data-failing=\"AC-02\"]") !== null)(document.querySelector("[data-standing=latest]"))' 'The first sentence names the second evaluation, its revision, two open findings and AC-02'
	ground_is '[data-standing=latest]' amber 'The first sentence is amber'
	check '(rows => rows.length === 2 && rows[0].dataset.finding === "REV-001" && rows[1].dataset.finding === "REV-002" && rows.every(r => r.compareDocumentPosition(document.querySelector("[data-purpose-line]")) & Node.DOCUMENT_POSITION_FOLLOWING))([...document.querySelectorAll("[data-open-findings] [data-finding]")])' 'The two open findings stand above the purpose'
	check '(p => p.textContent.includes("Evaluation 3 at 9c8b7a6 is pending.") && !/APPROVED|CHANGES_REQUESTED/.test(p.textContent))(document.querySelector("[data-standing=pending]"))' 'The pending evaluation carries no verdict of another'
	ground_is '[data-standing=pending]' grey 'The pending evaluation is grey'
	check '[...document.querySelectorAll("[data-evaluation]")].map(r => r.querySelector("[data-tone]").dataset.tone).join() === "green,amber,grey"' 'The approval colors its own row alone'
}

# chosen <milestone> <item>: the Plan shows the milestone and the item chosen.
chosen() {
	check "document.querySelector('[data-plan-milestone=\"$1\"]').hasAttribute('data-chosen') && document.querySelector('[data-plan-item=\"$2\"]').hasAttribute('data-chosen')" "The Plan shows $1 and $2 chosen"
}

# choose <id> <scroll>: scroll the page, then make the choice of the link.
choose() {
	browser eval "scrollTo(0, $2)" >/dev/null
	browser click "[id=\"$1\"]" >/dev/null
	until_true "document.querySelector('[id=\"$1\"]').hasAttribute('data-chosen')" "$1 is chosen"
}

# back_to <search> <id> <scroll>: Back gives the choice, the focus and the place of before.
back_to() {
	browser back >/dev/null
	until_true "location.search === \"$1\"" "Back undoes the choice to $1"
	until_true "document.activeElement?.id === \"$2\" && scrollY === $3" "Back gives the focus to $2 and the place $3 of before"
}

# AC-15: the address of a choice, the history of three choices, and the notices of what an
# address names and the project does not have.
addresses() {
	browser set viewport 1366 768 >/dev/null
	open_page "$orders$busy/plan?m=M02&item=M02.VAL02"
	browser tab new "$orders$busy/plan?m=M02&item=M02.VAL02" >/dev/null
	until_true 'document.querySelector("#view-title") !== null' 'The address opens in another tab'
	chosen M02 M02.VAL02
	browser reload >/dev/null
	until_true 'document.querySelector("#view-title") !== null' 'The Plan draws again after the reload'
	chosen M02 M02.VAL02
	browser tab close >/dev/null
	# A short window, so that the place of each choice is its own.
	browser set viewport 1366 420 >/dev/null
	open_page "$orders$busy/plan"
	choose plan-m-M02 0
	choose plan-item-M02.TASK04 40
	choose plan-item-M02.VAL02 80
	back_to "?m=M02&item=M02.TASK04" plan-item-M02.VAL02 80
	back_to "?m=M02" plan-item-M02.TASK04 40
	back_to "" plan-m-M02 0
	for search in "?m=M02" "?m=M02&item=M02.TASK04" "?m=M02&item=M02.VAL02"; do
		browser forward >/dev/null
		until_true "location.search === \"$search\"" "Forward redoes the choice $search"
	done
	browser set viewport 1366 768 >/dev/null
	open_page "$orders$busy/plan?item=M99.TASK01"
	check 'location.pathname.endsWith("/plan") && document.querySelector("[data-notice=missing]").textContent === "No item M99.TASK01 in this plan."' 'An unknown item opens the Plan with its notice'
	open_page "$orders/specs/2026-12/01-no-such-spec"
	check 'location.pathname === "/" && document.querySelector("[data-notice=missing]").textContent === "No spec 2026-12/01-no-such-spec in this project. Here are the specs it has."' 'An unknown spec opens the list with its notice'
}

# AC-16: the outline leads to each heading, the source is the file, a diagnostic leads to its
# line, and an absent research says so.
read_record() {
	local line file target
	browser set viewport 1366 768 >/dev/null
	open_page "$orders$busy/read/requirements"
	check 'document.querySelectorAll("[data-outline=desk] [data-outline-level=\"2\"]").length === 4' 'The outline holds the four sections of the requirements'
	for line in $(browser eval '[...document.querySelectorAll("[data-outline=desk] [data-outline-level=\"2\"]")].map(a => a.dataset.outlineLine).join(" ")' | tr -d '"'); do
		browser click "[data-outline=desk] [data-outline-line=\"$line\"]" >/dev/null
		until_true "(h => h?.dataset.line === \"$line\" && /^H2$/.test(h.tagName) && h.getBoundingClientRect().top >= 0 && h.getBoundingClientRect().top < innerHeight)(document.querySelector('[data-rendered-of=requirements] [data-chosen]'))" "The outline leads to the heading of line $line, on the screen"
	done
	file="$(json_of "$orders_dir$busy/requirements.md")"
	open_page "$orders$busy/read/requirements?source=true"
	check "document.querySelector('[data-source-of=requirements]').textContent === $file" 'The source is the file, byte for byte'
	open_page "$orders$busy/read/review?source=true"
	target="$(browser eval 'document.querySelector("#read-diagnostic-0").dataset.diagnostic' | tr -d '"')"
	browser click '#read-diagnostic-0' >/dev/null
	until_true "new URLSearchParams(location.search).get('line') === '$target' && (l => l?.dataset.line === '$target' && l.getBoundingClientRect().top >= 0 && l.getBoundingClientRect().bottom <= innerHeight)(document.querySelector('[data-source-of=review] [data-chosen]'))" "The diagnostic leads to line $target, on the screen"
	open_page "$orders$busy/read/research"
	check 'document.querySelector("[data-absent]").textContent === "research.md does not exist in this spec."' 'Read says that research.md is absent'
}

# expect_locked <views>: the tabs of the views, and only them, are locked.
expect_locked() {
	local got
	got="$(browser eval '[...document.querySelectorAll("nav [data-locked]")].map(t => t.dataset.view).join()' | tr -d '"')"
	if [ "$got" != "$1" ]; then
		printf 'The locked tabs are %s, not %s.\n' "$got" "$1" >&2
		exit 1
	fi
	check '[...document.querySelectorAll("nav [data-locked]")].every(t => t.closest("a") === null && t.tabIndex < 0 && t.title !== "" && t.querySelector(".sr-only").textContent.includes(t.title))' 'A locked tab takes no focus as a link and states its reason'
}

# unread <record>: the view shows no count of the record, which the inspection could not
# read: its indicator and its row give its state, and no part counts its work.
unread() {
	local parts
	case "$1" in
	plan) parts='[data-milestone], [data-final], [data-entry], [data-count]' ;;
	review) parts='[data-evaluation], [data-standing]:not([data-standing=none]), [data-open-findings]' ;;
	esac
	check "['#line-indicator-$1', '[data-overview-record=$1] [data-counted]'].every(s => (e => e === null || !/\\d/.test(e.textContent))(document.querySelector(s))) && document.querySelectorAll('$parts').length === 0" "No view shows a count of the $1, which could not be read"
}

# AC-23: the locks of requirements alone, of a plan without its marker and of no record the
# inspection recognizes.
locks() {
	browser set viewport 1440 900 >/dev/null
	open_page "$orders/specs/2026-12/14-rotate-keys"
	check 'location.pathname === "/specs/2026-12/14-rotate-keys" && (n => n.includes("plan.md does not exist.") && n.includes("review.md does not exist."))(document.querySelector("[data-notice=locks]").textContent)' 'Requirements alone open the Overview, with the notice that names plan.md and review.md'
	expect_locked plan,trace,evidence,review
	unread plan
	unread review
	open_page "$orders/specs/2026-12/14-rotate-keys/plan"
	check 'location.pathname === "/specs/2026-12/14-rotate-keys" && document.querySelector("[data-notice=locks]") !== null' 'The address of a locked Plan opens the Overview with the notice'
	open_page "$orders/specs/2026-12/13-hold-seats"
	check 'location.pathname === "/specs/2026-12/13-hold-seats" && document.querySelector("[data-notice=locks]").textContent.includes("plan.md has no format marker.")' 'A plan without its marker opens the Overview, with the notice that names plan.md'
	expect_locked plan,trace,evidence
	unread plan
	check 'document.querySelector("#line-indicator-criteria b").textContent === "2" && document.querySelector("[data-standing=latest]").textContent.includes("approves")' 'The Overview still shows the criteria and the review'
	open_page "$orders/specs/2026-11/03-legacy-notes"
	check 'location.pathname === "/specs/2026-11/03-legacy-notes/read/requirements" && document.querySelectorAll("[data-notice]").length === 1' 'No recognized record opens Read, with one notice'
	expect_locked overview,plan,trace,evidence,review
	check 'document.querySelector("[data-indicators]") === null' 'No indicator counts the work of records it could not read'
	unread plan
	unread review
}

# choose_theme <theme>: Theme applies the theme.
choose_theme() {
	browser click 'button[popovertarget="theme-menu"]' >/dev/null
	until_true 'document.querySelector("#theme-menu").matches(":popover-open")' 'Theme opens its menu'
	browser click "#theme-menu label:has(input[value=\"$1\"])" >/dev/null
	until_true "document.documentElement.dataset.theme === ('$1' === 'system' ? undefined : '$1')" "Theme applies $1"
}

# AC-25: Sources in both themes and at both widths, and Theme on a view with a choice.
sources() {
	local size theme
	for size in "1440 900" "360 640"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		for theme in light dark; do
			open_page "$orders$busy/plan?m=M02&item=M02.VAL02"
			choose_theme "$theme"
			check 'location.search === "?m=M02&item=M02.VAL02"' 'Theme keeps the choices of the view'
			browser click '#sources-button' >/dev/null
			until_true 'document.querySelector("#sources").open' 'Sources opens'
			# shellcheck disable=SC2016
			check '["requirements", "research", "plan", "review"].every(kind => (s => (m => m !== null && s.textContent.includes(`specs/2026-12/15-check-busy-orders/${kind}.md`) && (m.textContent === "absent" ? s.querySelector("[data-digest]") === null : /^sha256:[0-9a-f]{64}$/.test(s.querySelector("[data-digest]").textContent) && Number(s.querySelector("[data-lines]").textContent) > 0))(s.querySelector("h3 [data-tone]")))(document.querySelector(`[data-source=${kind}]`)))' 'Each record shows its path, its state, its digest and its lines'
			check 'document.querySelectorAll("[data-source=review] [data-diagnostic]").length > 0 && document.querySelector("[data-source=review] h3 [data-tone]").dataset.tone === "amber"' 'The review shows its diagnostics and its partial state'
			check '(r => r.left >= 0 && r.right <= innerWidth && r.top >= 0 && r.bottom <= innerHeight)(document.querySelector("#sources").getBoundingClientRect())' 'Sources fits the screen'
			browser press Escape >/dev/null
			until_true '!document.querySelector("#sources").open' 'Escape closes Sources'
		done
	done
	browser reload >/dev/null
	until_true 'document.querySelector("#view-title") !== null' 'The view draws again after the reload'
	check 'document.documentElement.dataset.theme === "dark" && location.search === "?m=M02&item=M02.VAL02"' 'A reload keeps the theme and the choices'
	choose_theme system
}

# The texts of a page that no label of the language explains, outside the text of the
# records, the tokens, the IDs and the paths. A label explains a text that it is, that is one
# of its parts, or that it gives with values in place of its {names}.
cat >"$work/untranslated.js" <<'JS'
(words) => {
  const values = Object.values(words);
  const escape = (s) => s.replace(/[.*+?^$()|[\]\\]/g, "\\$&");
  const patterns = values.map((v) => new RegExp("^" + escape(v).replace(/\{\w+\}/g, ".+") + "$", "s"));
  const pieces = values.flatMap((v) => v.split(/\{\w+\}/)).map((p) => p.trim()).filter(Boolean);
  const outside = (el) => el.closest("[data-written], [translate=no], code, pre") === null;
  const texts = [];
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  for (let node = walk.nextNode(); node; node = walk.nextNode()) {
    const text = node.textContent.replace(/\s+/g, " ").trim();
    if (text && outside(node.parentElement)) texts.push(text);
  }
  for (const el of document.querySelectorAll("[aria-label], [title], [placeholder]")) {
    if (!outside(el)) continue;
    for (const name of ["aria-label", "title", "placeholder"]) {
      const value = el.getAttribute(name)?.trim();
      if (value) texts.push(value);
    }
  }
  const explained = (t) =>
    /^[\d\s·.,:;()–—×/%-]*$/.test(t) || patterns.some((p) => p.test(t)) || pieces.some((p) => p.includes(t));
  return [...new Set(texts.filter((t) => !explained(t)))].join(" | ");
}
JS

# speaks <language> <address>...: every label of each page is in the language.
speaks() {
	local language="$1" words address left
	shift
	words="$(node -e 'import("./web/src/words.ts").then(m => console.log(JSON.stringify(process.argv[1] === "pt-BR" ? m.ptBR : m.en)))' "$language")"
	for address in "$@"; do
		open_page "$address"
		left="$(browser eval "($(cat "$work/untranslated.js"))($words)")"
		if [ "$left" != '""' ]; then
			printf 'On %s, these texts are no label in %s: %s\n' "$address" "$language" "$left" >&2
			exit 1
		fi
	done
}

# AC-26: the labels of the list, the frame, the Overview, Read, Sources and the locks are in
# the language of the project, and the tokens of the records as written.
language() {
	local size
	for size in "1440 900" "360 640"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		speaks en "$orders/" "$orders$busy" "$orders$busy/read/requirements" "$orders$busy/read/review?source=true" "$orders/specs/2026-12/14-rotate-keys" "$orders/specs/2026-11/03-legacy-notes"
		speaks pt-BR "$reservas/" "$reservas$busy" "$reservas$busy/read/requirements" "$reservas$busy/read/review?source=true" "$reservas/specs/2026-12/14-rotate-keys" "$reservas/specs/2026-11/03-legacy-notes"
	done
	open_page "$reservas$busy"
	check 'document.querySelector("#tab-overview").textContent === "Resumo" && document.documentElement.lang === "pt-BR"' 'The project in pt-BR is read in Portuguese'
	check '[...document.querySelectorAll("[data-evaluation] [data-tone]")].map(m => m.textContent).join() === "APPROVED,CHANGES_REQUESTED,PENDING" && document.querySelector("[data-source=plan] h3 [data-tone]").textContent === "recognized"' 'The tokens of the records stay as written'
}

# AC-09: the hostile record is shown as written in Read, on the Overview and in Sources, and
# nothing of it runs or asks the network.
hostile() {
	local spec=/specs/2026-12/12-hostile-markup texts
	texts='["<script>window.ran = 1</script>", "<img src=\"https://example.com/x.png\" onerror=\"window.ran = 1\">", "javascript:window.ran = 1"]'
	browser set viewport 1440 900 >/dev/null
	open_page "$orders$spec/read/requirements"
	check "window.ran === undefined && $texts.every(t => document.querySelector('[data-rendered-of=requirements]').textContent.includes(t))" 'Read shows the three texts as written, and none runs'
	check '[...document.querySelectorAll("[data-rendered-of=requirements] tbody td")].map(c => getComputedStyle(c).textAlign).join() === "left,right,center"' 'The table keeps its alignment'
	open_page "$orders$spec"
	check "window.ran === undefined && $texts.every(t => document.querySelector('main').textContent.includes(t))" 'The Overview shows the three texts as written, and none runs'
	browser click '#sources-button' >/dev/null
	until_true 'document.querySelector("#sources").open' 'Sources opens'
	check 'window.ran === undefined && document.querySelector("[data-source=requirements] [data-digest]") !== null' 'Sources shows the record, and nothing runs'
}

# AC-33: a reading that fails keeps the view, the item, the facts and the time, and says why;
# a reading that succeeds takes the notice away.
outage() {
	local id=2026-12/15-check-busy-orders address port pid read_at facts message
	new_project outage en
	busy_orders
	serve address
	pid="${servers[-1]}"
	port="${address##*:}"
	browser set viewport 1366 768 >/dev/null
	open_page "$address/specs/$id/plan?m=M02&item=M02.VAL02"
	read_at="$(browser eval 'document.querySelector("[data-read-at]").dataset.readAt')"
	facts="$(browser eval 'document.querySelector("[data-checklist]").textContent')"
	kill "$pid"
	wait "$pid" 2>/dev/null || true
	# A reading stays fresh for a second: the window gets the attention back after it.
	browser wait 1100 >/dev/null
	browser eval 'window.dispatchEvent(new Event("focus"))' >/dev/null
	until_true 'document.querySelector("[data-notice=failure]")?.textContent.includes("faber ui")' 'A notice says that the server does not answer and names faber ui'
	check "location.search === '?m=M02&item=M02.VAL02' && document.querySelector('[data-read-at]').dataset.readAt === $read_at && document.querySelector('[data-checklist]').textContent === $facts && document.querySelectorAll('[data-notice]').length === 1" 'The view, the item, the facts and the time stay, with one notice'
	serve address "$port"
	ln -s requirements.md "$project/specs/$id/research.md"
	message="$(curl -sS "$address/api/specs/$id" | python3 -c 'import json, sys; print(json.dumps(json.load(sys.stdin)["error"]))')"
	browser click '#read-again' >/dev/null
	until_true "document.querySelector('[data-notice=failure]')?.textContent.includes($message)" 'The notice gives the message of the inspection'
	check "location.search === '?m=M02&item=M02.VAL02' && document.querySelector('[data-checklist]').textContent === $facts" 'The view and the facts stay'
	rm "$project/specs/$id/research.md"
	browser click '#read-again' >/dev/null
	until_true "document.querySelector('[data-notice=failure]') === null && Number(document.querySelector('[data-read-at]').dataset.readAt) > Number($read_at)" 'A reading that succeeds takes the notice away'
	check "document.querySelector('[data-checklist]').textContent === $facts" 'The facts are those of the files'
}

run served
run list
run filter
run empty_project
run theme
run start
run overview
run standing
run addresses
run read_record
run locks
run sources
run language
run hostile
run outage

if [ "$ran" -eq 0 ]; then
	printf 'No check is named %s.\n' "${CHECK:-}" >&2
	exit 1
fi
printf 'The interface passed %d checks in a browser.\n' "$ran"
