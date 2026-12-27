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

# new_project <name> <language>: a project with one commit, which the evaluations name.
new_project() {
	project="$work/$1"
	git init -q "$project"
	bin/faber -C "$project" init --specs-lang "$2" >/dev/null
	git -C "$project" add -A
	GIT_CONFIG_GLOBAL=/dev/null git -C "$project" -c user.name=Fixture -c user.email=fixture@example.com commit -qm 'Open the project'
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
orders="" reservas="" empty="" kept=""
new_project orders en
orders_dir="$project"
busy_orders
rotate_keys
unmarked_plan
hostile_markup
dense_plan
evening_waitlist
every_state
long_evening
legacy_notes
expect_state 2026-12/15-check-busy-orders plan.md recognized
expect_state 2026-12/15-check-busy-orders execution.md recognized
expect_state 2026-12/15-check-busy-orders review.md recognized
expect_state 2026-12/14-rotate-keys requirements.md recognized
expect_state 2026-12/13-hold-seats plan.md unrecognized
expect_state 2026-12/13-hold-seats review.md recognized
expect_state 2026-12/12-hostile-markup requirements.md recognized
expect_state 2026-12/11-dense-plan plan.md recognized
expect_state 2026-12/11-dense-plan execution.md recognized
expect_state 2026-12/11-dense-plan review.md recognized
expect_state 2026-12/10-evening-waitlist plan.md recognized
expect_state 2026-12/10-evening-waitlist execution.md recognized
expect_state 2026-12/10-evening-waitlist review.md recognized
expect_state 2026-12/09-every-state plan.md recognized
expect_state 2026-12/09-every-state execution.md recognized
expect_state 2026-12/09-every-state review.md recognized
expect_state 2026-12/08-long-evening requirements.md recognized
expect_state 2026-12/08-long-evening plan.md recognized
expect_state 2026-12/08-long-evening execution.md recognized
expect_state 2026-12/08-long-evening review.md recognized
expect_state 2026-11/03-legacy-notes requirements.md unrecognized
serve orders
new_project reservas pt-BR
busy_orders
rotate_keys
legacy_notes
serve reservas
new_project empty en
serve empty
new_project kept en
kept_reviews
expect_state 2026-11/20-import-old-notes review.md recognized
expect_state 2026-11/21-break-the-review review.md invalid
serve kept
busy=/specs/2026-12/15-check-busy-orders
dense=/specs/2026-12/11-dense-plan
waitlist=/specs/2026-12/10-evening-waitlist
waitlist_dir="$orders_dir/specs/2026-12/10-evening-waitlist"
every=/specs/2026-12/09-every-state
long=/specs/2026-12/08-long-evening
long_dir="$orders_dir$long"

# --- Checking --------------------------------------------------------------------------

# Every refusal of the policy is kept from the first line of each page, before any of its
# scripts runs, because Chrome reports one to neither the console nor the errors it gives.
cat >"$work/refusals.js" <<'JS'
window.refusals = [];
document.addEventListener("securitypolicyviolation", (e) => window.refusals.push(e.violatedDirective + " " + (e.blockedURI || "inline")));
JS
export AGENT_BROWSER_INIT_SCRIPTS="$work/refusals.js"

check() { browser eval "(() => { if (!($1)) throw Error('$2'); })()" >/dev/null; }
# until_true <expression> <reason>: wait until the page makes it true, or fail for the reason
# and what the page showed, since a runner keeps no page to look at afterwards.
until_true() {
	if ! browser wait --fn "$1" >/dev/null 2>"$work/wait.log"; then
		printf 'Waited in vain: %s\n' "$2" >&2
		cat "$work/wait.log" >&2
		printf 'The page showed: %s\n' "$(browser eval 'JSON.stringify({ address: location.pathname + location.search, focus: document.activeElement?.id || document.activeElement?.tagName, scrollY, height: document.scrollingElement.scrollHeight, window: [innerWidth, innerHeight], visibility: document.visibilityState })' 2>&1)" >&2
		exit 1
	fi
}
# open_page <address>: leave the page in view under the policy, then open the address and
# wait for its title.
open_page() {
	kept
	browser open "$1" >/dev/null
	until_true 'document.querySelector("#view-title") !== null' "The page of $1 draws its title"
}

# kept: the page in view refused nothing and made no request away from its address.
kept() {
	check '(window.refusals ?? []).length === 0' "The policy refused part of $(browser eval 'location.pathname + location.search')"
	check 'performance.getEntriesByType("resource").every(e => e.name.startsWith(location.origin + "/"))' 'A request left the server'
}

# policy: no error, and the page in view kept to the policy.
policy() {
	local errors
	errors="$(browser errors)"
	if [ -n "$errors" ]; then
		printf '%s\n' "$errors" >&2
		exit 1
	fi
	kept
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

# The page comes with its policy, and its own sheet is applied. The bundle carries the
# notices of the code it holds: every package the interface depends on, and the icons.
served() {
	local headers notices wanted
	headers="$(curl -fsS -D - -o /dev/null "$orders/")"
	if ! grep -qi "^content-security-policy: default-src 'self'; script-src 'self'; style-src 'self';" <<<"$headers"; then
		printf 'The page is served without its policy:\n%s\n' "$headers" >&2
		exit 1
	fi
	notices="$(curl -fsS -D - "$orders/licenses.txt")"
	while IFS= read -r wanted; do
		if ! grep -qiF -- "$wanted" <<<"$notices"; then
			printf '/licenses.txt lacks %s\n' "$wanted" >&2
			exit 1
		fi
	done < <(
		python3 -c 'import json; [print(f"## {name} - ") for name in json.load(open("web/package.json"))["dependencies"]]'
		printf '%s\n' 'content-type: text/plain; charset=utf-8' 'Copyright (c) 2026 Lucide Icons and Contributors' 'Copyright (c) 2013-present Cole Bemis'
	)
	browser set viewport 1440 900 >/dev/null
	open_page "$orders/"
	check '[...document.styleSheets].some(s => s.href?.startsWith(location.origin + "/assets/")) && document.querySelector("header").getBoundingClientRect().height === 48' 'The sheet of the interface is applied'
	check 'document.querySelector("header").textContent.includes("orders") && document.title === "Specs · orders · Faber"' 'The frame and the title name the project the server reads'
}

# The list of AC-11: newest first, the count of a plan, the tone of a verdict, no zero.
list() {
	browser set viewport 1440 900 >/dev/null
	open_page "$orders/"
	check '(ids => ids.length === 9 && ids.every((id, i) => i === 0 || ids[i - 1] > id))([...document.querySelectorAll("[data-spec]")].map(a => a.dataset.spec))' 'The specs are listed newest first'
	check '(row => row.querySelector("[data-count]")?.textContent === "9 of 13" && row.querySelector("[data-verdict] [data-tone]")?.dataset.tone === "amber" && row.querySelector("[data-verdict]")?.dataset.verdict === "changes requested" && row.querySelector("[data-verdict] [data-tone]")?.textContent === "Changes requested")(document.querySelector("[data-spec=\"2026-12/15-check-busy-orders\"]"))' 'The busy spec shows 9 of 13 and an amber verdict'
	check '(row => row.textContent.includes("Rotate keys") && row.querySelector("[data-count]") === null && row.querySelector("[data-verdict]") === null)(document.querySelector("[data-spec=\"2026-12/14-rotate-keys\"]"))' 'The spec with requirements alone shows no count'
	check '(row => row.querySelector("[data-unread]")?.textContent === "Format not recognized" && row.querySelector("[data-record]") === null && !/\b0\b/.test(row.textContent))(document.querySelector("[data-spec=\"2026-11/03-legacy-notes\"]"))' 'The spec with no recognized record says once that its format is not recognized, and no zero'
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

choose_option() {
	browser click "$1" >/dev/null
	browser click "$1-options [role=option][data-value=\"$2\"]" >/dev/null
}

select_controls() {
	browser set viewport 360 640 >/dev/null
	open_page "$orders/"
	browser click '#filter-sort' >/dev/null
	check 'document.querySelector("#filter-sort-options").matches(":popover-open")' 'The order menu opens'
	browser set viewport 1260 800 >/dev/null
	until_true '!document.querySelector(":popover-open")' 'The menu closes with its mobile trigger'
	browser click '#filter-review' >/dev/null
	browser press End >/dev/null
	check 'document.querySelector("#filter-review").value === ""' 'Browsing leaves the selected review unchanged'
	browser press Escape >/dev/null
	check '!document.querySelector(":popover-open") && document.activeElement.id === "filter-review"' 'Escape cancels and keeps focus on the trigger'
	browser click '#filter-review' >/dev/null
	browser click '#filter-review' >/dev/null
	check '!document.querySelector(":popover-open")' 'Pressing the trigger twice closes the menu'
	browser click '#filter-review' >/dev/null
	browser click '#search-specs' >/dev/null
	check '!document.querySelector(":popover-open") && document.activeElement.id === "search-specs"' 'An outside click closes the menu and moves focus'
	browser click '#page-size' >/dev/null
	check '(r => r.top >= 0 && r.bottom <= innerHeight && r.right <= innerWidth && r.left >= 0)(document.querySelector("#page-size-options").getBoundingClientRect())' 'The footer menu fits in the viewport'
	browser press End >/dev/null
	browser press Enter >/dev/null
	until_true 'new URLSearchParams(location.search).get("size") === "50"' 'Enter accepts the highlighted page size'
}

# Sort and filter the whole catalog. Its technical fields stay available
# without making the revision a permanent, unlabeled column.
spec_table() {
	local size
	browser set viewport 1260 900 >/dev/null
	open_page "$orders/"
	check 'document.querySelector("table th[aria-sort=descending] button")?.id === "sort-date"' 'Date starts with newest first'
	browser click '#sort-date' >/dev/null
	until_true 'document.querySelector("tbody [data-spec]")?.dataset.spec === "2026-11/03-legacy-notes"' 'Date toggles to oldest first'
	choose_option '#filter-review' changes
	until_true 'document.querySelectorAll("[data-spec]").length > 0 && [...document.querySelectorAll("[data-spec]")].every(row => row.querySelector("[data-verdict]")?.dataset.verdict === "changes requested")' 'Every remaining row has changes requested'
	browser fill '#search-specs' 'busy orders' >/dev/null
	until_true 'document.querySelectorAll("[data-spec]").length === 1' 'The title search combines with the verdict filter'
	commit="$(git -C "$orders_dir" rev-parse --short=7 HEAD)"
	check "!document.querySelector('tbody').textContent.includes('$commit')" 'The reviewed revision stays out of the main table'
	check '(() => {
	  const box = document.querySelector(".spec-review [data-pill]").getBoundingClientRect();
	  const hint = document.elementFromPoint(box.left + box.width / 2, box.top + box.height / 2).closest("[title]");
	  return hint?.title.includes("Recorded verdict · changes requested");
	})()' 'Hovering over the review label exposes the original verdict through the row link'
	browser focus 'tbody th a' >/dev/null
	browser press Tab >/dev/null
	check 'document.activeElement.matches(".spec-more button")' 'The details arrow takes the keyboard after the title'
	browser click 'tbody .spec-more button' >/dev/null
	check "document.querySelector('.spec-details')?.textContent.includes('Reviewed revision$commit') && document.querySelector('.spec-details [data-record=review]')?.dataset.recordState === 'recognized'" 'The details name the revision and the state of the review'
	browser click 'tbody button[aria-expanded=true]' >/dev/null
	browser click 'tbody tr[data-spec]' >/dev/null
	until_true 'location.pathname === "/specs/2026-12/15-check-busy-orders"' 'The row opens the spec'
	browser click 'header a[href^="/"]' >/dev/null
	until_true 'location.pathname === "/" && document.querySelector("#filter-review")?.value === "changes" && document.querySelector("th[aria-sort=ascending] button")?.id === "sort-date" && document.querySelectorAll("[data-spec]").length === 1' 'The brand returns to the search, review filter and order'
	for size in 761 900 1160; do
		browser set viewport "$size" 740 >/dev/null
		check '[...document.querySelectorAll(".spec-table thead button")].every(name => {
		  const text = document.createRange();
		  text.selectNodeContents(name);
		  const box = text.getBoundingClientRect();
		  return box.height > 0 && box.height < 30 && box.right <= name.closest("th").getBoundingClientRect().right;
		})' "At $size px each name of the table keeps to one line of its own column"
	done
	browser set viewport 360 740 >/dev/null
	choose_option '#filter-sort' title
	until_true 'new URLSearchParams(location.search).get("sort") === "title" && document.documentElement.scrollWidth <= innerWidth' 'A phone can change the order without scrolling sideways'
}

# A project with no spec names faber spec new.
empty_project() {
	browser set viewport 1440 900 >/dev/null
	open_page "$empty/"
	check 'document.querySelector("[data-empty]")?.textContent.includes("faber spec new")' 'The empty project names faber spec new'
}

# Switch the branch of the disposable checkout while the page stays open.
project_bar() {
	local ref
	ref="$(git -C "$orders_dir" symbolic-ref HEAD)"
	browser set viewport 1260 900 >/dev/null
	open_page "$orders/?q=busy"
	check 'document.querySelector("#auto-refresh").value === "30"' 'The default interval is 30 seconds'
	choose_option '#auto-refresh' 10
	browser eval 'document.querySelector("#search-specs").focus()' >/dev/null
	git -C "$orders_dir" symbolic-ref HEAD refs/heads/demo/long-branch-name-for-the-busy-orders-project
	until_true 'document.querySelector("[data-git-head] bdi")?.textContent === "demo/long-branch-name-for-the-busy-orders-project"' 'A timed reading picks up a branch switch'
	check 'location.search === "?q=busy" && document.activeElement.id === "search-specs"' 'The search and focus survive a timed reading'
	choose_option '#auto-refresh' 0
	browser set viewport 761 820 >/dev/null
	open_page "$orders$busy"
	check 'document.querySelector("#auto-refresh").value === "0" && document.querySelector("header code").textContent === location.pathname.slice(7)' 'The interval choice and spec ID are in the spec header'
	check '(p => p.scrollWidth <= p.clientWidth && p.getBoundingClientRect().right < document.querySelector("header time").getBoundingClientRect().left)(document.querySelector(".bar-project"))' 'Long branch names and spec IDs fit before the clock'
	git -C "$orders_dir" symbolic-ref HEAD "$ref"
	browser click '#read-again' >/dev/null
	until_true 'document.querySelector("[data-git-head] bdi").textContent !== "demo/long-branch-name-for-the-busy-orders-project"' 'Manual refresh works with periodic refresh off'
	choose_option '#auto-refresh' 30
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
	local dir="$orders_dir$busy" first second purpose
	first=EVAL-001
	second=EVAL-002
	purpose="$(line_of "$dir/requirements.md" "Check busy orders before")"
	browser set viewport 1440 900 >/dev/null
	open_page "$orders$busy"
	leads line-indicator-criteria "$busy/trace"
	leads line-indicator-plan "$busy/plan"
	leads line-indicator-final "$busy/plan" "?m=final"
	leads line-indicator-review "$busy/review" "?rv=$second"
	leads overview-standing-latest "$busy/review" "?rv=$second"
	leads overview-finding-REV-001 "$busy/review" "?finding=REV-001"
	leads overview-failing-AC-02 "$busy/trace" "?ac=AC-02"
	leads overview-record-requirements "$busy/read/requirements"
	leads overview-record-plan "$busy/plan"
	leads overview-record-execution "$busy/evidence"
	leads overview-record-review "$busy/review"
	leads overview-purpose-line "$busy/read/requirements" "?line=$purpose"
	leads overview-remaining-items "$busy/plan" "?m=M02"
	leads overview-remaining-final "$busy/plan" "?m=final"
	leads overview-limits-line "$busy/read/review" "?line=$(line_of "$dir/review.md" '### EVAL-002')"
	leads "overview-evaluation-$(line_of "$dir/review.md" "### EVAL-001")" "$busy/review" "?rv=$first"
}

# Compare the marks of the two parts of the Overview. Text, icon shape and
# color can differ, but each should sit on the same grid.
marks() {
	local third
	third=EVAL-003
	browser set viewport 1260 900 >/dev/null
	open_page "$orders$busy"
	check '(() => {
	  const measure = selector => {
	    const mark = document.querySelector(selector);
	    const style = getComputedStyle(mark);
	    const icon = mark.querySelector("svg").getBoundingClientRect();
	    const box = mark.getBoundingClientRect();
	    if (Math.abs(icon.top + icon.height / 2 - box.top - box.height / 2) > 0.5) return null;
	    return [box.height, icon.width, style.font, style.gap].join("|");
	  };
	  const marks = ["[data-failing] [data-token]", "[data-evaluation] [data-token]"].map(measure);
	  return marks[0] !== null && new Set(marks).size === 1;
	})()' 'Results and verdicts share the same dimensions and centered icon'
	browser set viewport 360 740 >/dev/null
	check '(() => {
	  const verdicts = [...document.querySelectorAll("[data-evaluation] [data-token]")];
	  return verdicts.some(el => el.textContent === "Changes requested" && el.closest("[data-verdict]")?.dataset.verdict === "changes requested") &&
	    verdicts.every(el => el.offsetHeight === verdicts[0].offsetHeight && el.scrollWidth <= el.clientWidth && el.getBoundingClientRect().right <= innerWidth);
	})()' 'Long verdicts fit on a phone without splitting the label'
	browser set viewport 320 740 >/dev/null
	open_page "$orders$waitlist/review?rv=$third"
	check '(() => {
	  const label = document.querySelector("[data-standing] [data-verdict^=changes] [data-token] > span");
	  return label.textContent === "Changes requested" && label.offsetHeight <= parseFloat(getComputedStyle(label).lineHeight) && label.scrollWidth <= label.clientWidth;
	})()' 'The verdict of an evaluation keeps to one line on a phone'
}

# ink_is <selector> <tone> <reason>: the element draws its text in the ink of the tone.
ink_is() {
	check "(el => { const probe = document.createElement('span'); probe.style.color = 'var(--color-$2)'; document.body.append(probe); const ink = getComputedStyle(probe).color; probe.remove(); return getComputedStyle(el).color === ink; })(document.querySelector('$1'))" "$3"
}

# AC-14: the verdict of the latest evaluation with its title, its open findings above the
# purpose, what it does not cover, and the approval on its own line.
standing() {
	local commit
	commit="$(git -C "$orders_dir" rev-parse --short=7 HEAD)"
	browser set viewport 1440 900 >/dev/null
	open_page "$orders$busy"
	check "(s => s === document.querySelector('main [data-standing]') && s.querySelector('[data-verdict]').textContent === 'Changes requested' && s.querySelector('#overview-standing-latest').textContent === 'Open EVAL-002 in Review' && s.textContent.includes('On CI a busy order is counted twice') && s.textContent.includes('2 findings are open. 1 of 3 criteria does not pass.') && s.querySelector('[data-reviewed]').textContent.includes('$commit') && s.querySelector('[data-failing=\"AC-02\"] [data-token=Failed]') !== null)(document.querySelector('[data-standing=latest]'))" 'The Overview starts with the second evaluation, its title and revision, two open findings and AC-02'
	ink_is '[data-standing=latest] [data-verdict^=changes] [data-token]' amber-ink 'The verdict of the second evaluation is amber'
	ink_is '[data-standing=latest] [data-written]' ink 'The title under the verdict keeps the ink of the text'
	check '(rows => rows.length === 2 && rows[0].dataset.finding === "REV-001" && rows[1].dataset.finding === "REV-002" && rows.every(r => r.compareDocumentPosition(document.querySelector("#overview-purpose-line")) & Node.DOCUMENT_POSITION_FOLLOWING))([...document.querySelectorAll("[data-open-findings] [data-finding]")])' 'The two open findings stand above the purpose'
	check '(limits => limits.length === 2 && limits[0].textContent.includes("The empty list was not read") && limits[1].textContent.includes("Nobody counted the orders of a whole week.") && limits[1].querySelector("a").textContent === "EVAL-001")([...document.querySelectorAll("[data-limits=EVAL-002] > li")])' 'The Overview says what the verdict does not cover, with the limit that comes from the first evaluation'
	check '[...document.querySelectorAll("[data-evaluation]")].map(r => r.querySelector("[data-tone]").dataset.tone).join() === "amber,green"' 'The approval colors its own line alone'
}

# chosen <milestone> <item>: the Plan shows the milestone and the item chosen.
chosen() {
	check "document.querySelector('[data-plan-milestone=\"$1\"]').hasAttribute('data-chosen') && document.querySelector('[data-plan-item=\"$2\"]').hasAttribute('data-chosen')" "The Plan shows $1 and $2 chosen"
}

# choose <id> <scroll>: scroll the page, then make the choice of the link from the keyboard,
# because a click of the browser first brings the link to the middle of the window.
choose() {
	browser eval "scrollTo(0, $2); document.getElementById('$1').focus({ preventScroll: true }); window.framed = false; requestAnimationFrame(() => { window.framed = true; })" >/dev/null
	# The router keeps the place of an entry when it has seen the page scroll, which a frame
	# tells it: a person's scroll takes frames before a key, and the key waits for one here.
	until_true 'window.framed' "A frame passes after the scroll to $2"
	browser press Enter >/dev/null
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
	open_page "$orders/nothing/here"
	check 'location.pathname === "/" && document.querySelector("[data-notice=missing]").textContent === "No page at /nothing/here. Here are the specs of this project."' 'An address that names no page opens the list with its notice'
	open_page "$orders$busy/nowhere"
	check "location.pathname === '$busy' && document.querySelector('[data-notice=missing]').textContent === 'No view at $busy/nowhere in this spec.' && document.querySelector('#tab-overview').closest('nav').querySelectorAll('[aria-current=page]').length === 1 && document.querySelector('#tab-overview').getAttribute('aria-current') === 'page'" 'An address that names no view opens the Overview of its spec with its notice'
}

# Read and Trace share the same declarations, even when the second impact
# has no rule, task or criterion. Follow both impacts with real keyboard input.
read_impacts() {
	local lang shape id width theme address first second source response task
	for lang in en pt-BR; do
		new_project "impacts-$lang" "$lang"
		source="Source rule"
		response="No planned response"
		task="Addressed by"
		if [ "$lang" = pt-BR ]; then
			source="Regra de origem"
			response="Sem resposta prevista"
			task="Resposta prevista"
		fi
		for shape in compact full; do
			id="2026-12/12-$shape"
			impact_record "$id" "$shape" "$lang"
			expect_state "$id" requirements.md recognized
			expect_state "$id" plan.md recognized
		done
		serve address
		for shape in compact full; do
			id="2026-12/12-$shape"
			first="$(line_of "$project/specs/$id/requirements.md" '- IMP-01 (')"
			second="$(line_of "$project/specs/$id/requirements.md" '- IMP-02:')"
			for width in 360 1280; do
				browser set viewport "$width" 900 >/dev/null
				for theme in light dark; do
					printf '  %s %s %s %s\n' "$lang" "$shape" "$width" "$theme"
					browser set media "$theme" >/dev/null
					open_page "$address/specs/$id/read/requirements?line=$first"
					until_true 'document.querySelector("#read-trace-IMP-02") && document.activeElement?.dataset.requirement === "IMP-01"' 'Both impact rows draw at the selected declaration'
					check "innerWidth === $width && matchMedia('(prefers-color-scheme: $theme)').matches && document.documentElement.lang === '$lang'" 'Reading at the requested width, theme and language'
					check '(() => {
						const row = id => document.querySelector("[data-requirement=" + id + "]");
						const box = (id, sel) => row(id).querySelector(sel).getBoundingClientRect();
						const body = "[data-requirement-body]", links = "[data-requirement-links]";
						const rule = box("FR-01", body);
						return document.documentElement.scrollWidth <= innerWidth &&
							row("IMP-01").querySelector(body + " strong").innerText === "Checkout" &&
							row("IMP-01").querySelector(body + " code").innerText.endsWith("CompletesTheReservation") &&
							["IMP-01","IMP-02"].every(id => {
								const text = box(id, body), label = box(id, "[data-pill]"), list = box(id, links);
								return row(id).scrollWidth <= row(id).clientWidth + 1 &&
								  [...row(id).querySelectorAll("a," + body)].every(el => el.scrollWidth <= el.clientWidth + 1) &&
								  label.left === box("FR-01", "[data-pill]").left && text.left === rule.left &&
								  text.right === rule.right && list.right === box("FR-01", links).right &&
								  (innerWidth === 360 ? list.top >= text.bottom : text.right < list.left);
							});
					})()' 'Impact labels, long text and links align with the rules without overflow'
					browser hover '#read-IMP-01-to-FR-01' >/dev/null
					until_true "document.querySelector('[role=tooltip]:popover-open')?.innerText.includes('$source')" 'Hover names the relationship'
					browser hover '#read-source-IMP-01' >/dev/null
					browser focus '#read-source-IMP-01' >/dev/null
					impact_tab FR-01 "$source"
					impact_tab NFR-01 "$source"
					impact_tab M01.TASK01 "$task"
					impact_tab M01.TASK02 "$task"
					tab_to read-trace-IMP-01 1
					browser press Enter >/dev/null
					until_true 'document.querySelector("[data-impact-detail=IMP-01]") && document.querySelectorAll("[data-impact-task]").length === 2' 'Trace opens both responses'
					check 'document.documentElement.scrollWidth <= innerWidth && ["trace-rule-", "trace-task-M01", "trace-task-line-"].every(id => document.querySelectorAll("[data-impact-detail] a[id^=\"" + id + "\"]").length === 2) && !document.querySelector("[data-chain], [data-check]")' 'Both source and task directions are available without an acceptance chain'
					if [ "$width" = 1280 ]; then browser focus '#trace-impact-IMP-02' >/dev/null; fi
					tab_to trace-impact-source 2
					impact_source "$first" IMP-01
					browser back >/dev/null
					until_true 'document.activeElement.id === "trace-impact-source"' 'Back restores the way to the source'
					if [ "$width" = 360 ]; then
						tab_to trace-back 1 Shift+Tab
						browser press Enter >/dev/null
						until_true 'document.querySelector("#trace-impact-IMP-01")?.getClientRects().length > 0' 'Back to impacts opens the list'
						browser focus '#trace-impact-IMP-01' >/dev/null
						tab_to trace-impact-IMP-02 1
					else
						tab_to trace-impact-IMP-02 1 Shift+Tab
					fi
					browser press Enter >/dev/null
					until_true "document.querySelector('[data-impact-detail=IMP-02] [data-response-state]')?.innerText === '$response'" 'The unlinked impact reports the lack of a planned response'
					check '!document.querySelector("[data-impact-task],[id^=trace-rule-],[data-chain]") && document.documentElement.scrollWidth <= innerWidth' 'An independent impact gains no fictitious link'
					tab_to trace-impact-source 2
					impact_source "$second" IMP-02
				done
			done
		done
	done
}

impact_tab() {
	browser press Tab >/dev/null
	until_true "document.activeElement.id === 'read-IMP-01-to-$1' && document.getElementById(document.activeElement.getAttribute('aria-describedby'))?.matches(':popover-open')" 'Keyboard focus opens the target description'
	check "((hint) => hint.innerText.includes('$2') && hint.getBoundingClientRect().width > 0 && hint.getBoundingClientRect().height > 0)(document.getElementById(document.activeElement.getAttribute('aria-describedby')))" 'The relationship is visible on focus'
	focus_shown
}

impact_source() {
	browser press Enter >/dev/null
	until_true "document.activeElement.matches('[data-rendered-of=requirements] [data-requirement=$2]') && document.activeElement.dataset.line === '$1' && location.search === '?line=$1'" 'Enter opens the declaration of the impact at its line'
	check 'document.documentElement.scrollWidth <= innerWidth' 'The record fits the reading column'
	focus_shown
}

read_impact_states() {
	local id state address row
	new_project impact-states en
	for state in missing partial invalid unreadable broken-source; do
		if [ "$state" = unreadable ] && [ "$(id -u)" = 0 ]; then continue; fi
		impact_record "2026-12/13-$state" compact en "$state"
	done
	serve address
	browser set viewport 360 900 >/dev/null
	for state in missing partial invalid unreadable; do
		if [ "$state" = unreadable ] && [ "$(id -u)" = 0 ]; then continue; fi
		id="2026-12/13-$state"
		open_page "$address/specs/$id/trace?impact=IMP-01"
		until_true "document.querySelector('[data-response-state=$state]') !== null" "Trace identifies a $state plan"
		check '!document.querySelector("[data-impact-task], [data-chain]") && !document.querySelector("main").innerText.includes("No planned response")' 'An unavailable plan cannot exclude a response'
		if [ "$state" != missing ]; then
			check 'document.querySelector("[data-plan-diagnostic]")?.innerText.length > 0' 'Trace explains the unavailable plan'
		fi
		if [ "$state" = invalid ]; then
			row="$(line_of "$project/specs/$id/plan.md" '- M01.TASK01')"
			browser click '[data-plan-diagnostic] a' >/dev/null
			until_true "document.activeElement.dataset.line === '$row' && document.activeElement.innerText.includes('IMP-09')" 'The diagnostic opens the original unresolved task'
			check '!document.querySelector("[data-requirement]")' 'The invalid task has no invented link'
		fi
	done
	id=2026-12/13-broken-source
	row="$(line_of "$project/specs/$id/requirements.md" '- IMP-01')"
	open_page "$address/specs/$id/read/requirements"
	check "document.querySelector('[data-notice=trace-unavailable]') && document.querySelector('[data-locked][data-view=trace]') && !document.querySelector('[data-requirement]') && document.querySelector('[data-diagnostic=\"$row\"]').innerText.includes('FR-99')" 'Read explains the unavailable trace and leaves a broken reference inert'
	browser click '#read-diagnostic-0' >/dev/null
	browser click '#read-source' >/dev/null
	until_true "document.activeElement.dataset.line === '$row' && document.activeElement.innerText.includes('FR-99')" 'Source retains the broken link at its original line'
}

read_scope() {
	local address width theme id=2026-12/14-reserve-seat
	new_project scope en
	scope_record "$id"
	expect_state "$id" requirements.md recognized
	serve address
	open_page "$address/specs/$id/read/requirements"
	until_true 'document.querySelectorAll("[data-response]").length === 3' 'All three responses belong to the first risk'
	check '!document.querySelector("[data-response] img, [data-requirement=RISK-02] [data-response]")' 'No image loads and no response leaks to the other risk'
	for width in 1280 360; do
		browser set viewport "$width" 900 >/dev/null
		for theme in dark light; do
			browser set media "$theme" >/dev/null
			check '(() => {
				const rows = [...document.querySelectorAll("[data-response]")];
				const ids = row => [...row.querySelectorAll("a")].map(a => a.innerText).join(",");
				const box = el => el.getBoundingClientRect();
				const first = rows[0], [a,b] = first.querySelectorAll("a");
				const label = id => box(document.querySelector("[data-requirement=" + id + "] [data-pill]"));
				return ids(first) === "FR-01,NFR-01" && !ids(rows[1]) && ids(rows[2]) === "AC-01,AC-02" &&
					document.documentElement.scrollWidth <= innerWidth && rows.every(r => r.scrollWidth <= r.clientWidth + 1) &&
					(innerWidth === 360 || (label("G-01").left === label("FR-01").left &&
						label("RISK-01").height === label("FR-01").height && box(a).top === box(b).top && box(a).right <= box(b).left &&
						box(first.querySelector("div")).right <= box(a).left));
			})()' "Scope and response targets fit at $width under $theme"
		done
	done
	browser click '#read-G-01-to-FR-01' >/dev/null
	until_true 'document.activeElement.dataset.requirement === "FR-01"' 'The goal opens its rule'
	browser click '#read-FR-01-to-RISK-01' >/dev/null
	until_true 'document.activeElement.dataset.requirement === "RISK-01"' 'The rule leads back to the risk'
	browser press Tab >/dev/null
	check 'document.activeElement.id === "read-source-RISK-01"' 'The first link opens the source'
	browser press Tab >/dev/null
	until_true 'document.querySelector("[role=tooltip]:popover-open")?.textContent.includes("Mitigated by Check the deadline")' 'The focused response explains its link'
	browser press Enter >/dev/null
	until_true 'document.activeElement.dataset.requirement === "FR-01"' 'Keyboard navigation follows the mitigation'
	browser back >/dev/null
	until_true 'document.activeElement.matches("[data-response] a") && document.activeElement.innerText === "FR-01" && document.activeElement.getBoundingClientRect().top > 0' 'Back restores the visible response link'
	browser click '[data-response=Check] a[href][id$="-AC-02"]' >/dev/null
	until_true 'document.querySelector("dialog[open]")?.innerText.includes("Check both clients")' 'A check previews the selected criterion'
	browser press Escape >/dev/null
	browser click '#read-source-RISK-01' >/dev/null
	until_true 'document.activeElement.matches("[data-source-of] [data-chosen]") && document.activeElement.textContent.includes("RISK-01:")' 'The risk opens at its original line'
}

# A research reads as one page: the question, what limits the answer, and each point with its
# word, its sources and the item that answers it. The point that waits is the only amber one.
read_research() {
	local address width theme id=2026-12/14-reserve-seat
	new_project research pt-BR
	scope_record "$id"
	research_record "$id"
	expect_state "$id" research.md recognized
	serve address
	open_page "$address/specs/$id"
	browser click '#overview-remaining-points' >/dev/null
	until_true 'document.activeElement.dataset.requirement === "REC-02"' 'The overview leads to the first point that waits for an answer'
	for width in 1920 1024 360; do
		browser set viewport "$width" 900 >/dev/null
		for theme in dark light; do
			browser set media "$theme" >/dev/null
			check '(() => {
				const box = el => el.getBoundingClientRect();
				const rows = [...document.querySelectorAll("[data-requirement]")];
				const wide = innerWidth === 1920;
				return rows.length === 5 && document.documentElement.scrollWidth <= innerWidth && rows.every(row => {
					const [label, body, links] = row.children;
					return row.scrollWidth <= row.clientWidth + 1 && label.scrollWidth <= label.clientWidth + 1 &&
						(wide ? box(label).right < box(body).left && (!links.children.length || box(body).right <= box(links).left) : box(label).bottom <= box(body).top + 1);
				}) && document.querySelectorAll("[data-limits] li").length === 2 &&
					document.querySelector("[data-point=Open]").textContent === "Em aberto" &&
					[...document.querySelectorAll("[data-waits]")].map(e => e.closest("[data-requirement]").dataset.requirement).join() === "REC-02,REC-03";
			})()' "Every point and every source fits its row at $width under $theme"
		done
	done
	browser set viewport 1366 768 >/dev/null
	browser click '#read-REC-01-to-FR-01' >/dev/null
	until_true 'location.pathname.endsWith("/read/requirements") && document.activeElement.dataset.requirement === "FR-01"' 'A point leads to the rule that answers it'
	browser click '[data-requirement=FR-01] [data-record-link] a' >/dev/null
	until_true 'location.pathname.endsWith("/read/research") && document.activeElement.dataset.requirement === "REC-01"' 'The rule leads back to the point'
	browser click '#read-REC-01-to-REF-01' >/dev/null
	until_true 'document.activeElement.dataset.requirement === "REF-01"' 'A point leads to its source'
}

read_scope_tables() {
	local address width theme id=2026-12/14-seat-limits
	new_project scope-tables en
	scope_tables "$id"
	expect_state "$id" requirements.md recognized
	serve address
	open_page "$address/specs/$id/read/requirements"
	until_true 'document.querySelectorAll("[data-response] a").length === 4' 'Both tables retain both targets'
	check '[...document.querySelectorAll(".record thead th:first-child")].map(th => th.innerText).join(";") ===
		"Keep seats available;Check the deadline;A late request;Check the deadline;Compare both callers"' 'A table shows its text without a second label'
	check 'document.querySelector("#read-G-01-to-scopeSupportedBy-list-count").textContent === "55 items"' 'A goal with many rules says how many and folds them'
	browser click '#read-G-01-to-scopeSupportedBy-list-count' >/dev/null
	browser click '#read-G-01-to-FR-01' >/dev/null
	until_true 'document.activeElement.dataset.requirement === "FR-01" && !document.querySelector(".relation-list:popover-open")' 'Goal to rule follows table declarations and closes the list'
	browser click '#read-FR-01-to-RISK-01' >/dev/null
	until_true 'document.activeElement.dataset.requirement === "RISK-01"' 'The reverse link targets the risk table'
	browser click '[data-response=Check] a[id$="-AC-02"]' >/dev/null
	until_true 'document.querySelector("dialog[open]")?.innerText.includes("Check both clients")' 'A table check opens the second criterion'
	browser press Escape >/dev/null
	for width in 1280 360; do
		browser set viewport "$width" "$((width == 360 ? 640 : 900))" >/dev/null
		for theme in dark light; do
			browser set media "$theme" >/dev/null
			browser focus '#read-source-RISK-01' >/dev/null
			browser press Tab >/dev/null
			browser press Tab >/dev/null
			until_true '(() => {
				const link = document.activeElement, hint = document.querySelector("[role=tooltip]:popover-open");
				if (!link.matches("[data-response] a[id$=NFR-01]") || !hint) return false;
				const r = link.getBoundingClientRect(), p = hint.getBoundingClientRect();
				return hint.textContent.includes("Never extend a reservation except on weekends.") &&
					!hint.textContent.includes("separate paragraph") && !hint.scrollTop &&
					p.top >= 0 && p.bottom <= innerHeight && p.height >= 44 &&
					hint.contains(document.elementFromPoint(p.left + p.width / 2, p.top + p.height / 2)) &&
					(p.right <= r.left || p.bottom <= r.top || p.top >= r.bottom) &&
					link.contains(document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)) &&
					document.documentElement.scrollWidth <= innerWidth;
			})()' "Full rule, clear of the focused link at $width under $theme"
			if [[ $width == 360 ]]; then
				browser press PageDown >/dev/null
				until_true 'document.querySelector("[role=tooltip]:popover-open")?.scrollTop > 0' 'Read the rest of a long hint from the keyboard'
				browser press PageUp >/dev/null
				until_true 'document.querySelector("[role=tooltip]:popover-open")?.scrollTop === 0' 'Read the relation again'
			fi
			browser press Escape >/dev/null
			until_true '!document.querySelector("[role=tooltip]:popover-open") && document.activeElement.matches("[data-response] a[id$=NFR-01]")' 'Dismiss the hint without losing focus'
		done
	done
	browser press Enter >/dev/null
	until_true 'document.activeElement.dataset.requirement === "NFR-01"' 'Follow the second mitigation target'
	# On a phone the list of a folded group keeps to the screen and scrolls inside itself.
	browser set viewport 360 800 >/dev/null
	check '(() => {
		const long = document.querySelector("[data-requirement^=FR-000]");
		const target = long.querySelector(".declaration-links a").getBoundingClientRect();
		return target.width > 0 && target.height <= 48 && target.right <= innerWidth;
	})()' 'A long declaration ID leaves room to read the linked goal'
	browser click '#read-G-01-to-scopeSupportedBy-list-count' >/dev/null
	until_true '((r) => r.top >= 0 && r.bottom <= innerHeight && r.left >= 0 && r.right <= innerWidth)(document.querySelector(".relation-list:popover-open").getBoundingClientRect())' 'The list of a folded group stands whole on a phone'
	browser focus '#read-G-01-to-FR-27' >/dev/null
	browser press Tab >/dev/null
	until_true '(() => {
		const link = document.activeElement, list = document.querySelector(".relation-list:popover-open");
		if (link.id !== "read-G-01-to-FR-28" || !list) return false;
		const r = link.getBoundingClientRect(), p = list.getBoundingClientRect();
		return r.top >= p.top && r.bottom <= p.bottom && r.height >= 44 && link.textContent.includes("Verify the reservation") &&
			link.contains(document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2));
	})()' 'A long list keeps the focused rule and its text in view'
	browser press Escape >/dev/null
	until_true '!document.querySelector(".relation-list:popover-open") && document.activeElement.id === "read-G-01-to-scopeSupportedBy-list-count"' 'Escape closes the list and returns to its count'
}

read_choices() {
	local width theme
	open_page "$orders/specs/2026-12/14-rotate-keys/read/requirements"
	until_true 'document.querySelectorAll("[data-choice]").length === 3' 'Read shows the inspected choices'
	check 'document.querySelector("[data-outstanding]").textContent.includes("Both clients") && !document.querySelector("[data-choice] img")' 'The deferral stays visible and the image of the second decision stays inert'
	browser click '[data-outstanding] summary' >/dev/null
	until_true 'document.querySelector("[data-outstanding]").open' 'The list of outstanding questions opens'
	check '["#read-outstanding-Q-01", "[data-choice=Q-01] header", "[data-choice=DEC-01] [data-choice-field]"].every(s => document.querySelector(s).textContent.replace(/\s+/g, " ").includes("Both clients accept the new key and approve sha256:"))' 'Both lines of the condition reach the decision, question and attention panel'
	for width in 1309 360; do
		browser set viewport "$width" 850 >/dev/null
		for theme in dark light system; do
			browser click 'button[popovertarget="theme-menu"]' >/dev/null
			until_true 'document.querySelector("#theme-menu").matches(":popover-open")' 'The theme picker opens'
			browser click "#theme-menu label:has(input[value=$theme])" >/dev/null
			check "document.querySelector('#theme-menu input:checked').value === '$theme'" "Selected $theme in Read"
			browser press Escape >/dev/null
			check '((p) => p.open && [...p.querySelectorAll("a, a *")].every(child => { const box = child.getBoundingClientRect(); return box.left >= p.getBoundingClientRect().left && box.right <= p.getBoundingClientRect().right && child.scrollWidth <= child.clientWidth + 1; }))(document.querySelector("[data-outstanding]"))' "The full revision fits inside the attention panel at $width under $theme"
			check '(() => {
				const ink = node => getComputedStyle(node).color;
				const codes = document.querySelectorAll("[data-rendered-of] [data-pill=md] code");
				const colors = new Map([...codes].map(code => [code.textContent, ink(code)]));
				const links = [...document.querySelectorAll(".declaration-links a[aria-describedby] code")];
				return new Set(colors.values()).size === 2 &&
					["FR-01", "NFR-01", "AC-01", "Q-01", "DEC-01", "DEC-02"].every(id => links.some(link => link.textContent === id)) &&
					links.every(link => ink(link) === colors.get(link.textContent));
			})()' "Every reference matches its destination ID at $width under $theme"
			check 'document.documentElement.scrollWidth <= innerWidth && [...document.querySelectorAll("[data-choice] a")].every(a => a.getBoundingClientRect().right <= innerWidth) && document.querySelector("[data-choice=DEC-02]").textContent.includes("2026-12-15")' "Choice links and dates fit at $width under $theme"
		done
	done
	browser click "#read-Q-01-to-DEC-01" >/dev/null
	until_true 'document.querySelector("[data-choice=DEC-01][data-chosen]") && document.activeElement.dataset.choice === "DEC-01"' 'The deferral receives focus'
	browser click "#read-DEC-01-to-FR-01" >/dev/null
	until_true 'document.querySelector("[data-requirement=FR-01][data-chosen]") !== null' 'A decision leads to its requirement'
	browser click "#read-FR-01-to-DEC-02" >/dev/null
	until_true 'document.querySelector("[data-choice=DEC-02][data-chosen]") !== null' 'The second decision is reachable from its rule'
	browser click "#read-source-DEC-02" >/dev/null
	until_true 'document.querySelector("[data-source-of] [data-chosen]")?.textContent.includes("#### DEC-02")' 'Source opens on the exact decision'
}

read_choice_history() {
	local address width visible decision
	new_project history pt-BR
	delegated_rotation
	decision="$(line_of "$project/specs/2026-12/14-rotate-keys/plan.md" '#### DEC-03')"
	expect_state 2026-12/14-rotate-keys plan.md recognized
	serve address
	visible='((b) => b.top >= Math.max(0, document.querySelector("[data-record-head]").getBoundingClientRect().bottom) && b.bottom <= innerHeight && document.activeElement.contains(document.elementFromPoint(b.x+b.width/2, b.y+b.height/2)))(document.activeElement.getBoundingClientRect())'
	for width in 1309 360; do
		browser set viewport "$width" 720 >/dev/null
		open_page "$address/specs/2026-12/14-rotate-keys/read/requirements"
		until_true 'document.querySelectorAll("[data-outstanding] a").length === 4' 'Read lists four choices'
		check '["Plan","Plano","Plano"].every((name,i) => document.querySelector("[data-choice=Q-0"+(i+2)+"] header b").textContent === name)' 'Only a reserved delegation is translated'
		browser click '[data-outstanding] summary' >/dev/null
		browser focus '#read-outstanding-Q-04' >/dev/null
		browser press Enter >/dev/null
		until_true 'document.activeElement.dataset.choice === "Q-04"' 'Enter moves to the deferred question'
		browser press Tab >/dev/null
		check 'document.activeElement.id === "read-source-Q-04" && document.activeElement.innerText === "Q-04"' 'The identifier opens the source'
		browser press Enter >/dev/null
		until_true "document.activeElement.matches('[data-source-of] [data-chosen]') && document.activeElement.textContent.includes('#### Q-04') && $visible" 'The declaration line receives focus'
		browser back >/dev/null
		until_true "document.activeElement.id === 'read-source-Q-04' && $visible" 'Back returns to the question ID'
		check "document.querySelector('[data-choice=Q-04] .declaration-links').innerText.replace(/\\s+/g, ' ').trim() === 'Em vigor DEC-03 plan.md L$decision'" 'Only the relation, the related ID and its place are visible beside the question'
		check '(() => {
			const link = document.getElementById("read-Q-04-to-DEC-03");
			const hint = document.getElementById(link.getAttribute("aria-describedby"));
			link.dispatchEvent(new PointerEvent("pointerover", {pointerType: "touch", bubbles: true}));
			const shown = hint.matches(":popover-open") && hint.innerText.includes("Em vigor") && hint.innerText.includes("Wait for the first pilot");
			link.dispatchEvent(new PointerEvent("pointercancel", {pointerType: "touch", bubbles: true}));
			return shown && !hint.matches(":popover-open");
		})()' 'A touch previews the relation and title before activation, and a cancelled gesture closes it'
		browser press Tab >/dev/null
		until_true 'document.activeElement.id === "read-Q-04-to-DEC-03" && document.querySelector("#read-Q-04-to-DEC-03-title:popover-open")?.innerText.includes("Em vigor")' 'Tab identifies the effective decision in the hint'
		browser press Enter >/dev/null
		until_true 'location.pathname.endsWith("/read/plan") && document.activeElement.dataset.choice === "DEC-03"' 'The delegated decision opens in the plan'
		browser back >/dev/null
		until_true "document.activeElement.id === 'read-Q-04-to-DEC-03' && document.querySelector('[data-outstanding]').open && $visible" 'Back keeps the outgoing decision link visible'
		browser focus '#read-outstanding-Q-04' >/dev/null
		browser press Enter >/dev/null
		until_true 'document.activeElement.dataset.choice === "Q-04" && document.activeElement.getBoundingClientRect().top < innerHeight' 'Activating the current question again brings it back into view'
		browser back >/dev/null
		until_true "document.activeElement.id === 'read-outstanding-Q-04' && $visible" 'The second Back reaches the link in the expanded list'
		browser focus '#read-DEC-02-to-AC-01' >/dev/null
		browser press Enter >/dev/null
		until_true 'document.activeElement.dataset.criterion === "AC-01"' 'The criterion receives focus from the decision'
		browser press Tab >/dev/null
		check 'document.activeElement.id === "read-fold-AC-01"' 'Tab continues inside the selected criterion'
		browser press Tab >/dev/null
		check 'document.activeElement.id === "requirement-AC-01-FR-01"' 'The next Tab reaches its requirements'
		browser focus '#read-trace-AC-01' >/dev/null
		browser press Enter >/dev/null
		until_true 'location.pathname.endsWith("/trace") && location.search.includes("AC-01")' 'The criterion leads to Trace'
		browser back >/dev/null
		until_true "document.activeElement.id === 'read-trace-AC-01' && $visible" 'Back returns to the trace link'
		browser back >/dev/null
		until_true "document.activeElement.id === 'read-DEC-02-to-AC-01' && $visible" 'Back reaches the initiating decision'
	done
}

read_examples() {
	local draft id=2026-12/18-check-the-deadline file
	new_project deadline en
	padded_examples "$id"
	serve draft
	open_page "$draft/specs/$id/read/requirements"
	check '(() => {
		const rows = document.querySelectorAll("[data-criterion=AC-01] [data-examples] tbody tr");
		return [...rows].map(r => [...r.querySelectorAll("td")].map(x => x.textContent).join("=")).join(",") ===
			"11:59=accepted,12:00=rejected,12:01=rejected";
	})()' 'Read shows each row of the examples'
	browser click '#read-FR-01-to-AC-01' >/dev/null
	until_true 'document.querySelector("dialog[open] [data-acceptance=AC-01] [data-examples] tr:nth-child(2) td:last-child")?.textContent === "rejected"' 'The requirement opens the examples'
	browser press Escape >/dev/null
	open_page "$draft/specs/$id/read/requirements?source=true"
	file="$(json_of "$project/specs/$id/requirements.md")"
	check "document.querySelector('[data-source-of=requirements]').textContent === $file" 'Source is the file, with the padding that its author gave the table'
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
	open_page "$orders/specs/2026-12/13-hold-seats/read/plan?source=true"
	target="$(browser eval 'document.querySelector("#read-diagnostic-0").dataset.diagnostic' | tr -d '"')"
	browser click '#read-diagnostic-0' >/dev/null
	until_true "new URLSearchParams(location.search).get('line') === '$target' && (l => l?.dataset.line === '$target' && l.getBoundingClientRect().top >= 0 && l.getBoundingClientRect().bottom <= innerHeight)(document.querySelector('[data-source-of=plan] [data-chosen]'))" "The diagnostic leads to line $target, on the screen"
	open_page "$orders$busy/read/research"
	check 'document.querySelector("[data-absent]").textContent === "research.md does not exist in this spec."' 'Read says that research.md is absent'
}

# The active entry follows the text, including nested headings, without
# changing the address, losing focus or scrolling the records out of view.
record_links() {
	local line size
	line="$(line_of "$orders_dir$busy/review.md" '### EVAL-002')"
	for size in "360 800" "1366 768"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		open_page "$orders$busy/read/review"
		until_true '(pills => pills.length > 0 && pills.every(p => Math.abs(p.getBoundingClientRect().height - 20) < 0.5))([...document.querySelectorAll("[data-rendered-of] .relation-link [data-pill]")].filter(p => p.checkVisibility()))' "Every ID that leads to another line keeps the height of its pill at $size"
	done
	browser click '#read-history-to-EVAL-002' >/dev/null
	until_true "location.search === '?line=$line' && document.activeElement.matches('[data-evaluation=EVAL-002][data-chosen]') && document.activeElement.dataset.line === '$line'" 'The history of the review leads to the evaluation itself'
	line="$(line_of "$orders_dir$busy/plan.md" '- M01.VAL01 ')"
	open_page "$orders$busy/read/execution"
	browser click '#read-item-M01\.VAL01' >/dev/null
	until_true "location.pathname === '$busy/read/plan' && location.search === '?line=$line' && !!document.querySelector('[data-rendered-of=plan] [data-chosen]')" 'The execution checklist leads to the plan declaration'
}

reading_sections() {
	local file="$long_dir/plan.md" first section sub last attempt top
	first="$(line_of "$file" '## 1.')"
	section="$(line_of "$file" '## 2.')"
	sub="$(line_of "$file" '### M01:')"
	last="$(line_of "$file" '### Local')"
	browser set viewport 1280 640 >/dev/null
	open_page "$orders$long/read/plan"
	# The search opens in the head of the panel, so the list below it stays in place.
	top='document.querySelector("[data-outline=desk]").getBoundingClientRect().top'
	attempt="$(browser eval "$top")"
	browser click '#read-find-open' >/dev/null
	check "document.activeElement.id === 'read-find-desk' && $top === $attempt" 'The search takes the head of the sections and moves nothing'
	browser press Escape >/dev/null
	check "document.activeElement.id === 'read-find-open' && $top === $attempt" 'Escape gives the head back'
	check '(() => {
		const middle = box => (box.top + box.bottom) / 2;
		const apart = (a, b) => Math.abs(middle(a.getBoundingClientRect()) - middle(b.getBoundingClientRect()));
		const rows = [...document.querySelectorAll("[data-outline=desk] a")];
		const icons = [...document.querySelectorAll("svg[data-icon]")].filter(icon => icon.checkVisibility());
		return rows.length > 0 && icons.length > 0 && rows.every(row => apart(row, row.querySelector("[data-written]")) < 1) &&
			apart(document.querySelector("#read-find-open svg"), document.querySelector("#read-find-open + span")) < 1 &&
			icons.every(icon => { const drawn = icon.getBBox(); return Math.abs(drawn.y + drawn.height / 2 - 12) < 0.5; });
	})()' 'Sections, their total and every icon sit at the middle of their row'
	check '(() => {
		const middle = element => (box => (box.top + box.bottom) / 2)(element.getBoundingClientRect());
		const [name, role] = document.querySelector("[data-parts] > div").children;
		const head = document.querySelector("[data-milestone=M01]");
		const title = document.createRange();
		title.selectNodeContents(head.querySelector("h3").firstChild);
		const line = title.getClientRects()[0];
		return role.getBoundingClientRect().left > name.getBoundingClientRect().left && role.getBoundingClientRect().top === name.getBoundingClientRect().top &&
			[head.querySelector("[data-pill]"), head.querySelector("#read-plan-M01")].every(part => Math.abs(middle(part) - (line.top + line.bottom) / 2) < 2) &&
			head.querySelector("p").textContent.trim() === "A table for each party of the evening, in the order the host reads.";
	})()' 'Each part stands beside its role, and a milestone shows its ID, title and link on one line'
	until_true "document.querySelector('#outline-desk-${first}[data-chosen]') !== null" 'The outline starts at the first section'
	browser click "#outline-desk-$section" >/dev/null
	until_true "document.querySelector('h2[data-chosen][data-reading]')?.dataset.line === '$section'" 'The clicked heading is current'
	check '(() => {
		const selected = getComputedStyle(document.querySelector("h2[data-reading]"));
		const other = getComputedStyle(document.querySelector(".record h2:not([data-reading])"));
		return selected.color !== other.color && selected.backgroundColor === other.backgroundColor &&
			selected.boxShadow === "none" && selected.borderBottomColor === other.borderBottomColor;
	})()' 'Only the text of the current heading changes color'
	browser eval "document.querySelector('h3[data-line=\"$sub\"]').scrollIntoView({block: 'start'})" >/dev/null
	until_true "document.querySelector('h3[data-reading]')?.dataset.line === '$sub' && document.querySelector('#outline-desk-${sub}[aria-current=location]') !== null" 'Scrolling highlights a subsection'
	browser eval 'scrollTo(0, document.documentElement.scrollHeight)' >/dev/null
	until_true "document.querySelector('#outline-desk-${last}[data-chosen]') !== null" 'The final heading is reachable at the bottom'
	check "location.search === '?line=$section' && document.activeElement.id === 'outline-desk-$section' && document.querySelectorAll('[data-outline=desk] [aria-current]').length === 1" 'Only the current section is active and scrolling keeps the link and focus'
	check '(() => {
		const list = document.querySelector("[data-outline=desk]");
		const frame = list.getBoundingClientRect();
		const item = list.querySelector("[data-chosen]").getBoundingClientRect();
		return list.scrollTop > 0 && item.top >= frame.top && item.bottom <= frame.bottom + 1 &&
			document.querySelector("#read-record-requirements").getBoundingClientRect().top > 0 &&
			(column => column.scrollHeight === column.clientHeight)(list.closest(".pinned"));
	})()' 'Only the sections list scrolls to show the current entry'
	browser set viewport 1280 480 >/dev/null
	until_true '(() => {
		const list = document.querySelector("[data-outline=desk]");
		const column = list.closest(".pinned");
		const frame = column.getBoundingClientRect();
		const item = list.querySelector("[data-chosen]").getBoundingClientRect();
		return list.scrollHeight === list.clientHeight && column.scrollTop > 0 && item.top >= frame.top && item.bottom <= frame.bottom + 1;
	})()' 'In a short window the column scrolls in place of the list'
	browser set viewport 1280 640 >/dev/null
	browser eval 'scrollTo(0, 0)' >/dev/null
	until_true "document.querySelector('#outline-desk-${first}[data-chosen]') !== null" 'The outline follows the reader back to the top'
	browser click "#outline-desk-$section" >/dev/null
	until_true "document.querySelector('h2[data-reading]')?.dataset.line === '$section' && scrollY > 0" 'A second click on the same address goes back to the heading'
	browser click '#read-source' >/dev/null
	until_true "document.querySelector('[data-source-of] [data-chosen]')?.dataset.line === '$section'" 'Source opens on the linked line'
	browser eval "document.querySelector('[data-source-of] [data-line=\"$sub\"]').scrollIntoView({block: 'start'})" >/dev/null
	until_true "document.querySelector('#outline-desk-${sub}[data-chosen]') !== null" 'The outline tracks the source too'

	browser set viewport 360 720 >/dev/null
	open_page "$orders$long/read/plan"
	check '(() => {
		const head = document.querySelector("[data-milestone=M01]");
		const boxes = ["[data-pill]", "#read-plan-M01", "h3"].map(part => head.querySelector(part).getBoundingClientRect());
		const [pill, link, title] = boxes;
		return Math.abs(pill.top + pill.bottom - link.top - link.bottom) < 2 && title.top >= pill.bottom && title.left === pill.left &&
			document.documentElement.scrollWidth === innerWidth;
	})()' 'On a phone the title of a milestone takes a line of its own'
	browser click 'details:has([data-outline=phone]) summary' >/dev/null
	for attempt in 1 2; do
		browser focus "#outline-phone-$section" >/dev/null
		browser press Enter >/dev/null
		until_true "document.activeElement.matches('h2[data-chosen]') && document.activeElement.dataset.line === '$section' && document.activeElement.getBoundingClientRect().top < innerHeight" "The phone outline moves focus to the section on visit $attempt"
	done
	browser back >/dev/null
	until_true "document.activeElement.id === 'outline-phone-$section'" 'Back returns to the phone outline link'
}

# Read restores a link after diagrams above it settle. The gap before the
# next criterion belongs to that criterion when switching to Source.
criterion_navigation() {
	local project address file line size
	new_project navigation en
	long_evening navigation
	file="$project$long/requirements.md"
	expect_state "${long#/specs/}" execution.md recognized
	line="$(line_of "$file" '- AC-04 ')"
	serve address
	for size in "1366 768" "360 640"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		open_page "$address$long/read/requirements"
		until_true 'document.querySelector("[data-diagram] img")?.naturalWidth > 0' 'The diagram above the criteria is ready'
		check "document.querySelector('[data-acceptance=AC-04] a')?.pathname === '$long/read/plan'" 'A constraint retains its internal record link'
		browser eval 'const link = document.getElementById("read-trace-AC-04"); link.scrollIntoView({block:"center"}); link.focus({preventScroll:true})' >/dev/null
		browser press Enter >/dev/null
		until_true 'document.querySelector("[data-chain=AC-04]") !== null' 'Trace shows the chosen criterion'
		browser back >/dev/null
		until_true 'document.querySelector("[data-diagram] img")?.naturalWidth > 0 && document.activeElement.id === "read-trace-AC-04" && ((box) => box.top >= Math.max(0, document.querySelector("[data-record-head]").getBoundingClientRect().bottom) && box.bottom <= innerHeight)(document.activeElement.getBoundingClientRect())' 'Back keeps the focused trace link in view after Mermaid draws'
	done
	browser set viewport 1366 768 >/dev/null
	open_page "$address$long/read/requirements"
	until_true 'document.querySelector("[data-diagram] img")?.naturalWidth > 0' 'The diagram is visible'
	browser eval 'document.querySelector("li[data-criterion=AC-04]").scrollIntoView({block:"start"})' >/dev/null
	browser eval 'scrollBy(0, document.querySelector("li[data-criterion=AC-04]").getBoundingClientRect().top - document.querySelector("[data-record-head]").getBoundingClientRect().bottom - 8)' >/dev/null
	browser click '#read-source' >/dev/null
	until_true "((r, edge) => r && r.top >= edge && r.top < edge + 32)(document.querySelector('[data-source-of] [data-line=\"$line\"]')?.getBoundingClientRect(), document.querySelector('[data-record-head]').getBoundingClientRect().bottom)" 'Switching in the gap keeps the next criterion at the reading edge'
}

# A criterion can be inspected without leaving the requirement. Following
# either declaration moves to its line, and Back restores the original link.
requirement_navigation() {
	local size line
	line="$(line_of "$long_dir/requirements.md" '- FR-01:')"
	for size in "1366 768" "360 640"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		open_page "$orders$long/read/requirements?line=$line"
		check '(() => {
			const row = document.querySelector("[data-requirement=FR-01]");
			const body = row.querySelector("[data-requirement-body]").getBoundingClientRect();
			const links = [...row.querySelectorAll("a[aria-haspopup=dialog]")].map(link => link.getBoundingClientRect());
			return links.length === 4 && document.documentElement.scrollWidth === innerWidth &&
				links.every(link => link.width > 0 && link.height > 0 && link.left >= 0 && link.right <= innerWidth &&
					(innerWidth > 760 ? link.left > body.right : link.top >= body.bottom));
		})()' 'All four criterion links are visible, beside the requirement on desktop and under it on a phone'
		check 'document.querySelector("#read-NFR-01-to-coveredByCriterion-list-count").textContent === "6 items"' 'A requirement with more criteria says how many and folds them'
		browser click '#read-NFR-01-to-coveredByCriterion-list-count' >/dev/null
		check '(list => list.querySelectorAll("a").length === 6 && list.querySelector("a:last-of-type").getClientRects().length > 0 && list.textContent.includes("Close the evening") && (r => r.top >= 0 && r.bottom <= innerHeight && r.left >= 0 && r.right <= innerWidth)(list.getBoundingClientRect()))(document.querySelector(".relation-list:popover-open"))' 'The count opens the six criteria with their titles'
		browser click '#read-NFR-01-to-AC-06' >/dev/null
		until_true 'document.activeElement.dataset.criterion === "AC-06"' 'A row of the list moves to its criterion'
		browser back >/dev/null
		until_true 'document.activeElement.id === "read-NFR-01-to-AC-06" || document.activeElement.id === "read-NFR-01-to-coveredByCriterion-list-count"' 'Back returns to the folded criteria'
		browser press Escape >/dev/null
		browser hover '#read-FR-01-to-AC-02' >/dev/null
		check 'document.querySelector("[role=tooltip]:popover-open")?.textContent === "Covered by Keep every seated party in place"' 'Hover shows the criterion title'
		browser hover '#read-FR-01-to-AC-04' >/dev/null
		check '(() => {
			const hints = document.querySelectorAll("[role=tooltip]:popover-open");
			const box = hints[0]?.getBoundingClientRect();
			const links = document.querySelectorAll("[data-requirement=FR-01] a[aria-haspopup=dialog]");
			return hints.length === 1 && hints[0].textContent === "Covered by Answer within one second" &&
				box.left >= 0 && box.top >= 0 && box.right <= innerWidth && box.bottom <= innerHeight &&
				[...links].every(link => {
					const rect = link.getBoundingClientRect();
					return box.right <= rect.left || box.bottom <= rect.top || box.top >= rect.bottom;
				});
		})()' 'Moving to another AC replaces the title without covering any of the links'
		browser hover '[data-requirement=FR-01] [data-pill]' >/dev/null
		check '!document.querySelector("[role=tooltip]:popover-open")' 'Leaving the link hides the title'
		browser focus '#read-FR-01-to-AC-03' >/dev/null
		browser press Tab >/dev/null
		check 'document.querySelector("[role=tooltip]:popover-open")?.textContent === "Covered by Answer within one second"' 'Keyboard focus shows the same title'
		browser press Escape >/dev/null
		check 'document.activeElement.id === "read-FR-01-to-AC-04" && !document.querySelector("[role=tooltip]:popover-open")' 'Escape dismisses the title without moving focus'
		browser press Enter >/dev/null
		until_true 'document.querySelector("dialog[open] [data-acceptance=AC-04] [data-examples]") !== null' 'The linked outline opens in a dialog'
		check "location.search === '?line=$line' && document.querySelector('dialog[open]').scrollWidth <= document.querySelector('dialog[open]').clientWidth" 'The dialog fits the screen and keeps the requirement address'
		check '(() => {
			const dialog = document.querySelector("dialog[open]");
			const box = selector => dialog.querySelector(selector).getBoundingClientRect();
			const title = box("strong[data-written]");
			const examples = box("[data-examples]");
			const id = box("[data-pill]");
			return Math.abs(title.left - examples.left) < 1 && Math.abs(title.right - examples.right) < 1 &&
				(innerWidth > 760 ? id.right < title.left : id.bottom <= title.top);
		})()' 'The preview aligns its title and examples beside or below the ID'
		browser hover '#preview-requirement-AC-04-NFR-01' >/dev/null
		check '(() => {
			const hint = document.querySelector("dialog[open] [role=tooltip]:popover-open");
			const box = hint?.getBoundingClientRect();
			return hint?.textContent === "Covers · Non-functional requirement Answer the host in under one second with forty parties on the list." &&
				box.left >= 0 && box.top >= 0 && box.right <= innerWidth && box.bottom <= innerHeight;
		})()' 'The preview names and describes the non-functional requirement inside the dialog'
		browser hover 'dialog[open] [data-pill]' >/dev/null
		browser press Escape >/dev/null
		until_true 'document.activeElement.id === "read-FR-01-to-AC-04" && !document.querySelector("dialog[open]")' 'Escape returns to the exact criterion link'
		browser press Enter >/dev/null
		browser click 'dialog[open] > div:first-child a' >/dev/null
		until_true 'document.activeElement.dataset.criterion === "AC-04" && document.activeElement.querySelector("[data-chosen]") !== null' 'Read in context moves to the criterion'
		until_true 'document.activeElement.querySelector("[data-pill]").getBoundingClientRect().top >= Math.max(0, document.querySelector("[data-record-head]").getBoundingClientRect().bottom)' 'Read in context keeps the criterion ID above the title in view'
		browser hover '#requirement-AC-04-FR-01' >/dev/null
		check 'document.querySelector("[role=tooltip]:popover-open")?.textContent.startsWith("Covers · Functional requirement Assign each party")' 'The criterion names and describes its functional requirement'
		browser click '#requirement-AC-04-NFR-01' >/dev/null
		until_true 'document.activeElement.matches("[data-requirement=NFR-01][data-chosen]")' 'The criterion links to its non-functional requirement'
		browser back >/dev/null
		until_true 'document.activeElement.id === "requirement-AC-04-NFR-01"' 'Back restores focus on the requirement link'
		browser back >/dev/null
		until_true 'document.activeElement.id === "read-FR-01-to-AC-04"' 'Back restores the exact criterion link in the requirement'
	done
}

# An example fills only the current scenario. Its line remains addressable in
# Read, and the result in Trace still belongs to the whole criterion.
structured_criteria() {
	local size line
	line="$(line_of "$long_dir/requirements.md" '  | CI runner')"
	for size in "1366 768" "360 640"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		open_page "$orders$long/read/requirements?line=$line"
		until_true 'document.querySelector("[data-examples] tr[data-chosen]")?.textContent.includes("CI runner")' 'The link selects the example row'
		until_true '((r) => r.top >= Math.max(0, document.querySelector("[data-record-head]").getBoundingClientRect().bottom) && r.bottom <= innerHeight)(document.querySelector("[data-examples] thead").getBoundingClientRect())' 'An example link keeps its column names clear of the sticky header'
		browser focus '[data-examples] tr[data-chosen] button' >/dev/null
		browser press Enter >/dev/null
		until_true 'document.querySelector("[data-acceptance=AC-04] [data-phase=When]").textContent.includes("CI runner")' 'The keyboard fills the action from an example'
		browser press Shift+Tab >/dev/null
		browser press Shift+Tab >/dev/null
		check 'document.activeElement.matches("[data-examples] > div:first-child button") && document.activeElement.getBoundingClientRect().top >= Math.max(0, document.querySelector("[data-record-head]").getBoundingClientRect().bottom)' 'The template control is visible when reached from the chosen row'
		check 'document.documentElement.scrollWidth === innerWidth' 'Examples keep to the reading column'
		browser click '#read-source' >/dev/null
		until_true "document.querySelector('[data-source-of] [data-chosen]')?.dataset.line === '$line'" 'Source keeps the selected example line'
		browser click '#read-rendered' >/dev/null
		until_true 'document.querySelector("[data-acceptance=AC-04] [data-phase=When]")?.textContent.includes("<machine>")' 'A fresh reading shows the original parameter'
		browser click '#read-trace-AC-04' >/dev/null
		until_true 'document.querySelector("[data-chain=AC-04] [data-examples]") !== null' 'Trace opens on the same criterion'
		browser click '[data-criterion-details=AC-04] summary' >/dev/null
		browser click '[data-examples] tbody tr:first-child button' >/dev/null
		until_true 'document.querySelector("[data-chain=AC-04] [data-phase=When]").textContent.includes("lab laptop")' 'Trace fills the first row'
		browser focus '[data-examples] > div:first-child button' >/dev/null
		browser press Enter >/dev/null
		check 'document.activeElement.matches("[data-examples] tbody tr:first-child button:focus-visible")' 'Restoring the template returns keyboard focus to the example'
		check 'document.querySelector("[data-chain=AC-04] [data-phase=When]").textContent.includes("<machine>") && document.querySelectorAll("[data-judgement]").length === 2 && document.documentElement.scrollWidth === innerWidth' 'The template returns without changing the two recorded results'
	done
}

# Records fill the panel. The content of a criterion shares the requirement column.
reading_column() {
	local width
	for width in 360 430 760 761 960 1117 1260 1372 1440 1920; do
		browser set viewport "$width" 900 >/dev/null
		open_page "$orders$long/read/requirements"
		check '(() => {
			const head = document.querySelector("[data-record-head]").getBoundingClientRect();
			const [name, titles, legend, form] = ["#read-record", "#read-titles", "#read-legend-button", "#read-source"].map(id => document.querySelector(id));
			const middle = element => (box => (box.top + box.bottom) / 2)(element.getBoundingClientRect());
			return Math.abs(middle(titles) - middle(legend)) < 1 && Math.abs(middle(legend) - middle(form)) < 1 &&
				(innerWidth === 360 ? middle(name) < titles.getBoundingClientRect().top : Math.abs(middle(name) - middle(titles)) < 1) &&
				name.scrollWidth <= name.clientWidth && form.getBoundingClientRect().right < head.right &&
				titles.textContent === "Titles only" && form.textContent === "Source";
		})()' "The head of a record holds its controls on one line at $width"
		check '(() => {
			const root = document.querySelector("[data-rendered-of]");
			const box = root.getBoundingClientRect();
			const panel = root.closest("[data-body]").getBoundingClientRect();
			const inset = (innerWidth > 760 ? 24 : 16) + 1; // The padding and the panel border.
			return document.documentElement.scrollWidth === innerWidth &&
				Math.abs(box.left - panel.left - inset) < 1 && Math.abs(panel.right - box.right - inset) < 1 &&
				Math.abs(document.querySelector("#read-record").getBoundingClientRect().left - box.left) < 1 &&
				parseFloat(getComputedStyle(root).fontSize) >= 16 &&
				["p", "ul > li", "h2", "[data-facts] dd"].every(tag => getComputedStyle(root.querySelector(tag)).textAlign === "start") &&
				["h1", "[data-facts]", "h2", "p", "table", "ul", "ul > li", "ul > li[data-criterion]"].every(tag => {
					const r = root.querySelector(":scope > " + tag).getBoundingClientRect();
					// A paragraph is as wide as the panel, up to 46rem.
					return Math.abs(r.right - (tag === "p" ? Math.min(box.right, box.left + 736) : box.right)) < 1 &&
						(tag === "ul > li" || Math.abs(r.left - box.left) < 1);
				});
		})()' "Tables and acceptance criteria use the full reading panel at $width, and a paragraph keeps its measure"
		check '(() => {
			const root = document.querySelector("[data-rendered-of]");
			const box = element => element.getBoundingClientRect();
			const column = box(root.querySelector("[data-requirement-body]"));
			const label = box(root.querySelector("li[data-requirement] [data-pill]"));
			const aligned = element => Math.abs(box(element).left - column.left) < 1 && Math.abs(box(element).right - column.right) < 1;
			const criteria = [...root.querySelectorAll("li[data-criterion]")];
			const wordEnd = verb => (range => (range.selectNodeContents(verb.lastChild), range.getBoundingClientRect().right))(document.createRange());
			return criteria.length === 6 && root.querySelectorAll("[data-acceptance=AC-01] [data-phase=Then]").length === 3 && criteria.every(row => {
				const title = row.querySelector(".criterion-head");
				const steps = box(row.querySelector("[data-acceptance]"));
				const id = box(row.querySelector("[data-pill]"));
				const links = [...row.querySelectorAll(".declaration-links a")].map(box);
				return id.height === label.height && id.left === label.left && links.length === (/AC-0[56]/.test(row.dataset.criterion) ? 2 : 3) &&
					aligned(title) && aligned(row.querySelector("[data-acceptance]")) &&
					[...row.querySelectorAll(".criterion-steps, .criterion-constraints, [data-examples]")].every(aligned) &&
					[...row.querySelectorAll("[data-phase] > span:first-child")].map(wordEnd).every((end, _, ends) => Math.abs(end - ends[0]) < 1) &&
					(label.right < column.left
						? id.right < column.left && links.every(link => link.left > column.right)
						: id.bottom <= box(title).top && links.every(link => link.top >= box(title).bottom && link.bottom <= steps.top));
			});
		})()' "Criterion IDs match requirement IDs, the verbs of the steps end at one edge and links stay outside the content column at $width"
	done
}

diagrams() {
	local project address file line
	new_project diagrams en
	long_evening diagrams
	file="$project$long/requirements.md"
	expect_state "${long#/specs/}" execution.md recognized
	line="$(line_of "$file" '```mermaid')"
	serve address
	browser set viewport 1260 900 >/dev/null
	open_page "$address$long/read/requirements?line=$line"
	until_true 'document.querySelectorAll("[data-diagram] img").length === 2 &&
		[...document.querySelectorAll("[data-diagram] img")].every(i => i.complete && i.naturalWidth > 0 && i.src.startsWith("data:image/svg+xml,"))' 'Both valid diagrams load as local images'
	check 'document.querySelector("pre[data-chosen] [data-diagram]") !== null &&
		document.querySelectorAll("pre code").length === 4 &&
		[...document.querySelectorAll("pre code")].map(c => c.checkVisibility()).join() === "false,true,false,true" &&
		!document.querySelector("pre a, pre img:not([data-diagram] img), pre script")' 'The diagram keeps the line, hostile markup stays inert, and invalid or ordinary code stays readable'
	browser click 'pre[data-chosen] [aria-label="Zoom in"]' >/dev/null
	check 'document.querySelector("pre[data-chosen] [aria-label=\"Reset zoom\"]").textContent === "125%"' 'Zoom applies to the selected diagram'
	browser click 'pre[data-chosen] [aria-label="Reset zoom"]' >/dev/null
	browser click 'pre[data-chosen] [aria-label="Expand diagram"]' >/dev/null
	until_true 'document.querySelector("dialog[open] img")?.naturalWidth > 0' 'The expanded diagram is visible'
	browser press Escape >/dev/null
	until_true 'document.activeElement.matches("pre[data-chosen] button[aria-label=\"Expand diagram\"]")' 'Escape restores focus to the same diagram'
	browser set viewport 360 700 >/dev/null
	check 'document.documentElement.scrollWidth === innerWidth && [...document.querySelectorAll("[data-diagram] button")].every(b => b.getBoundingClientRect().right <= innerWidth)' 'The diagrams and their controls fit a phone'
	browser click '#read-source' >/dev/null
	until_true "document.querySelector('[data-source-of] [data-chosen]')?.dataset.line === '$line'" 'Source opens at the selected fence'
	check "document.querySelector('[data-source-of]').textContent === $(json_of "$file") && !document.querySelector('[data-diagram]')" 'Source preserves every character, including all diagram fences'
	browser click '#read-rendered' >/dev/null
	until_true 'document.querySelector("pre[data-chosen] [data-diagram] img")?.naturalWidth > 0' 'The diagram returns at the same line'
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
	plan) parts='[data-remaining=items], [data-remaining=final], [data-count]' ;;
	review) parts='[data-evaluation], [data-standing]:not([data-standing=none]), [data-open-findings], [data-limits]' ;;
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
	check 'location.pathname === "/specs/2026-12/13-hold-seats" && document.querySelector("[data-notice=locks]").textContent.includes("Faber does not recognize the format of plan.md.")' 'A plan without its marker opens the Overview, with the notice that names plan.md'
	expect_locked plan,trace,evidence
	unread plan
	check 'document.querySelector("#line-indicator-criteria b").textContent === "2" && document.querySelector("[data-standing=latest] [data-verdict=approved]").textContent === "Approved"' 'The Overview still shows the criteria and the review'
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

# A review without a verdict says so in each view, and one that breaks its format says that,
# and never that it has no evaluation.
kept_records() {
	local old=/specs/2026-11/20-import-old-notes broken=/specs/2026-11/21-break-the-review line
	browser set viewport 1440 900 >/dev/null
	open_page "$kept$old"
	check '(s => s.dataset.tone === "grey" && s.innerText.includes("No verdict") && s.innerText.includes("Not recorded"))(document.querySelector("[data-standing=latest]")) && document.querySelector("p[data-limits]").innerText === "This evaluation states no limit."' 'The Overview says that the evaluation kept no verdict, no date and no limit'
	open_page "$kept$old/review"
	check '!document.querySelector("[data-criterion], [data-finding]") && document.querySelector("[data-account=limits]") !== null' 'The Review invents no result and no finding'
	open_page "$kept$old/read/review"
	check 'document.querySelector("[data-rendered-of=review]").innerText.includes("This evaluation states no limit.")' 'Read says that no limit is stated'
	open_page "$kept$broken"
	check '!document.querySelector("[data-standing]") && document.querySelector("[data-notice=locks]").innerText.includes("review.md breaks its format.") && !document.querySelector("[data-overview-record=review] [data-counted]")' 'The Overview says that the review breaks its format, and counts nothing in it'
	browser click '#sources-button' >/dev/null
	until_true 'document.querySelector("#sources").open && document.querySelector("[data-source=review] h3 [data-tone]").dataset.token === "invalid"' 'Sources gives the state of the broken review'
	line="$(browser eval 'document.querySelector("[data-source=review] [data-diagnostic]").dataset.diagnostic' | tr -d '"')"
	browser click '[data-source=review] [data-diagnostic]' >/dev/null
	until_true "location.pathname.endsWith('/read/review') && new URLSearchParams(location.search).get('line') === '$line' && !document.querySelector('#sources').open" "The diagnostic leads to line $line of the review"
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
			check '["requirements", "research", "plan", "execution", "review"].every(kind => (s => (m => m !== null && s.textContent.includes(`specs/2026-12/15-check-busy-orders/${kind}.md`) && (m.dataset.token === "absent" ? s.querySelector("[data-digest]") === null : /^sha256:[0-9a-f]{64}$/.test(s.querySelector("[data-digest]").textContent) && Number(s.querySelector("[data-lines]").textContent) > 0))(s.querySelector("h3 [data-tone]")))(document.querySelector(`[data-source=${kind}]`)))' 'Each record shows its path, its state, its digest and its lines'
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
  const whole = (t) =>
    /^[\d\s·.,:;()–—×→/%-]*$/.test(t) || patterns.some((p) => p.test(t)) || pieces.some((p) => p.includes(t));
  // A line of facts joins labels, each with its count or not, after the ID they are about.
  const fact = (t, i, all) => whole(t) || whole(t.replace(/^\d+ /, "")) || (i === 0 && all.length > 1 && /^[A-Z]+-\d+$/.test(t));
  const explained = (t) => whole(t) || t.split(/ · |, /).every(fact);
  return [...new Set(texts.filter((t) => !explained(t)))].join(" | ");
}
JS

# speaks <language> <address>...: every label of each page is in the language.
speaks() {
	local language="$1" words address left
	shift
	words="$(node -e 'import("./web/src/i18n/words.ts").then(m => console.log(JSON.stringify(process.argv[1] === "pt-BR" ? m.ptBR : m.en)))' "$language")"
	for address in "$@"; do
		open_page "$address"
		left="$(browser eval "($(cat "$work/untranslated.js"))($words)")"
		if [ "$left" != '""' ]; then
			printf 'On %s, these texts are no label in %s: %s\n' "$address" "$language" "$left" >&2
			exit 1
		fi
	done
}

# AC-26: the labels of the list, the frame, the Overview, Read, Sources and the locks, and the
# state labels follow the language of the project. The recorded values stay available.
language() {
	local size pair entry first
	entry=EV-001
	first=EVAL-001
	for size in "1440 900" "360 640"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		for pair in "en $orders" "pt-BR $reservas"; do
			# shellcheck disable=SC2086
			set -- $pair
			speaks "$1" "$2/" "$2$busy" "$2$busy/read/requirements" "$2$busy/read/review?source=true" "$2/specs/2026-12/14-rotate-keys" "$2/specs/2026-11/03-legacy-notes" "$2$busy/plan?m=M02&item=M02.VAL02" "$2$busy/plan?m=M01&item=M01.VAL01" "$2$busy/trace?ac=AC-02" "$2$busy/trace?filter=failing" "$2$busy/evidence?entry=$entry" "$2$busy/evidence?action=" "$2$busy/review" "$2$busy/review?rv=$first" "$2$busy/review?finding=REV-001"
		done
	done
	open_page "$reservas$busy"
	check 'document.querySelector("#tab-overview").textContent === "Resumo" && document.documentElement.lang === "pt-BR"' 'The project in pt-BR is read in Portuguese'
	check '[...document.querySelectorAll("[data-evaluation] [data-tone]")].map(m => m.textContent).join() === "Mudanças pedidas,Aprovado"' 'Verdict labels follow the language of the project'
	check '[...document.querySelectorAll("[data-evaluation] [data-verdict]")].map(m => m.dataset.verdict).join() === "changes requested,approved" && document.querySelector("[data-evaluation] [data-verdict=approved]").title === "Veredito registrado · approved"' 'The recorded verdict remains available with the label'
	check 'document.querySelector("[data-source=plan] h3 [data-tone]").textContent === "Reconhecido" && document.querySelector("[data-source=research] h3 [data-tone]").textContent === "Ausente"' 'The state Faber gives each record is a word of the interface'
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

# AC-33: a reading that fails keeps the view, the item, the facts and the time, and says why,
# naming the command that serves the page again on its port; a reading that succeeds takes
# the notice away. With the server stopped, a view not opened yet draws from the facts read,
# the list keeps its rows under the notice, and a spec never read says why in place, all
# without leaving the page; that spec draws when the window gets the attention back with
# the server running again.
outage() {
	local id=2026-12/15-check-busy-orders other=2026-12/14-rotate-keys third=2026-12/13-third-spec address port pid read_at facts message
	new_project outage en
	busy_orders
	rotate_keys
	requirements "$third" "Third spec" 1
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
	until_true "document.querySelector('[data-notice=failure]')?.textContent.includes('Run faber ui --port $port again')" 'A notice says that the server does not answer and names faber ui on the port of the page'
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
	browser click 'header a[href^="/"]' >/dev/null
	until_true "location.pathname === '/' && document.querySelectorAll('[data-spec]').length === 3" 'The list reads the three specs'
	browser click "[id=\"spec-$id\"]" >/dev/null
	until_true "location.pathname === '/specs/$id' && document.querySelector('#view-title') !== null" 'The row opens the Overview'
	pid="${servers[-1]}"
	kill "$pid"
	wait "$pid" 2>/dev/null || true
	browser eval 'window.kept = true' >/dev/null
	browser wait 1100 >/dev/null
	browser eval 'window.dispatchEvent(new Event("focus"))' >/dev/null
	until_true "document.querySelector('[data-notice=failure]')?.textContent.includes('Run faber ui --port $port again')" 'The notice comes back when the server stops again'
	browser click '#tab-review' >/dev/null
	until_true "location.pathname === '/specs/$id/review' && document.querySelector('[data-panel=review-evaluation]') !== null" 'A view not opened yet draws from the facts read'
	check "window.kept === true && document.querySelectorAll('[data-notice]').length === 1" 'The page stays, with its one notice'
	browser click 'header a[href^="/"]' >/dev/null
	until_true "location.pathname === '/' && document.querySelector('[data-notice=failure]')?.textContent.includes('Run faber ui --port $port again')" 'The list says that the server does not answer'
	check "window.kept === true && document.querySelectorAll('[data-spec]').length === 3 && document.querySelector('#read-again') !== null" 'The list keeps its rows under the notice, with the control to read again'
	browser click "[id=\"spec-$other\"]" >/dev/null
	until_true "location.pathname === '/specs/$other' && document.querySelector('[data-notice=failure]')?.textContent.includes('Run faber ui --port $port again')" 'A spec never read says in place that the server does not answer'
	check 'window.kept === true && document.querySelector("#read-again") !== null' 'The page never reloads, and it can read again'
	serve address "$port"
	browser eval 'window.dispatchEvent(new Event("focus"))' >/dev/null
	until_true "location.pathname === '/specs/$other' && document.querySelector('#view-title') !== null && document.querySelector('[data-notice=failure]') === null" 'A spec never read draws once the server answers again'
	check 'window.kept === true' 'The page still never reloads'
	# The control of such a page keeps the focus, whether the reading fails again or not.
	pid="${servers[-1]}"
	kill "$pid"
	wait "$pid" 2>/dev/null || true
	browser click 'header a[href^="/"]' >/dev/null
	until_true "location.pathname === '/'" 'The brand leads to the list'
	browser click "[id=\"spec-$third\"]" >/dev/null
	until_true "location.pathname === '/specs/$third' && document.querySelector('[data-notice=failure]') !== null" 'A third spec never read says that the server does not answer'
	browser eval 'document.querySelector("#read-again").focus()' >/dev/null
	browser press Enter >/dev/null
	browser wait 300 >/dev/null
	until_true "document.querySelector('[data-notice=failure]') !== null && document.activeElement?.id === 'read-again'" 'Read again on a page that fails again keeps the focus on its control'
	serve address "$port"
	browser press Enter >/dev/null
	until_true "location.pathname === '/specs/$third' && document.querySelector('#view-title') !== null && document.querySelector('[data-notice=failure]') === null && document.activeElement?.id === 'read-again'" 'Read again draws the spec once the server answers, with the focus on its control'
	check 'window.kept === true' 'The page never reloads at all'
}

# --- The desk ---------------------------------------------------------------------------

cat >"$work/cut.js" <<'JS'
(() => {
  const shown = (e) => e.getClientRects().length > 0;
  // A text an ellipsis cuts offers itself whole in a title.
  const cut = [...document.querySelectorAll("body *")].filter(
    (e) => shown(e) && getComputedStyle(e).textOverflow === "ellipsis" && e.scrollWidth > e.clientWidth + 1 && e.closest("[title]") === null,
  );
  // No two panels of a view overlap.
  const panels = [...document.querySelectorAll("[data-panel]")].filter(shown);
  const over = [];
  for (const a of panels) {
    for (const b of panels) {
      if (a === b || a.contains(b) || b.contains(a)) continue;
      const r = a.getBoundingClientRect(), s = b.getBoundingClientRect();
      if (Math.min(r.right, s.right) - Math.max(r.left, s.left) > 1 && Math.min(r.bottom, s.bottom) - Math.max(r.top, s.top) > 1) over.push(a.dataset.panel + "/" + b.dataset.panel);
    }
  }
  // A piece of code breaks only where it is wider than its line: a path after a slash, a
  // command at a space, and never a name at its hyphen.
  const split = [...document.querySelectorAll("code > span")].filter((e) => e.getClientRects().length > 1);
  return [
    ...cut.map((e) => "cut " + e.textContent.trim().slice(0, 40)),
    ...over.map((p) => "over " + p),
    ...split.map((e) => "split " + e.textContent),
  ].join(" | ");
})()
JS

cat >"$work/cells.js" <<'JS'
(() => {
  // A word of a cell of a record table stays on one line, and every table keeps to its box.
  const broken = [];
  for (const cell of document.querySelectorAll("[data-rendered-of] :is(td, th)")) {
    const walk = document.createTreeWalker(cell, NodeFilter.SHOW_TEXT);
    for (let node = walk.nextNode(); node; node = walk.nextNode()) {
      for (const word of node.textContent.matchAll(/\S+/g)) {
        const range = document.createRange();
        range.setStart(node, word.index);
        range.setEnd(node, word.index + word[0].length);
        if (new Set([...range.getClientRects()].map((r) => Math.round(r.top))).size > 1) broken.push(word[0]);
      }
    }
  }
  const wide = [...document.querySelectorAll("[data-rendered-of] table")].filter((t) => t.scrollWidth > t.clientWidth + 1);
  return [...broken, ...wide.map((t) => "a table wider than its box at L" + t.dataset.line)].join(" | ");
})()
JS

# switch_read <body> <control>: the driver can scroll a sticky control into
# view before clicking it. Measure the line under the header at the click: in a
# gap between two lines of a list, the one that comes.
switch_read() {
	browser eval "window.edge = () => document.querySelector('[data-record-head]').getBoundingClientRect().bottom;
		window.blocks = (b) => [...document.querySelectorAll(b + ' [data-line]:not(thead, tbody, th, td)')];
		document.querySelector('$2').addEventListener('click', () => {
			const visible = blocks('$1').filter(e => e.getBoundingClientRect().bottom > edge());
			const crossing = visible.filter(e => e.getBoundingClientRect().top <= edge()).at(-1);
			const next = visible.find(e => e.getBoundingClientRect().top > edge());
			window.lineAtSwitch = (!crossing || (next && crossing.matches('ul, ol, li[data-criterion]')) ? next : crossing).dataset.line;
		}, { capture: true, once: true });" >/dev/null
	browser click "$2" >/dev/null
	browser eval 'window.lineAtSwitch' | tr -d '"'
}

# lands <element>: the element stands just under the head of the record.
lands() {
	printf '(e => e !== null && e !== undefined && (t => t >= edge() && t <= edge() + 24)(e.getBoundingClientRect().top))(%s)' "$1"
}

# on_a_desk <address>: the page draws with nothing that scrolls sideways, no text cut with no
# way to read it whole, no panel over another and no piece of code split across lines.
on_a_desk() {
	local left
	open_page "$1"
	check 'document.documentElement.scrollWidth === innerWidth' "Nothing scrolls sideways on $1"
	left="$(browser eval "$(cat "$work/cut.js")")"
	if [ "$left" != '""' ]; then
		printf 'On %s at %s: %s\n' "$1" "$(browser eval 'innerWidth')" "$left" >&2
		exit 1
	fi
}

# inside <selector>: the element is shown whole between the tabs and the bottom of the window.
inside() {
	printf '(e => e !== null && (r => r.top >= 40 && r.bottom <= innerHeight)(e.getBoundingClientRect()))(document.querySelector(%s))' "$1"
}

# The desk at 1024, 1280, 1440 and 1920 px, with a spec at the length of a real one: every
# view keeps to the window, a view whose address chooses no row opens its first beside the
# list and in sight, a table of a record keeps its words whole, the line of the spec keeps its title in a
# narrower window, a reference to a line shows the line, and the detail of a new choice
# starts at its top.
desk() {
	local size path left row item first
	row="$(line_of "$long_dir/requirements.md" '| Terrace |')"
	first=EVAL-001
	item="$(line_of "$long_dir/plan.md" '- M01.VAL01 ')"
	for size in "1024 768" "1280 800" "1440 900" "1920 1080"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		for path in / "$long" "$long/read/requirements" "$long/plan?m=M01&item=M01.TASK02" "$long/plan?m=final" "$long/plan?m=M01&item=M01.CLOSE01" "$long/trace?ac=AC-01" "$long/review?finding=REV-001" "$dense/review"; do
			on_a_desk "$orders$path"
		done
		on_a_desk "$orders$long/read/requirements"
		left="$(browser eval "$(cat "$work/cells.js")")"
		if [ "$left" != '""' ]; then
			printf 'At %s, the table of the requirements breaks: %s\n' "$size" "$left" >&2
			exit 1
		fi
		on_a_desk "$orders$long/plan?m=M01"
		check '(r => r?.id === "plan-item-M01.VAL01" && document.querySelector("[data-detail=\"M01.VAL01\"]")?.getClientRects().length > 0)(document.querySelector("[data-chosen=first]"))' "At $size the Plan opens the first open item beside the list"
		check 'location.search === "?m=M01"' 'The address stays as it was'
		on_a_desk "$orders$long/trace"
		check 'document.querySelector("[data-chosen=first]")?.id === "trace-ac-AC-06" && document.querySelector("[data-detail-column] [data-chain]") !== null' "At $size the Trace opens the first criterion that does not pass"
		on_a_desk "$orders$long/evidence"
		check 'document.querySelector("[data-chosen=first]")?.id === "evidence-entry-EV-004"' "At $size the Evidence opens the latest entry"
		on_a_desk "$orders$long/review?rv=$first"
		heights_by raised 3
	done
	# Where the column of a table is narrower than a name, the ground of the code holds every
	# line of it.
	browser set viewport 1280 800 >/dev/null
	on_a_desk "$orders$long/read/requirements"
	check '(() => {
		const code = [...document.querySelectorAll("[data-rendered-of] td > code")].find(c => c.textContent.endsWith("bar_test.go:88"));
		const cell = code.closest("td"), pieces = [...code.querySelectorAll("span")], line = pieces[0].offsetHeight;
		Object.assign(cell.style, { display: "block", width: "6rem" });
		const ground = code.getBoundingClientRect(), broken = pieces.some(p => p.offsetHeight > 1.5 * line);
		const held = pieces.map(p => p.getBoundingClientRect()).every(r => r.top >= ground.top && r.bottom <= ground.bottom && r.right <= ground.right);
		cell.removeAttribute("style");
		return broken && held;
	})()' 'The ground of a name that breaks in a cell holds every line of it'
	# The Plan shows its index beside the checklist and the detail only while the detail keeps
	# more room than the checklist, and that one 320 px: under that the head chooses the milestone.
	browser set viewport 1150 900 >/dev/null
	on_a_desk "$orders$long/plan?m=M01"
	check 'document.querySelector("[data-panel=plan-milestones]").getClientRects().length === 0 && document.querySelector("[data-selector]").getClientRects().length > 0' 'At 1150 px the selector stands in place of the index'
	browser set viewport 1180 900 >/dev/null
	on_a_desk "$orders$long/plan?m=M01"
	check 'document.querySelector("[data-panel=plan-milestones]").getClientRects().length > 0 && ((list, detail) => list >= 320 && detail >= 1.4 * list)(...["[data-panel=plan-checklist]", "[data-panel=plan-detail]"].map(s => document.querySelector(s).getBoundingClientRect().width))' 'At 1180 px the index stands beside a checklist of 320 px or more, and the detail has the most room'
	# In a window narrower than the line of the spec, its indicators go under its title.
	browser set viewport 800 900 >/dev/null
	on_a_desk "$orders$long/plan"
	check '(h => h.getBoundingClientRect().width >= 240 && document.querySelector("[data-indicators=line]").getBoundingClientRect().top >= h.getBoundingClientRect().bottom)([...document.querySelectorAll("h1")].find(h => h.getClientRects().length > 0 && h.closest("[data-indicators]") === null && h.parentElement.querySelector("[data-indicators=line]") !== null))' 'At 800 px the indicators of the spec go under its title, which keeps 15rem or more'
	# A reference to a line, followed from a view or opened cold, shows the block that holds it.
	browser set viewport 1280 800 >/dev/null
	open_page "$orders$long/read/requirements?line=$row"
	until_true "$(inside '"[data-rendered-of] [data-chosen]"') && document.querySelector('[data-rendered-of] [data-chosen]').tagName === 'TR'" "A line of a table, opened cold, shows its row"
	open_page "$orders$long/plan?m=M01&item=M01.VAL01"
	browser click '#plan-detail-read' >/dev/null
	until_true "location.pathname === '$long/read/plan' && location.search === '?line=$item' && $(inside '"[data-rendered-of] [data-chosen]"')" "The line of an item, followed from the Plan, is on the screen in Read"
	# Switching between the rendered record and its source, with no line chosen, keeps the place
	# of the reader and chooses nothing.
	open_page "$orders$long/read/plan"
	browser eval 'scrollTo(0, document.documentElement.scrollHeight / 2)' >/dev/null
	check "$(inside '"#read-source"') && Math.abs(document.querySelector('[data-record-head]').getBoundingClientRect().top - document.querySelector('#tab-overview').closest('nav').getBoundingClientRect().bottom) < 1" 'Down a record, its head stays right under the tabs, with the switch to its source'
	top="$(switch_read '[data-rendered-of]' '#read-source')"
	until_true "location.search === '?source=true' && $(lands "document.querySelector('[data-source-of] [data-line=\"$top\"]')") && document.querySelector('[data-source-of] [data-chosen]') === null" "The source opens at line $top, where the rendered record was"
	browser eval 'scrollBy(0, 300)' >/dev/null
	top="$(switch_read '[data-source-of]' '#read-rendered')"
	until_true "location.search === '' && $(lands "blocks('[data-rendered-of]').filter(e => Number(e.dataset.line) <= $top).at(-1)") && document.querySelector('[data-rendered-of] [data-chosen]') === null" "The rendered record opens at the block of line $top, where the source was"
	# In a short window, a finding the address opens comes with its row, down a long list.
	browser set viewport 1024 600 >/dev/null
	open_page "$orders$waitlist/review?finding=REV-016"
	until_true "$(inside '"#review-finding-REV-016"') && $(inside '"#review-finding"') && scrollY > 0" 'A finding opened from its address is on the screen with its row'
	# The detail of a new choice starts at its top, though both are taller than their column.
	open_page "$orders$long/plan?m=M01&item=M01.TASK02"
	check '(c => c.scrollHeight > c.clientHeight + 100)(document.querySelector("[data-detail-column]"))' 'The list of fifteen tests is taller than its column'
	browser eval '(c => { c.scrollTop = c.scrollHeight; })(document.querySelector("[data-detail-column]"))' >/dev/null
	browser click '[id="plan-item-M01.TASK01"]' >/dev/null
	until_true '(c => document.querySelector("[data-detail=\"M01.TASK01\"]") !== null && c.scrollHeight > c.clientHeight + 100 && c.scrollTop === 0)(document.querySelector("[data-detail-column]"))' 'The detail of the next choice starts at its top'
	# A first row the view opens by itself below the fold is brought into sight, and the address
	# stays as it was.
	open_page "$orders$dense/plan?m=M07"
	until_true "$(inside '"[data-chosen=first]"') && document.querySelector('[data-chosen=first]').id === 'plan-item-M07.TASK05'" 'The first open item, below the fold, comes into sight'
	check 'location.search === "?m=M07"' 'The address stays as it was'
	# The chosen milestone at the end of a long index comes into sight: its column scrolls,
	# and the page moves only as far as the column cannot.
	browser set viewport 1440 900 >/dev/null
	open_page "$orders$dense/plan?m=final"
	until_true "$(inside '"[id=\"plan-m-final\"]"') && document.querySelector('[data-panel=plan-milestones]').closest('.pinned').scrollTop > 0" 'The final checks, at the end of a long index, come into sight'
	# A finding opens beside its row, down a long list, and both stay on the screen.
	open_page "$orders$waitlist/review?group=findings"
	browser eval 'document.querySelector("#review-finding-REV-016").scrollIntoView({ block: "end" })' >/dev/null
	browser click '#review-finding-REV-016' >/dev/null
	until_true "$(inside '"#review-finding-REV-016"') && $(inside '"[data-finding-detail=REV-016] #review-finding"')" 'The opened finding stays on the screen with its row'
}

# --- The Plan --------------------------------------------------------------------------

# side_by_side <reason> <selector>...: each part is shown, left of the next, their tops level.
side_by_side() {
	local reason="$1" list
	shift
	list="$(printf '"%s",' "$@")"
	check "(parts => parts.every(p => p !== null && p.getClientRects().length > 0) && parts.every((p, i) => i === 0 || p.getBoundingClientRect().left >= parts[i - 1].getBoundingClientRect().right) && parts.every(p => Math.abs(p.getBoundingClientRect().top - parts[0].getBoundingClientRect().top) < 2))([${list%,}].map(s => document.querySelector(s)))" "$reason"
}

# AC-17: the sections of the dense milestone and the counts of its filter.
sections_and_filter() {
	check '[...document.querySelectorAll("[data-group]")].map(g => g.dataset.group + " " + g.querySelector("[data-group-count]").textContent + " " + g.querySelectorAll("[data-plan-item]").length).join() === "TASK 9 9,VAL 6 6,CLOSE 4 4"' 'The three sections show 9, 6 and 4'
	check '[...document.querySelectorAll("[data-filter]")].map(f => f.dataset.filter + " " + f.querySelector("[data-filter-count]").textContent).join() === "all 19,open 9,reopened 2"' 'The filter shows how many items are open and how many were reopened'
}

# detail_on_screen <id>: the detail of the item stands on the screen.
detail_on_screen() {
	until_true "(d => d !== null && d.getBoundingClientRect().top >= 0 && d.getBoundingClientRect().top < innerHeight - 100)(document.querySelector('[data-detail=\"$1\"]'))" "The detail of $1 stays on the screen"
}

# AC-17: three columns at 1440 × 900, two with the selector at 1117 × 1279, and the detail
# of the last closure check on the screen.
dense() {
	browser set viewport 1440 900 >/dev/null
	open_page "$orders$dense/plan?m=M07"
	side_by_side 'At 1440 × 900 the index stands beside the head of the milestone' '[data-panel=plan-milestones]' '[data-panel=plan-milestone]'
	side_by_side 'At 1440 × 900 the checklist and the detail stand side by side' '[data-panel=plan-checklist]' '[data-detail-column]'
	check '((index, head, list) => list.left >= index.right && list.top >= head.bottom && list.top - head.bottom < 20)(...["plan-milestones", "plan-milestone", "plan-checklist"].map(p => document.querySelector(`[data-panel=${p}]`).getBoundingClientRect()))' 'The checklist stands right under the head of the milestone, however tall the index is'
	check 'document.querySelector("[data-selector]").getClientRects().length === 0' 'At 1440 × 900 the index stands in place of the selector'
	sections_and_filter
	browser click '[id="plan-item-M07.CLOSE04"]' >/dev/null
	detail_on_screen M07.CLOSE04
	check 'scrollY > 0' 'The last closure check is down the page'
	browser set viewport 1117 1279 >/dev/null
	open_page "$orders$dense/plan?m=M07"
	side_by_side 'At 1117 × 1279 the checklist and the detail stand side by side' '[data-list-column]' '[data-detail-column]'
	check 'document.querySelector("[data-panel=plan-milestones]").getClientRects().length === 0 && document.querySelector("[data-selector]").getClientRects().length > 0' 'At 1117 × 1279 the selector stands in place of the index'
	sections_and_filter
	browser click '[id="plan-item-M07.CLOSE04"]' >/dev/null
	detail_on_screen M07.CLOSE04
	# At 1366 × 768 an item shows its mark, its criterion and the entry that says where it
	# stands, with no scroll of the reader: the page brings the row of the item into view, and
	# the detail stays beside it. The two entries before it wait behind their count.
	browser set viewport 1366 768 >/dev/null
	open_page "$orders$dense/plan?m=M07&item=M07.VAL02"
	check '(inside => (entries => inside(document.querySelector("[id=\"plan-item-M07.VAL02\"]")) && inside(document.querySelector("[data-item-state=marked]")) && inside(document.querySelector("#plan-trace-AC-02")) && entries.length === 3 && inside(entries[0]) && entries[0].dataset.words === "Passed" && inside(entries[1]))([...document.querySelectorAll("[data-item-entry]")]))(e => e !== null && (r => r.top >= 0 && r.bottom <= innerHeight)(e.getBoundingClientRect()))' 'At 1366 × 768 the mark, AC-02, the entry that marked the item and the one before it are on the screen'
	check '[...document.querySelectorAll("[data-item-entry]")].map(e => e.dataset.words + " " + e.querySelector("[aria-expanded]").ariaExpanded).join() === "Passed true,Reopened false,Passed false"' 'The history tells a pass, a reopening and a first pass, the newest first, with the entry behind the mark open'
	browser click '[id="plan-around-next"]' >/dev/null
	until_true 'document.querySelector("[data-plan-item=\"M07.VAL03\"]").hasAttribute("data-chosen")' 'The arrow over an item leads to the next one'
	browser back >/dev/null
	until_true 'document.querySelector("[data-detail=\"M07.VAL02\"]") !== null' 'Back returns to the item'
	browser eval '[...document.querySelectorAll("[data-item-entry] [aria-expanded=false]")].forEach(b => b.click())' >/dev/null
	until_true 'document.querySelectorAll("[data-item-entry] [aria-expanded=true]").length === 3' 'Each earlier entry opens in its place'
	check '[...document.querySelectorAll("[data-item-entry]")].every(e => e.querySelector("[class*=line-clamp]") === null && [...e.querySelectorAll("[data-entry-lines], [data-entry-text]")].every(t => t.scrollHeight <= t.clientHeight + 1))' 'Every entry shows its whole text'
	browser click '#plan-trace-AC-02' >/dev/null
	until_true 'location.pathname.endsWith("/trace") && location.search === "?ac=AC-02"' 'One action opens the trace of AC-02'
}

# on_a_phone_screen: every control on the screen measures 44 by 44 px or more, and nothing
# scrolls sideways. After an action, the focus is on an element shown inside the screen.
on_a_phone_screen() {
	local small
	small="$(browser eval '[...document.querySelectorAll("a, button, input, select, summary")].filter(c => c.getClientRects().length > 0 && !c.closest("[popover]:not(:popover-open), dialog:not([open])")).filter(c => (r => r.width < 44 || r.height < 44)(c.getBoundingClientRect())).map(c => (c.id || c.textContent.trim().slice(0, 24)) + " " + Math.round(c.getBoundingClientRect().width) + "x" + Math.round(c.getBoundingClientRect().height)).join(" | ")')"
	if [ "$small" != '""' ]; then
		printf 'These controls measure less than 44 by 44 px: %s\n' "$small" >&2
		exit 1
	fi
	check 'document.documentElement.scrollWidth === innerWidth' 'Nothing scrolls sideways'
	[ "${1:-}" = acted ] || return 0
	check '(a => a !== document.body && a.getClientRects().length > 0 && (r => r.top >= 0 && r.bottom <= innerHeight && r.left >= 0 && r.right <= innerWidth)(a.getBoundingClientRect()))(document.activeElement)' 'The focus is on an element shown inside the screen'
}

# step <id>: Previous or Next, brought above the bar of the views as a reader scrolls it.
step() {
	browser eval "document.getElementById('plan-$1').scrollIntoView({ block: 'center' })" >/dev/null
	browser click "#plan-$1" >/dev/null
}

# shows_item <id> <place>: the screen of the item replaces the list and says its place.
shows_item() {
	until_true "document.querySelector('[data-detail=\"$1\"]')?.getClientRects().length > 0 && document.querySelector('[data-panel=plan-checklist]').getClientRects().length === 0 && document.querySelector('[data-place]')?.dataset.place === '$2'" "The screen of $1 replaces the list and says its place $2"
}

# AC-24: the screen of an item on a phone, its place, Previous and Next, and the way back.
phone_item() {
	local size left
	for size in "360 640" "390 844" "720 900"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		open_page "$orders$dense/plan?m=M07"
		on_a_phone_screen
		browser eval 'document.querySelector("[id=\"plan-item-M07.TASK05\"]").scrollIntoView({ block: "center" })' >/dev/null
		left="$(browser eval 'scrollY')"
		browser click '[id="plan-item-M07.TASK05"]' >/dev/null
		shows_item M07.TASK05 5
		check 'document.querySelector("[data-place]").textContent === "Item 5 of 19"' 'The screen says the place of the item'
		on_a_phone_screen acted
		step next
		shows_item M07.TASK06 6
		on_a_phone_screen acted
		step previous
		shows_item M07.TASK05 5
		if [ "$size" = "390 844" ]; then
			browser click '#plan-back' >/dev/null
		else
			browser back >/dev/null
		fi
		until_true "location.search === '?m=M07' && document.querySelector('[data-panel=plan-checklist]').getClientRects().length > 0" 'Back returns to the list'
		until_true "document.activeElement?.id === 'plan-item-M07.TASK05' && scrollY === $left" "Back returns to the place $left of the list, with the focus on the fifth row"
		on_a_phone_screen acted
		open_page "$orders$dense/plan?m=M07&filter=open"
		browser click '[id="plan-item-M07.TASK05"]' >/dev/null
		shows_item M07.TASK05 1
		step next
		until_true "document.querySelector('[data-detail=\"M07.TASK07\"]') !== null" 'With only open items shown, Next skips the marked M07.TASK06'
	done
}

# execution_digest <project> <id>: the digest of the execution record, as faber status gives it.
execution_digest() {
	bin/faber -C "$1" status "$2" --json | python3 -c 'import json, sys; print(json.load(sys.stdin)["records"]["execution"]["digest"])'
}

# record <project> <id> <operation> <item> <evidence>: faber execution record, as a reader
# in another terminal would run it.
record() {
	printf '[{"op":"title","text":"%s"},{"op":"%s","ids":["%s"],"text":"%s"}]' "${5%.}" "$3" "$4" "$5" |
		bin/faber -C "$1" execution record "$2" --expect "$(execution_digest "$1" "$2")" --input - >/dev/null
}

# AC-08: a mark that faber execution record writes is read again by the control and by the focus,
# with the view, the choices and the server as they were.
read_again() {
	local id=2026-12/15-check-busy-orders address pid read_at
	new_project marking en
	busy_orders
	record "$project" "$id" 'done' M02.TASK04 'The empty list is drawn.'
	record "$project" "$id" reopen M02.TASK04 'The empty list shows a zero.'
	serve address
	pid="${servers[-1]}"
	browser set viewport 1440 900 >/dev/null
	open_page "$address/specs/$id/plan?m=M02&item=M02.TASK04&filter=reopened"
	check 'document.querySelector("[data-plan-item=\"M02.TASK04\"] [data-state]").dataset.state === "reopened" && document.querySelector("#line-indicator-plan b").textContent === "9 of 12" && document.querySelector("[data-plan-milestone=M02]").textContent.includes("4 of 7")' 'The reopened item is open, with 9 of 12 and 4 of 7'
	read_at="$(browser eval 'document.querySelector("[data-read-at]").dataset.readAt')"
	record "$project" "$id" 'done' M02.TASK04 'The empty list says that nothing is busy.'
	browser click '#read-again' >/dev/null
	until_true 'document.querySelector("[data-plan-item=\"M02.TASK04\"] [data-state]")?.dataset.state === "marked"' 'The row shows the mark'
	check "document.querySelector('#line-indicator-plan b').textContent === '10 of 12' && document.querySelector('[data-plan-milestone=M02]').textContent.includes('5 of 7') && document.querySelector('[data-item-state]').dataset.itemState === 'marked'" 'The counts of the milestone and of the spec line change'
	check "document.querySelector('[data-source=execution] [data-digest]').textContent === '$(execution_digest "$project" "$id")'" 'Sources shows the new digest'
	check "Number(document.querySelector('[data-read-at]').dataset.readAt) > Number($read_at) && location.search === '?m=M02&item=M02.TASK04&filter=reopened'" 'The time moves, and the milestone, the item and the filter stay'
	kill -0 "$pid"
	record "$project" "$id" pass M02.VAL02 'TestBusyAgain passed.'
	# A reading stays fresh for a second: the window gets the attention back after it.
	browser wait 1100 >/dev/null
	browser eval 'window.dispatchEvent(new Event("focus"))' >/dev/null
	until_true 'document.querySelector("#line-indicator-plan b").textContent === "11 of 12"' 'A focus of the window reads again'
	kill -0 "$pid"
}

# AC-12: the Plan starts at most 180 px from the top at 1366 × 768, with its checklist and
# its detail on the screen, and at most 200 px at 360 × 640.
plan_start() {
	browser set viewport 1366 768 >/dev/null
	starts_by 180 "$busy/plan?m=M02&item=M02.VAL02"
	check '["[data-panel=plan-checklist]", "[data-detail=\"M02.VAL02\"]"].every(s => (r => r.top < innerHeight - 120 && r.top >= 0)(document.querySelector(s).getBoundingClientRect()))' 'The checklist and the detail are on the screen without scrolling'
	browser set viewport 360 640 >/dev/null
	starts_by 200 "$busy/plan?m=M02"
	starts_by 200 "$busy/plan?m=M02&item=M02.VAL02"
}

# --- The Trace, the Evidence and the Review --------------------------------------------

# path_of <address> <line>: the address that reads the line of a record.
path_of() { printf '%s/read/%s?line=%s' "$waitlist" "$1" "$2"; }

# AC-18: the chain of AC-08. Its two validations, the reopening of the second alone, and the
# title, word and line of each of its three entries. The result of each evaluation stands
# in the part of the review, apart from every entry. The keyboard reaches the criterion,
# each validation with its entries, and then each result from the newest, and each leads to
# its line.
trace_chain() {
	local execution="$waitlist_dir/execution.md" review="$waitlist_dir/review.md" size first reopened again held entries results path stops stop line i=0
	held="$(line_of "$execution" '### EV-001')"
	first="$(line_of "$execution" '### EV-002')"
	reopened="$(line_of "$execution" '### EV-003')"
	again="$(line_of "$execution" '### EV-004')"
	entries="EV-004 A hold reads the party a single time Passed $(path_of execution "$again")|EV-003 A party held twice is called twice Reopened $(path_of execution "$reopened")|EV-002 The next party is called Passed,Limit $(path_of execution "$first")"
	results=""
	while read -r line; do
		results="$((i + 1)) Passed EVAL-00$((i + 1)) $(path_of review "$line")|$results"
		i=$((i + 1))
	done < <(grep -n '^- \*\*Passed\*\* AC-08: ' "$review" | cut -d: -f1)
	for size in "1440 900" "720 900"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		open_page "$orders$waitlist/trace?ac=AC-08"
		check '[...document.querySelectorAll("[data-check]")].map(c => c.dataset.check).join() === "M01.VAL02,M02.VAL02"' 'The two validations of AC-08 are in its chain'
		check '[...document.querySelectorAll("[data-history]")].map(h => h.dataset.history + " " + h.querySelectorAll("[data-item-entry]").length).join() === "M01.VAL02 1,M02.VAL02 1" && document.querySelector("[data-history=\"M02.VAL02\"] [data-item-entry]").dataset.itemEntry === "'"$again"'" && document.querySelector("[data-item-entry] [aria-expanded=true]") === null' 'Each validation shows the entry that says where it stands, closed'
		browser click '[id="history-M02.VAL02-toggle"]' >/dev/null
		until_true 'document.querySelectorAll("[data-history=\"M02.VAL02\"] [data-item-entry]").length === 3' 'The earlier entries come from behind their count'
		browser eval '[...document.querySelectorAll("[data-item-entry] [aria-expanded=false]")].forEach(b => b.click())' >/dev/null
		until_true '[...document.querySelectorAll("[data-history]")].map(h => h.querySelectorAll("[data-item-entry][data-words=Reopened]").length).join() === "0,1" && document.querySelector("[data-item-entry] [aria-expanded=false]") === null' 'The second validation alone shows a reopening'
		check "[...document.querySelectorAll('[data-history=\"M02.VAL02\"] [data-item-entry]')].map(e => [e.querySelector('code').textContent, e.querySelector('[data-entry-title]').textContent, e.dataset.words, e.querySelector('[id$=-read]').getAttribute('href')].join(' ')).join('|') === '$entries'" 'Each of its three entries shows its ID, its title and its words, and leads to its line'
		check "[...document.querySelectorAll('[data-step=reviews] [data-judgement]')].map(j => [j.dataset.judgement, j.dataset.result, j.querySelector('code').textContent, j.querySelector('[id^=trace-result-]').getAttribute('href')].join(' ')).join('|') === '${results%|}'" 'The result of each evaluation stands in the part of the review with its ID, and leads to its line'
		check 'document.querySelectorAll("[data-item-entry] [data-judgement], [data-judgement] [data-item-entry], [data-step=checks] [data-judgement], [data-step=reviews] [data-item-entry], [data-check] [data-judgement]").length === 0' 'No element joins a result to an entry'
		check "document.querySelector('#trace-criterion').getAttribute('href') === '$(path_of requirements "$(line_of "$waitlist_dir/requirements.md" '- AC-08 (')")' && document.querySelector('[id=\"trace-check-M02.VAL02\"]').getAttribute('href') === '$waitlist/plan?m=M02&item=M02.VAL02'" 'The criterion leads to its line, and a validation to its item'
		# The keyboard, from the criterion to the last result.
		browser eval 'document.querySelector("#trace-criterion").focus()' >/dev/null
		stops="criterion"
		for _ in $(seq 1 60); do
			browser press Tab >/dev/null
			stop="$(browser eval '(a => a.id.startsWith("trace-check-") ? "validation " + a.id.slice(12) : a.closest("[data-item-entry]") && a.id.endsWith("-read") ? "entry " + a.closest("[data-item-entry]").dataset.itemEntry : a.id.startsWith("trace-result-") ? "result " + a.id.slice(13) : "")(document.activeElement)' | tr -d '"')"
			[ -n "$stop" ] && stops+="|$stop"
			[ "$stop" = "result 1" ] && break
		done
		path="criterion|validation M01.VAL02|entry $held|validation M02.VAL02|entry $again|entry $reopened|entry $first|result 5|result 4|result 3|result 2|result 1"
		if [ "$stops" != "$path" ]; then
			printf 'At %s the keyboard went %s, not %s.\n' "$size" "$stops" "$path" >&2
			exit 1
		fi
	done
}

# rows_are <lines> <reason>: the rows of the evidence, in this order.
rows_are() {
	until_true "[...document.querySelectorAll('[data-log] [data-entry]')].map(r => r.dataset.entry).join() === '$1'" "$2"
}

# milestones_add_up: the counts of the menu of milestones, with none of them chosen, add up to
# the rows, and so does the count of every milestone.
milestones_add_up() {
	check "((counts, rows) => counts[0] === rows && counts.slice(1).reduce((sum, n) => sum + n, 0) === rows)([...document.querySelectorAll('#evidence-milestones [data-filter-count]')].map(c => Number(c.textContent)), document.querySelectorAll('[data-log] [data-entry]').length)" 'The counts of the milestones add up to the rows'
}

# choose_milestone <id>: the menu opens from its button, and the choice closes it.
choose_milestone() {
	browser click '#evidence-milestone' >/dev/null
	until_true 'document.querySelector("#evidence-milestones").matches(":popover-open")' 'The milestones open from their button'
	browser click "#evidence-group-$1" >/dev/null
	until_true '!document.querySelector("#evidence-milestones").matches(":popover-open")' "The choice of $1 closes the menu"
}

# AC-19: the filters of the evidence, their counts and their intersection, and the chosen
# entry beside the list with each item it names leading to the Plan.
evidence_filters() {
	local execution="$waitlist_dir/execution.md" size all oldest reopenings reopened text item
	oldest="$(awk '/^### EV-/ { print NR }' "$execution" | paste -sd,)"
	all="$(awk '/^### EV-/ { print NR }' "$execution" | tac | paste -sd,)"
	reopenings="$(awk '/^### EV-/ { at=NR } /^- \*\*Reopened\*\*/ { print at }' "$execution" | tac | paste -sd,)"
	reopened="$(line_of "$execution" '### EV-003')"
	text="$(sed -n "$((reopened+2))p" "$execution")"
	for size in "1440 900" "720 900" "320 640"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		open_page "$orders$waitlist/evidence"
		rows_are "$all" 'Every entry is a row, the newest first'
		browser click '#evidence-order' >/dev/null
		rows_are "$oldest" 'The other order is the one of the record'
		browser click '#evidence-order' >/dev/null
		rows_are "$all" 'The newest is first again'
		milestones_add_up
		check '["Observed", "Limit"].every(word => document.querySelector("[data-segments=action] [data-action=" + word + "] [data-filter-count]")?.textContent === "1")' 'The observation and the limit have a word of their own in the filter'
		check '(tabs => tabs.length > 1 && tabs.every(t => t.scrollWidth <= t.clientWidth && t.getBoundingClientRect().right <= t.closest("section").getBoundingClientRect().right && Math.abs(t.getBoundingClientRect().width - tabs[0].getBoundingClientRect().width) < 1))([...document.querySelectorAll("[data-segments=action] [data-action]")])' 'Every word has the same width in the head of the list and is whole'
		browser click '[data-segments=action] [data-action=Reopened]' >/dev/null
		rows_are "$reopenings" 'Reopened leaves the reopenings alone'
		milestones_add_up
		choose_milestone M02
		rows_are "$reopened" 'A milestone as well leaves their intersection'
		choose_milestone all
		browser click '[data-segments=action] [data-action=all]' >/dev/null
		rows_are "$all" 'Clearing both restores every row'
		check 'location.search === ""' 'Clearing both leaves the address with no filter'
		browser eval "document.getElementById('evidence-entry-EV-003').scrollIntoView({ block: 'center' })" >/dev/null
		browser click "#evidence-entry-EV-003" >/dev/null
		until_true "document.querySelector('[data-entry-detail=\"$reopened\"] #evidence-entry')?.textContent === $(printf '%s' "$text" | python3 -c 'import json, sys; print(json.dumps(sys.stdin.read().strip("*")))') && [...document.querySelectorAll('[data-step=items] [data-item]')].map(i => i.dataset.item).join() === 'M02.VAL02,M02.CLOSE01' && document.querySelector('[data-step=text] [data-said]').textContent.includes('TestHoldAgain')" 'The chosen row opens under its title with each item it names and its text'
		if [ "$size" = "1440 900" ]; then
			side_by_side 'The entry opens beside the list' '[data-list-column]' '[data-detail-column]'
		else
			check 'document.querySelector("[data-panel=evidence-log]").getClientRects().length === 0' "At $size the entry takes the place of the list"
		fi
		for item in M02.VAL02 M02.CLOSE01; do
			browser eval "document.querySelector('[data-step=items] [id\$=\"-$item\"]').scrollIntoView({ block: 'center' })" >/dev/null
			browser click "[data-step=items] [id\$=\"-$item\"]" >/dev/null
			until_true "location.pathname === '$waitlist/plan' && location.search === '?m=M02&item=$item' && document.querySelector('[data-detail=\"$item\"]') !== null" "$item opens in the Plan"
			browser back >/dev/null
			until_true "document.querySelector('[data-entry-detail=\"$reopened\"]') !== null" 'Back returns to the entry'
		done
	done
	# The words stand in even parts where the list is narrow beside its detail too, and are
	# whole targets on a phone.
	for size in "390 844" "761 800" "1160 800" "1294 800"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		open_page "$orders$waitlist/evidence"
		check '(widths => Math.max(...widths) - Math.min(...widths) < 1 && (innerWidth > 760 || widths[0] >= 44))([...document.querySelectorAll("[data-segments=action] [data-action]")].map(t => t.getBoundingClientRect().width))' "The words have one width at $size"
	done
}

# heights_by <part> <n>: the part of an evaluation lists n findings, each in a row whose
# title takes three lines or less, every title starting at one edge.
heights_by() {
	check "(rows => rows.length === $2 && rows.every(r => r.getBoundingClientRect().height <= 80 && (t => t.scrollWidth <= t.clientWidth + 1)(r.querySelector('[data-written]'))) && new Set(rows.map(r => Math.round(r.querySelector('[data-written]').getBoundingClientRect().left))).size <= 1)([...document.querySelectorAll('[data-step=$1] [data-finding]')])" "The part $1 lists $2 findings, each in a row of three lines or less, at one edge"
}

# The evaluations of a long review from the latest to the first, what the third and the
# fourth found and decided by what became of it, the result that fails open with its
# explanation, the passes closed until asked for, and a finding as the record wrote it.
review_groups() {
	local review="$waitlist_dir/review.md" failing passage
	failing="$(grep -m 1 '^- \*\*Failed\*\* AC-13 (' "$review" | sed 's/^[^:]*: //')"
	passage="$(curl -fsS "$orders/api$waitlist" | python3 -c 'import json, sys; print(json.dumps(next(f for f in json.load(sys.stdin)["records"]["review"]["findings"] if f["id"] == "REV-019")["text"]["html"]))')"
	browser set viewport 1440 900 >/dev/null
	open_page "$orders$waitlist/review?rv=EVAL-003"
	check '[...document.querySelectorAll("[data-evaluation-row]")].map(r => r.dataset.evaluationRow).join() === "EVAL-005,EVAL-004,EVAL-003,EVAL-002,EVAL-001" && document.querySelector("[data-evaluation-row][data-chosen]").dataset.evaluationRow === "EVAL-003"' 'The list goes from the latest evaluation to the first, with the third chosen'
	check 'document.querySelector("[data-evaluation-row=EVAL-003] [data-left]").textContent === "16 resolved, last in EVAL-005" && document.querySelector("[data-evaluation-row=EVAL-005] [data-left]").textContent === "Nothing open"' 'Each row says what the evaluation leaves today'
	check '[...document.querySelectorAll("[data-judged] [data-group]")].map(g => g.dataset.group).join() === "EVAL-005,EVAL-004"' 'What it raised stands by the evaluation that resolved it, and it settled none'
	heights_by raised 10
	browser click '#review-EVAL-003-EVAL-004-toggle' >/dev/null
	until_true 'document.querySelectorAll("[data-step=raised] [data-finding]").length === 16 && document.activeElement.closest("[data-finding]") !== null' 'The other findings of a long group open on request, with the focus on the first of them'
	browser click '#review-rv-EVAL-004' >/dev/null
	until_true 'document.querySelector("[data-judged]").dataset.judged === "EVAL-004"' 'The fourth evaluation is shown'
	heights_by raised 3
	check '[...document.querySelectorAll("[data-step=decided] h5")].map(h => h.textContent).join("|") === "2 left open here, resolved in EVAL-005|14 resolved here"' 'What it decided about the earlier ones stands by the decision'
	heights_by decided 10
	check "(t => t.textContent === $(printf '%s' "$failing" | python3 -c 'import json, sys; print(json.dumps(sys.stdin.read()))') && t.scrollWidth <= t.clientWidth && t.scrollHeight > 0)(document.querySelector('[data-results=Failed] [data-criterion=AC-13] [data-result-text] [data-written]'))" 'AC-13 is open with its explanation whole'
	check 'document.querySelector("#review-passed-toggle").textContent === "22 passed, 21 carried" && document.querySelector("[data-results=Passed] [data-criterion]") === null' 'What passes is a count under what fails'
	browser click '#review-passed-toggle' >/dev/null
	until_true '[...document.querySelectorAll("[data-results=Passed] [data-from]")].map(g => [g.dataset.from, g.querySelectorAll("[data-criterion]").length].join(" ")).join() === "EVAL-004 1,EVAL-001 21"' 'What passes opens on request, by the evaluation that checked it'
	browser click '#review-result-AC-08' >/dev/null
	until_true 'document.querySelector("[data-criterion=AC-08] [data-result-text] [data-written]")?.getClientRects().length > 0' 'A result that passes opens under its row'
	browser click '#review-to-REV-019' >/dev/null
	until_true "(p => p !== null && (h => { const d = document.createElement('div'); d.innerHTML = h; return p.innerHTML.includes(d.innerHTML); })($passage))(document.querySelector('[data-finding-detail=\"REV-019\"] [data-passage]')) && $(inside '"#review-finding-REV-019"')" 'A finding opens in the list of all of them, as the record wrote it'
	browser click '#review-finding-REV-003' >/dev/null
	until_true "(d => d !== null && d.closest('[data-step]').textContent.includes('Resolved') && d.textContent.includes('Party 3 is called at once.'))(document.querySelector('[data-finding-detail=\"REV-003\"] [data-decision=EVAL-004]'))" 'A resolved finding shows the text of its decision'
	check "document.querySelector('[data-story]').textContent === 'RaisedEVAL-003ResolvedEVAL-004'" 'The head tells the path of the finding in a line'
	check "document.querySelector('#review-finding').textContent === document.querySelector('#review-finding-REV-003 [data-written]').textContent && (t => t.scrollHeight <= t.clientHeight + 1)(document.querySelector('#review-finding'))" 'The opened finding shows its title whole'
	# On a phone the findings behind a result take several lines, and each has its own target.
	browser set viewport 390 844 >/dev/null
	open_page "$orders$long/review?rv=EVAL-001"
	browser eval '(a => { for (let i = 0; i < 6; i++) a.after(a.cloneNode(true)); a.scrollIntoView({ block: "center" }); })(document.querySelector("#review-result-AC-01-REV-001"))' >/dev/null
	check '(links => links.length === 7 && new Set(links.map(a => a.getBoundingClientRect().bottom)).size > 1 && links.every(a => (r => document.elementFromPoint((r.left + r.right) / 2, r.bottom - 8) === a)(a.getBoundingClientRect())))([...document.querySelectorAll("[data-criterion=AC-01] [id=review-result-AC-01-REV-001]")])' 'Each finding behind a result takes the taps on its ID'
}

# two_screens <by> <address> <row> <detail> <list> <place> <text> <back>: at 760 px and
# under the row opens its detail in place of the list, saying its place in it, with the focus
# on the way back, and Back returns to the list at the place it was left, with the focus on
# the row. The place and its text are empty for a detail that states none. <by> is "button" for the way back of the screen, whose ID is <back>, or "browser"
# for Back of the browser.
two_screens() {
	local by="$1"
	shift
	local left
	open_page "$orders$1"
	on_a_phone_screen
	browser eval "document.getElementById('$2').scrollIntoView({ block: 'center' })" >/dev/null
	left="$(browser eval 'scrollY')"
	browser click "[id=\"$2\"]" >/dev/null
	until_true "document.querySelector('$3')?.getClientRects().length > 0 && document.querySelector('$4').getClientRects().length === 0 && (document.querySelector('[data-place]')?.dataset.place ?? '') === '$5'" "The detail of $2 replaces the list and says its place $5"
	check "(document.querySelector('[data-place]')?.textContent ?? '') === '$6'" "The detail says $6"
	check "document.activeElement?.id === '$7' && scrollY === 0" "The detail opens from its top with the focus on $7"
	on_a_phone_screen acted
	if [ "$by" = browser ]; then
		browser back >/dev/null
	else
		browser click "#$7" >/dev/null
	fi
	until_true "document.querySelector('$4').getClientRects().length > 0 && document.activeElement?.id === '$2' && scrollY === $left" "Back returns to the place $left of the list, with the focus on $2"
	on_a_phone_screen acted
}

# AC-24: the two screens of the Plan, the Trace, the Evidence and the Review at both phone
# sizes and in a narrow window.
detail_screens() {
	local size by fifth newest
	newest="$(line_of "$waitlist_dir/execution.md" '### EV-008')"
	fifth="$(line_of "$waitlist_dir/execution.md" '### EV-004')"
	for size in "360 640 browser" "390 844 button" "720 900 browser"; do
		# shellcheck disable=SC2086
		set -- $size
		by="$3"
		browser set viewport "$1" "$2" >/dev/null
		two_screens "$by" "$waitlist/plan?m=M02" plan-item-M02.VAL02 '[data-detail="M02.VAL02"]' '[data-panel=plan-checklist]' 3 'Item 3 of 4' plan-back
		two_screens "$by" "$waitlist/trace" trace-ac-AC-05 '[data-chain="AC-05"]' '[data-panel=trace-list]' 5 'Criterion 5 of 23' trace-back
		two_screens "$by" "$waitlist/evidence" "evidence-entry-EV-004" "[data-entry-detail=\"$fifth\"]" '[data-panel=evidence-log]' 5 'Entry 5 of 8' evidence-back
		# The row that the view opens beside the list on a desk leads to its screen too.
		two_screens "$by" "$waitlist/evidence" "evidence-entry-EV-008" "[data-entry-detail=\"$newest\"]" '[data-panel=evidence-log]' 1 'Entry 1 of 8' evidence-back
		check '(ids => ids.length > 0 && ids.every(id => id.getBoundingClientRect().height < 20))([...document.querySelectorAll("[data-pill] > code")])' 'No ID breaks inside its pill'
		two_screens "$by" "$waitlist/review" review-rv-EVAL-003 '[data-evaluation="EVAL-003"]' '[data-panel=review-list]' '' '' review-back
		two_screens "$by" "$waitlist/review?group=findings" review-finding-REV-007 '[data-finding-detail="REV-007"]' '[data-panel=review-list]' 9 'Finding 9 of 21' review-back
	done
}

# spots: where the button that hides the list and the arrow to the next row stand on the
# screen, which the reader presses again without looking.
spots() {
	browser eval '["#list-toggle", "[id$=-next]:not([id*=screen])"].map(s => (r => [r.left, r.top].map(Math.round).join())(document.querySelector(s).getBoundingClientRect())).join(" ")'
}
# same_spots <spots> <when>: they still stand there.
same_spots() {
	local now
	now="$(spots)"
	if [ "$now" != "$1" ]; then
		printf '%s: the button and the arrow stand at %s, not at %s.\n' "$2" "$now" "$1" >&2
		exit 1
	fi
}

# On a desk with no room for a list and the whole measure of the text, one button hides the
# list of the Trace, the Evidence and the Review. The detail then takes the page. The line
# of the button and the arrows stays under the tabs either way.
gone='document.querySelector("[data-list-column]").getClientRects().length === 0'
hidden_list() {
	local under='(line => Math.abs(line.top - 1 - parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop)) <= 1)(document.querySelector("[data-head-line]").getBoundingClientRect())'
	local path row shown_at left
	browser set viewport 987 800 >/dev/null
	for path in "trace?ac=AC-05 trace-ac-AC-07" "evidence?entry=EV-004 evidence-entry-EV-002" "review?finding=REV-007 review-finding-REV-009"; do
		row="${path#* }"
		open_page "$orders$waitlist/${path% *}"
		until_true 'document.querySelector("#list-toggle") !== null' 'The detail has the button'
		check 'document.querySelector("#list-toggle").title === "Hide the list" && document.querySelector("[data-at]") === null' 'The button says that it hides the list'
		shown_at="$(spots)"
		browser click '#list-toggle' >/dev/null
		until_true "$gone && document.querySelector('#list-toggle').title === 'Show the list' && document.querySelector('[data-at]') !== null" 'The list hides and the detail says the place of the row'
		same_spots "$shown_at" 'Without the list'
		check '(d => (t => Math.abs(d.left - t.left) <= 1 && Math.abs(d.right - t.right) <= 1)(document.querySelector("nav:has(#tab-overview)").getBoundingClientRect()))(document.querySelector("[data-detail-column]").getBoundingClientRect())' 'The detail takes the width of the tabs'
		check 'document.querySelector("[data-detail-column]").scrollHeight <= document.querySelector("[data-detail-column]").clientHeight' 'The page scrolls, not the detail'
		browser click '[id$=-next]:not([id*=screen])' >/dev/null
		until_true "$gone && document.activeElement.id.endsWith('-next')" 'The next detail opens without the list too'
		same_spots "$shown_at" 'On the next detail'

		# In a long text, the line stays under the tabs, and the next detail opens at its top.
		browser eval '(sheet => { sheet.replaceSync(":has(> [data-head-line]) { min-height: 3000px }"); document.adoptedStyleSheets = [sheet]; scrollTo(0, 700); })(new CSSStyleSheet())' >/dev/null
		until_true "scrollY === 700 && $under" 'The line of the arrows stays under the tabs'
		check '(line => document.elementFromPoint(line.left + 40, line.top - 6).matches("[data-head-line]"))(document.querySelector("[data-head-line]").getBoundingClientRect())' 'The text does not show between the tabs and the line'
		shown_at="$(spots)"
		check '[...document.querySelectorAll("[data-detail-column] :is(a, button)")].filter(part => !part.closest("[data-head-line]")).every(part => { const by = part.getBoundingClientRect(), next = document.querySelector("[id$=-next]:not([id*=screen])").getBoundingClientRect(); if (!by.height) return true; scrollBy(0, by.top - next.top); const hit = document.elementFromPoint((next.left + next.right) / 2, (next.top + next.bottom) / 2); scrollTo(0, 700); return hit.closest("[data-around]") !== null; })' 'No link of the text takes the press on an arrow that it passes under'
		left="$(browser eval 'location.search')"
		browser click '[id$=-next]:not([id*=screen])' >/dev/null
		until_true "JSON.stringify(location.search) !== '$left' && $under && Math.abs(document.querySelector('[data-head-line] + header').getBoundingClientRect().top - document.querySelector('[data-head-line]').getBoundingClientRect().bottom) <= 1" 'The next detail opens at its top, with the line where it was'
		browser back >/dev/null
		until_true "JSON.stringify(location.search) === '$left' && scrollY === 700" 'Back returns to the place in the text'
		browser forward >/dev/null
		until_true "JSON.stringify(location.search) !== '$left'" 'Forward returns to the last detail'

		# The button stays where it is pressed from the middle of a text too.
		browser eval 'scrollTo(0, 700)' >/dev/null
		browser click '#list-toggle' >/dev/null
		until_true "(r => r.height > 0 && r.top >= document.querySelector('nav:has(#tab-overview)').getBoundingClientRect().bottom && r.bottom <= innerHeight)(document.getElementById('$row').getBoundingClientRect()) && document.activeElement.id === 'list-toggle'" 'The list comes back with the chosen row in view'
		same_spots "$shown_at" 'With the list back'

		# Back finds the chosen row of an entry that was left without the list.
		browser back >/dev/null
		until_true "JSON.stringify(location.search) === '$left' && !($gone) && (r => r.top >= document.querySelector('nav:has(#tab-overview)').getBoundingClientRect().bottom && r.bottom <= innerHeight)([...document.querySelectorAll('[data-list-column] li a[data-chosen]')].at(-1).getBoundingClientRect())" 'Back beside the list has the chosen row in view'
	done

	# The focus never stands behind the line of the arrows.
	open_page "$orders$waitlist/trace?ac=AC-05"
	browser click '#list-toggle' >/dev/null
	until_true "$gone" 'The list hides'
	browser eval '(summary => { summary.scrollIntoView(); scrollBy(0, 110); [...document.querySelectorAll("[data-detail-column] :is(a, button)")].find(part => summary.compareDocumentPosition(part) & 4 && !summary.parentElement.contains(part)).focus({ preventScroll: true }); })(document.querySelector("[data-detail-column] summary"))' >/dev/null
	browser press Shift+Tab >/dev/null
	check 'document.activeElement.localName === "summary" && document.activeElement.getBoundingClientRect().top >= document.querySelector("[data-head-line]").getBoundingClientRect().bottom' 'A summary that takes the focus is clear of the line'
	browser click '#list-toggle' >/dev/null
	until_true "!($gone)" 'The list comes back'

	# The choice is kept for the next visit, and only where the widths offer it.
	browser click '#list-toggle' >/dev/null
	until_true "$gone" 'The list hides again'
	open_page "$orders$waitlist/trace"
	until_true "$gone" 'The next visit keeps the choice'
	browser set viewport 1160 800 >/dev/null
	until_true "!($gone) && document.querySelector('#list-toggle') === null" 'A wider window has the list and no button'
	browser set viewport 761 800 >/dev/null
	until_true "$gone && document.querySelector('#list-toggle') !== null" 'The narrowest desk window hides it again'
	browser set viewport 760 800 >/dev/null
	until_true "!($gone) && document.querySelector('#list-toggle') === null" 'A phone screen has the list alone'
	browser set viewport 987 800 >/dev/null
	open_page "$orders$waitlist/plan"
	check "!($gone) && document.querySelector('#list-toggle') === null" 'The Plan keeps its checklist'
	browser eval 'localStorage.removeItem("faber.list")' >/dev/null
}

# go_on <when>: press the button, and the text goes on from the part that was under the line.
go_on() {
	local parts='[...document.querySelectorAll("[data-detail-column] :is(h3, h4, h5, p, li, dd, pre, tr, [data-written])")].filter(p => !p.querySelector("h3, h4, h5, p, li, dd, pre, tr, [data-written]") && p.checkVisibility())'
	local line='(document.querySelector("[data-head-line]").getBoundingClientRect().bottom + 4)'
	browser eval "window.part = $parts.find(p => p.getBoundingClientRect().bottom > $line + 1); window.wasGone = $gone" >/dev/null
	check 'window.part !== undefined' "$1, a part of the text is under the line"
	browser click '#list-toggle' >/dev/null
	until_true "($gone) !== window.wasGone && (r => r.top <= $line + 1 && r.bottom > $line)(window.part.getBoundingClientRect())" "$1, the text goes on from the same part"
}

# What the button leaves as it was: the part being read, the place that each entry of the
# history was left at, and the place of the page while it reads the spec again.
kept_reading() {
	local left bottom
	browser set viewport 987 500 >/dev/null
	open_page "$orders$waitlist/trace?ac=AC-01"
	browser eval 'document.querySelector("[data-detail-column]").scrollTop = 200' >/dev/null
	check 'scrollY === 0 && (line => line.top === document.querySelector("[data-detail-column]").getBoundingClientRect().top + 1 && document.elementFromPoint(line.left + 40, line.bottom - 4).closest("[data-head-line]") !== null)(document.querySelector("[data-head-line]").getBoundingClientRect())' 'Beside the list the line stays at the top of the column'
	go_on 'From the top of the page'
	go_on 'Beside the list again'
	go_on 'With the page under the tabs'

	# A detail opened without the list is at its top beside it.
	browser click '#trace-next' >/dev/null
	until_true 'location.search === "?ac=AC-02"' 'The next criterion opens'
	browser click '#list-toggle' >/dev/null
	until_true "!($gone) && document.querySelector('[data-detail-column]').scrollTop === 0" 'The detail starts at its top, not at the place of the one before'

	# The label of a long account does not stand for its text.
	open_page "$orders$waitlist/review?rv=EVAL-003"
	browser eval '(dds => { const dd = dds.sort((a, b) => b.offsetHeight - a.offsetHeight)[0]; dd.id = "long"; dd.innerHTML = "<p>One of the parts.</p>".repeat(40); document.querySelector("[data-detail-column]").scrollTop = 600; })([...document.querySelectorAll("[data-detail-column] header dd")])' >/dev/null
	go_on 'In a long account'
	check 'window.part.closest("#long") !== null' 'The part being read is one of the account'
	go_on 'In a long account beside the list'

	# Back returns to the place of each entry in the layout it was left in, even when the
	# button was pressed there and nothing scrolled after it.
	browser set viewport 987 800 >/dev/null
	open_page "$orders$waitlist/trace?ac=AC-02"
	browser eval "($gone) || document.querySelector('#list-toggle').click()" >/dev/null
	until_true "$gone" 'The list hides'
	browser eval 'scrollTo(0, 300)' >/dev/null
	browser click '#trace-next' >/dev/null
	until_true 'location.search === "?ac=AC-03"' 'The next criterion opens without the list'
	browser click '#trace-next' >/dev/null
	until_true 'location.search === "?ac=AC-04"' 'And the one after it'
	browser click '#list-toggle' >/dev/null
	until_true "!($gone)" 'The list comes back'
	left="$(browser eval 'scrollY')"
	check "$left > 100" 'The detail stands under the tabs'
	browser click '#trace-next' >/dev/null
	until_true 'location.search === "?ac=AC-05"' 'The next criterion opens beside the list'
	browser back >/dev/null
	until_true "location.search === '?ac=AC-04' && scrollY === $left" 'Back returns to the place left after the press'
	browser click '#list-toggle' >/dev/null
	until_true "$gone" 'The list hides again'
	browser click '#trace-next' >/dev/null
	until_true 'location.search === "?ac=AC-05"' 'The next criterion opens without the list again'
	browser click '#list-toggle' >/dev/null
	until_true "!($gone)" 'The list comes back again'
	browser back >/dev/null
	until_true 'location.search === "?ac=AC-04" && (r => r.top >= document.querySelector("nav:has(#tab-overview)").getBoundingClientRect().bottom && r.bottom <= innerHeight)(document.getElementById("trace-ac-AC-04").getBoundingClientRect())' 'Back to an entry left without the list has the chosen row in view'

	# So does an entry whose choice is the same as in the one before it.
	browser set viewport 987 500 >/dev/null
	open_page "$orders$waitlist/evidence?entry=EV-002&order=oldest"
	browser click '#evidence-entry-EV-001' >/dev/null
	until_true 'location.search.includes("entry=EV-001")' 'The first entry is chosen in the list'
	browser click '#evidence-order' >/dev/null
	until_true 'location.search === "?entry=EV-001"' 'The order changes, and the choice stays'
	browser click '#list-toggle' >/dev/null
	until_true "$gone" 'The list hides in the Evidence'
	browser back >/dev/null
	until_true 'location.search.includes("order=oldest")' 'Back returns to the other order'
	browser click '#list-toggle' >/dev/null
	until_true "!($gone)" 'The list comes back in the Evidence'
	browser forward >/dev/null
	until_true 'location.search === "?entry=EV-001" && scrollY > 0 && (r => r.top >= document.querySelector("nav:has(#tab-overview)").getBoundingClientRect().bottom && r.bottom <= innerHeight)(document.getElementById("evidence-entry-EV-001").getBoundingClientRect())' 'Forward has the row in view, though the choice did not change'

	# A detail comes back at the place it was left, not at the place of the one after it.
	browser set viewport 987 500 >/dev/null
	open_page "$orders$waitlist/trace?ac=AC-01"
	browser click '#trace-next' >/dev/null
	until_true 'location.search === "?ac=AC-02" && document.getElementById("trace-next").href.endsWith("AC-03")' 'The next criterion opens at its top'
	browser eval 'document.querySelector("[data-detail-column]").scrollTop = 150' >/dev/null
	check 'document.querySelector("[data-detail-column]").scrollTop === 150' 'The reader goes on in its detail'
	browser back >/dev/null
	until_true 'location.search === "?ac=AC-01" && document.querySelector("[data-detail-column]").scrollTop === 0' 'Back has the detail before at its top'
	browser forward >/dev/null
	until_true 'location.search === "?ac=AC-02" && document.querySelector("[data-detail-column]").scrollTop === 150' 'Forward returns to the place in the detail'

	# A row that the window cuts, chosen with the page at its top, leaves it there on Back.
	browser set viewport 1400 800 >/dev/null
	open_page "$orders$waitlist/trace?ac=AC-01"
	bottom="$(browser eval 'Math.round(document.getElementById("trace-ac-AC-06").getBoundingClientRect().bottom + scrollY)')"
	browser set viewport 1400 "$((bottom - 20))" >/dev/null
	open_page "$orders$waitlist/trace"
	browser eval 'scrollTo(0, 0); document.getElementById("trace-ac-AC-06").click()' >/dev/null
	until_true 'location.search === "?ac=AC-06" && scrollY === 0 && document.getElementById("trace-ac-AC-06").getBoundingClientRect().bottom > innerHeight' 'The cut row is chosen'
	browser eval 'document.getElementById("trace-next").click()' >/dev/null
	until_true 'location.search === "?ac=AC-07"' 'The next criterion opens'
	browser back >/dev/null
	until_true 'location.search === "?ac=AC-06"' 'Back returns to the cut row'
	browser wait 300 >/dev/null
	check 'scrollY === 0' 'The page stays at its top'

	# The page stays where the reader is when the interface reads the spec again.
	browser set viewport 1400 400 >/dev/null
	open_page "$orders$waitlist/trace?ac=AC-07"
	until_true 'scrollY > 150' 'The chosen row is brought into view under the tabs'
	browser click '#trace-next' >/dev/null
	until_true 'location.search === "?ac=AC-08"' 'The next criterion opens on a wide desk'
	browser eval 'scrollTo(0, 9999)' >/dev/null
	left="$(browser eval 'scrollY')"
	check 'document.getElementById("trace-ac-AC-08").getBoundingClientRect().bottom < 0' 'The reader leaves the chosen row behind'
	# A reading stays fresh for a second: the window gets the attention back after it.
	browser wait 1100 >/dev/null
	browser eval 'performance.clearResourceTimings(); window.dispatchEvent(new Event("focus"))' >/dev/null
	until_true "performance.getEntriesByType('resource').some(asked => asked.name.endsWith('/api$waitlist'))" 'The interface reads the spec again'
	browser wait 300 >/dev/null
	check "scrollY === $left" 'The page stays where the reader is'
}

# AC-12: the Trace, the Evidence and the Review start at most 180 px from the top at
# 1366 × 768, and at most 200 px at both phone sizes, as a list and as a detail.
views_start() {
	local size path entry
	entry=EV-003
	browser set viewport 1366 768 >/dev/null
	starts_by 180 "$waitlist/trace?ac=AC-08"
	starts_by 180 "$waitlist/evidence?entry=$entry"
	starts_by 180 "$waitlist/review?finding=REV-019"
	for size in "360 640" "390 844"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		for path in trace "trace?ac=AC-08" evidence "evidence?entry=$entry" review "review?finding=REV-019"; do
			starts_by 200 "$waitlist/$path"
		done
	done
}

# --- The interface as a whole ----------------------------------------------------------

# The marks of the states on a page: each mark with the tone of the ink it draws, read from
# the color itself, its icon, its word and the contrast of its ink on its ground. A mark
# whose word is no known state, or whose tone or icon is another, is a problem. Read again
# under a sheet of the test that takes every color away, each mark must still draw its icon
# and carry its word.
cat >"$work/marks.js" <<'JS'
() => {
  // Only a result and a verdict have a color. A record Faber cannot read is a fault.
  const look = {
    Passed: ["green", "circle-check"], "verdict approved": ["green", "circle-check"], Carried: ["none", "check"],
    Failed: ["red", "circle-x"], "verdict blocked": ["red", "ban"], "verdict changes requested": ["amber", "rotate-ccw"],
    invalid: ["red", "circle-x"], unreadable: ["red", "triangle-alert"],
    recognized: ["none", "check"], marked: ["none", "check"],
    reopened: ["none", "rotate-ccw"],
    Deferred: ["none", "clock"], partial: ["none", "clock"], waiting: ["none", "clock"],
    Missing: ["amber", "triangle-alert"], open: ["none", "circle"],
    absent: ["none", "circle"], unrecognized: ["none", "circle"], approved: ["none", "check"],
  };
  // The word of an entry of the evidence has a color only when it takes a mark away.
  for (const [word, icon] of Object.entries({ Done: "check", Passed: "check", Lifted: "check", Limit: "triangle-alert", Observed: "eye", Archived: "file-text", Corrects: "rotate-ccw", "Also reopened": "rotate-ccw" })) look[`entry ${word}`] = ["none", icon];
  look["entry Reopened"] = ["amber", "rotate-ccw"];
  look["entry Failed"] = ["amber", "circle-x"];
  // A severity is its word alone, and a finding that is resolved takes its color away.
  const words = { blocker: "red", major: "amber", minor: "none", suggestion: "none" };
  const wordOf = (el) => el.dataset.severity;
  const lookOf = (m) => (m.alone ? words[m.word] && [m.resolved ? "none" : words[m.word], ""] : look[m.word]);
  const probe = (value) => {
    const span = document.createElement("span");
    span.style.color = value;
    document.body.append(span);
    const color = getComputedStyle(span).color;
    span.remove();
    return color;
  };
  const inks = Object.fromEntries(["green", "amber", "red"].map((tone) => [probe(`var(--color-${tone}-ink)`), tone]));
  for (const text of ["ink", "muted"]) inks[probe(`var(--color-${text})`)] = "none";
  const rgb = (color) => (color.match(/[\d.]+/g) ?? []).map(Number);
  const opaque = (color) => (c => c.length === 3 || (c.length === 4 && c[3] > 0))(rgb(color));
  const ground = (el) => {
    for (let e = el; e; e = e.parentElement) {
      const color = getComputedStyle(e).backgroundColor;
      if (opaque(color)) return color;
    }
    return getComputedStyle(document.body).backgroundColor;
  };
  const luminance = (color) => {
    const [r, g, b] = rgb(color).map((v) => (v /= 255) <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4);
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
  };
  const contrast = (a, b) => (l => (Math.max(...l) + 0.05) / (Math.min(...l) + 0.05))([luminance(a), luminance(b)]);
  const read = () => {
    const marks = [];
    const add = (el, word, inkOf, alone = false) => {
      if (el.getClientRects().length === 0) return;
      const ink = getComputedStyle(inkOf).color;
      const icon = el.querySelector("svg[data-icon]");
      const drawn = alone || icon !== null && icon.getClientRects().length > 0 && contrast(getComputedStyle(icon).color, ground(icon)) >= 3;
      marks.push({ word, alone, resolved: alone && el.dataset.severity !== undefined && el.dataset.tone === "grey", tone: inks[ink] ?? ink, icon: icon?.dataset.icon ?? "", drawn, text: el.textContent.trim(), contrast: contrast(ink, ground(inkOf)) });
    };
    for (const el of document.querySelectorAll("[data-tone]:not([data-notice], [data-standing], [data-state], [data-record]), [data-criterion] [data-result]")) add(el, wordOf(el) ?? (el.closest("[data-item-entry]") ? `entry ${el.dataset.token}` : el.closest("[data-verdict]") ? `verdict ${el.dataset.token}` : el.dataset.token ?? el.dataset.result), el, wordOf(el) !== undefined);
    // The words of an entry share one icon, whose ink is the one of what the entry did.
    for (const el of document.querySelectorAll("[data-entry-words]")) add(el, `entry ${el.dataset.entryWords.split(",").find((w) => w === "Reopened" || w === "Failed") ?? el.dataset.entryWords.split(",")[0]}`, el.firstElementChild);
    for (const el of document.querySelectorAll("[data-record]")) add(el, el.dataset.recordState, el);
    for (const el of document.querySelectorAll("[data-state], [data-item-state]")) add(el, el.dataset.state ?? el.dataset.itemState, el);
    return marks;
  };
  const marks = read();
  // A notice and the standing of the spec tell no state, but their ink stands on
  // their ground as clearly, and so do the words of an entry beside their icon.
  const faint = [...document.querySelectorAll("[data-notice], [data-standing], [data-entry-words]")].filter((el) => el.getClientRects().length > 0 && contrast(getComputedStyle(el).color, ground(el)) < 4.5);
  const plain = new CSSStyleSheet();
  plain.replaceSync("*, *::before, *::after { color: CanvasText !important; background: Canvas !important; border-color: CanvasText !important; }");
  document.adoptedStyleSheets = [...document.adoptedStyleSheets, plain];
  const colorless = read();
  document.adoptedStyleSheets = document.adoptedStyleSheets.filter((sheet) => sheet !== plain);
  const problems = marks.filter((m) => !lookOf(m) || lookOf(m)[0] !== m.tone || lookOf(m)[1] !== m.icon || m.contrast < 4.5)
    .map((m) => `${m.word} is ${m.tone} with ${m.icon || "no icon"} at ${m.contrast.toFixed(2)} to 1`)
    .concat(marks.filter((m) => (m.alone || m.word.startsWith("verdict ")) && /^[a-z]/.test(m.text)).map((m) => `Unlabelled state ${m.word}`))
    .concat(faint.map((el) => `${el.textContent.trim().slice(0, 40)} stands at ${contrast(getComputedStyle(el).color, ground(el)).toFixed(2)} to 1`))
    .concat(colorless.length !== marks.length ? [`${marks.length} marks with their colors, ${colorless.length} without`] : [])
    .concat(colorless.filter((m) => !lookOf(m) || lookOf(m)[1] !== m.icon || !m.drawn || m.text === "").map((m) => `${m.word} without its colors draws ${m.drawn ? m.icon : "no icon"} and says "${m.text}"`));
  return JSON.stringify({ problems: [...new Set(problems)], seen: [...new Set(marks.map((m) => m.word + " " + m.tone + (m.alone ? " alone" : "")))] });
}
JS

# AC-21: every state of the spec that uses them all, in each view and in both themes, has
# its tone, its word and its icon if it has one, with its ink at 4.5 to 1 on its ground at
# least, and keeps its icon and its word with the colors taken away. Failed and Deferred
# never share a tone.
every_state_marks() {
	local theme path read seen="" reopened all
	reopened=EV-002
	browser set viewport 1440 900 >/dev/null
	for theme in light dark; do
		browser set media "$theme" >/dev/null
		for path in "/" "$every" "$every/read/requirements" "$every/read/review" "$every/plan?m=M01&item=M01.TASK02" "$every/plan?m=M01&item=M01.CLOSE01" "$every/trace?ac=AC-01" "$every/trace?ac=AC-02" "$every/trace?ac=AC-03" "$every/trace?ac=AC-04" "$every/evidence?entry=$reopened" "$every/review?rv=EVAL-001" "$every/review?rv=EVAL-002" "$every/review?rv=EVAL-003" "$every/review?finding=REV-002" "$every/review?finding=REV-003" "$every/review?finding=REV-004"; do
			open_page "$orders$path"
			check "document.documentElement.dataset.theme === undefined && matchMedia('(prefers-color-scheme: dark)').matches === ('$theme' === 'dark')" "The page follows the $theme theme of the system"
			read="$(browser eval "($(cat "$work/marks.js"))()" | python3 -c 'import json, sys; print(json.loads(sys.stdin.read()))')"
			if [ "$(python3 -c 'import json, sys; print(len(json.loads(sys.argv[1])["problems"]))' "$read")" != 0 ]; then
				printf 'In the %s theme, on %s: %s\n' "$theme" "$path" "$(python3 -c 'import json, sys; print(" | ".join(json.loads(sys.argv[1])["problems"]))' "$read")" >&2
				exit 1
			fi
			seen+="$(python3 -c 'import json, sys; print("\n".join(json.loads(sys.argv[1])["seen"]))' "$read")"$'\n'
		done
	done
	browser set media light >/dev/null
	all="$(sort -u <<<"$seen" | sed '/^$/d')"
	for state in 'Passed green' Carried Failed Missing Deferred 'verdict approved' 'verdict changes requested' 'verdict blocked' 'blocker red' 'major amber' minor suggestion approved marked open reopened waiting 'entry Done none' 'entry Reopened amber'; do
		if ! grep -qE "^$state( |\$)" <<<"$all"; then
			printf 'No view showed the state %s.\n' "$state" >&2
			exit 1
		fi
	done
	if [ "$(grep -E '^(Failed|Deferred) ' <<<"$all" | cut -d' ' -f2 | sort -u | wc -l)" != 2 ]; then
		printf 'Failed and Deferred share a tone: %s\n' "$(grep -E '^(Failed|Deferred) ' <<<"$all" | paste -sd,)" >&2
		exit 1
	fi
}

# The look of the chosen element, its ground and its ink, and every element of the page
# that has a colored border on some edges and not the others, the current tab of the views
# and the one of the head of a list aside.
cat >"$work/look.js" <<'JS'
(selector) => {
  const chosen = document.querySelector(selector);
  if (chosen === null || !chosen.hasAttribute("data-chosen")) return "not chosen: " + selector;
  const probe = (value) => {
    const span = document.createElement("span");
    span.style.color = value;
    document.body.append(span);
    const color = getComputedStyle(span).color;
    span.remove();
    return color;
  };
  const line = probe("var(--color-line)");
  const clear = (color) => /^rgba\(.*, 0\)$/.test(color);
  const edges = [];
  for (const el of document.querySelectorAll("body *")) {
    if (el.getClientRects().length === 0 || el.matches("nav:has(#tab-overview) [aria-current=page], [data-segments] [aria-current]")) continue;
    const s = getComputedStyle(el);
    const colored = ["Top", "Right", "Bottom", "Left"].filter((e) => parseFloat(s[`border${e}Width`]) > 0 && s[`border${e}Style`] !== "none" && !clear(s[`border${e}Color`]) && s[`border${e}Color`] !== line);
    if (colored.length > 0 && colored.length < 4) edges.push((el.id || el.tagName.toLowerCase()) + " " + colored.join("+"));
  }
  const tabs = document.querySelectorAll("nav:has(#tab-overview) [aria-current=page]");
  const t = tabs.length === 1 && getComputedStyle(tabs[0]);
  const underlined = document.querySelector("#tab-overview") === null || (t !== false && clear(t.backgroundColor) && parseFloat(t.borderBottomWidth) >= 2 && t.borderBottomColor === probe("var(--color-blue-ink)"));
  const c = getComputedStyle(chosen);
  return [c.backgroundColor, c.color, underlined ? "underlined" : "not one current tab with an underline and no ground", edges.join(" | ") || "no edge"].join(" ; ");
}
JS

# AC-22: the seven chosen elements at 1440 px and the chosen theme have one ground and one
# ink, the blue ones of FR-21, the current tab an underline and no ground, and no element a
# colored border on one edge alone.
one_selection() {
	local entry rv first="" selection page look blue
	entry=EV-001
	rv=EVAL-001
	browser set viewport 1440 900 >/dev/null
	open_page "$orders$busy"
	browser click 'header a[href^="/"]' >/dev/null
	until_true 'location.pathname === "/" && document.querySelector("[data-spec][data-chosen]") !== null' 'The list marks the spec the reader comes back from'
	for selection in \
		"|[data-spec=\"2026-12/15-check-busy-orders\"]" \
		"$busy/plan?m=M02|#plan-m-M02" \
		"$busy/plan?m=M02&item=M02.VAL02|[id=\"plan-item-M02.VAL02\"]" \
		"$busy/evidence?entry=$entry|#evidence-entry-$entry" \
		"$busy/trace?ac=AC-02|#trace-ac-AC-02" \
		"$busy/review?rv=$rv|#review-rv-EVAL-001" \
		"$busy/plan?m=M02&filter=open|[data-filter=open]"; do
		page="${selection%%|*}"
		[ -n "$page" ] && open_page "$orders$page"
		look="$(browser eval "($(cat "$work/look.js"))($(python3 -c 'import json, sys; print(json.dumps(sys.argv[1]))' "${selection#*|}"))" | python3 -c 'import json, sys; print(json.loads(sys.stdin.read()))')"
		if [ "${look##*; }" != "no edge" ] || [[ "$look" != *"; underlined ; "* ]]; then
			printf 'On %s: %s\n' "${page:-the list}" "$look" >&2
			exit 1
		fi
		first="${first:-${look%% ; underlined*}}"
		if [ "${look%% ; underlined*}" != "$first" ]; then
			printf 'The chosen %s has the ground and ink %s, not %s.\n' "${selection#*|}" "${look%% ; underlined*}" "$first" >&2
			exit 1
		fi
	done
	# FR-21: the ground and the ink are the blue of the palette.
	blue="$(browser eval '(p => { p.style.backgroundColor = "var(--color-blue-ground)"; p.style.color = "var(--color-blue-ink)"; document.body.append(p); const s = getComputedStyle(p), blue = s.backgroundColor + " ; " + s.color; p.remove(); return blue; })(document.createElement("div"))' | python3 -c 'import json, sys; print(json.loads(sys.stdin.read()))')"
	if [ "$first" != "$blue" ]; then
		printf 'A selection has the ground and ink %s, not %s, the blue of the palette.\n' "$first" "$blue" >&2
		exit 1
	fi
	# The choice of a theme is a selection too.
	browser click 'button[popovertarget="theme-menu"]' >/dev/null
	until_true 'document.querySelector("#theme-menu").matches(":popover-open")' 'Theme opens its menu'
	look="$(browser eval "($(cat "$work/look.js"))('#theme-menu [data-chosen]')" | python3 -c 'import json, sys; print(json.loads(sys.stdin.read()))')"
	browser press Escape >/dev/null
	if [ "${look%% ; underlined*}" != "$first" ]; then
		printf 'The chosen theme has the ground and ink %s, not %s.\n' "${look%% ; underlined*}" "$first" >&2
		exit 1
	fi
}

# focus_shown: the focus is on a control, drawn with its ring, and the whole ring is inside
# the screen and clear of the bar of the views when that bar is fixed below.
focus_shown() {
	check '(a => (bar => (s => a !== document.body && a.matches(":focus-visible") && s.outlineStyle !== "none" && parseFloat(s.outlineWidth) >= 2 && (ring => (r => r.top - ring >= 0 && r.left - ring >= 0 && r.right + ring <= innerWidth && r.bottom + ring <= 0.5 + (bar.contains(a) || getComputedStyle(bar).position !== "fixed" ? innerHeight : bar.getBoundingClientRect().top))(a.getBoundingClientRect()))(parseFloat(s.outlineWidth) + parseFloat(s.outlineOffset)))(getComputedStyle(a)))(document.querySelector("nav:has(#tab-overview)") ?? document.body))(document.activeElement)' "The focus and its ring are inside the screen at $(browser eval 'document.activeElement.id || document.activeElement.tagName')"
}

# tab_to <id> <most> [key]: Tab, or the key given, moves the focus, visible at every step,
# until it reaches the id.
tab_to() {
	local _
	for _ in $(seq 1 "$2"); do
		browser press "${3:-Tab}" >/dev/null
		focus_shown
		[ "$(browser eval 'document.activeElement.id')" = "\"$1\"" ] && return 0
	done
	printf '%s did not reach %s in %s steps.\n' "${3:-Tab}" "$1" "$2" >&2
	exit 1
}

# AC-27: with the keyboard alone, open a spec from the list, move through the six tabs in
# their order, choose a milestone and an item, open the trace of its criterion and return,
# with the focus visible at every step. A view that opens gives the focus to its title, just
# under the tabs, so Shift+Tab reaches them. Back is the one of the browser, a key the
# browser keeps for itself.
keyboard_path() {
	local size view
	for size in "1366 768" "360 640"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		open_page "$orders/"
		tab_to "spec-2026-12/15-check-busy-orders" 20
		browser press Enter >/dev/null
		until_true "location.pathname === '$busy' && document.activeElement.id === 'view-title'" 'Enter opens the spec with the focus on its title'
		tab_to tab-overview 10 Shift+Tab
		for view in read plan trace evidence review; do
			browser press Tab >/dev/null
			focus_shown
			check "document.activeElement.id === 'tab-$view'" "Tab moves to the tab of $view next"
		done
		for view in evidence trace plan; do
			browser press Shift+Tab >/dev/null
			focus_shown
			check "document.activeElement.id === 'tab-$view'" "Shift+Tab moves back to the tab of $view"
		done
		browser press Enter >/dev/null
		until_true "location.pathname === '$busy/plan'" 'Enter opens the Plan'
		if [ "$size" = "1366 768" ]; then
			tab_to plan-m-M02 30
		else
			tab_to plan-m-selector 30
			browser press Enter >/dev/null
			until_true 'document.querySelector("#milestone-menu").matches(":popover-open")' 'Enter opens the milestones'
			check '(r => r.left >= 0 && r.right <= innerWidth && r.top >= 0 && r.bottom <= innerHeight)(document.querySelector("#milestone-menu").getBoundingClientRect())' 'The milestones open inside the screen'
			tab_to plan-pick-M02 5
		fi
		browser press Enter >/dev/null
		until_true "location.search === '?m=M02'" 'Enter chooses the milestone'
		tab_to plan-item-M02.VAL02 30
		browser press Enter >/dev/null
		until_true "location.search === '?m=M02&item=M02.VAL02'" 'Enter chooses the item'
		tab_to plan-trace-AC-02 30
		browser press Enter >/dev/null
		until_true "location.pathname === '$busy/trace' && location.search === '?ac=AC-02'" 'Enter opens the trace of AC-02'
		browser press Tab >/dev/null
		focus_shown
		browser back >/dev/null
		until_true "location.search === '?m=M02&item=M02.VAL02' && document.activeElement.id === 'plan-trace-AC-02'" 'Back returns to the item with the focus on the way to the trace'
		focus_shown
	done
}

# current_filter <selector>: the choice the reader sees is also the only link marked
# current in its group, even when All leads to the same path with one less search key.
current_filter() {
	check "(link => link.matches('[data-chosen][aria-current]') && link.closest('[role=group]').querySelectorAll('[aria-current]').length === 1)(document.querySelector('$1'))" "Only $1 is current in its filter"
}

# A selected row and a second filter keep the current choice of each group. Changing
# width can hide a control that Back would focus. A stale finding in the address must
# leave an evaluation the reader can still navigate on a phone.
selection_controls() {
	local entry top
	entry=EV-003
	browser set viewport 1366 768 >/dev/null
	open_page "$orders$waitlist/evidence?group=M02&action=Reopened&entry=$entry"
	check '[...document.querySelectorAll("#evidence-milestones [aria-current]")].map(c => c.id).join() === "evidence-group-M02" && document.querySelector("#evidence-group-M02").matches("[data-chosen]") && document.querySelector("#evidence-milestone").textContent.includes("M02")' 'Only M02 is current among the milestones, and its button names it'
	check '[...document.querySelectorAll("[data-segments=action] [aria-current]")].map(c => c.dataset.action).join() === "Reopened"' 'Only Reopened is current among the words'
	# A key pressed on the order, or on an arrow, leaves the focus there: from the entry the
	# view opened, and at the end of the list too.
	open_page "$orders$waitlist/evidence"
	browser focus '#evidence-next' >/dev/null
	browser press Enter >/dev/null
	until_true 'location.search.startsWith("?entry=") && document.activeElement.id === "evidence-next"' 'The arrow that leaves the entry the view opened keeps the focus'
	focus_shown
	browser focus '#evidence-order' >/dev/null
	browser press Enter >/dev/null
	until_true 'location.search.includes("order=oldest") && document.activeElement.id === "evidence-order"' 'The order keeps the focus'
	open_page "$orders$waitlist/evidence?entry=EV-002"
	browser focus '#evidence-next' >/dev/null
	browser press Enter >/dev/null
	until_true 'location.search === "?entry=EV-001" && document.activeElement.id === "evidence-next" && document.activeElement.ariaDisabled === "true"' 'The arrow keeps the focus at the end of the list'
	focus_shown
	# With the page at its top, bringing a row up would move the detail. The arrow that the
	# mouse presses stays under it, and the next press leads to the next entry.
	browser set viewport 1366 420 >/dev/null
	open_page "$orders$waitlist/evidence"
	top="$(browser eval 'document.querySelector("#evidence-next").getBoundingClientRect().top')"
	for entry in 2 3 4 5; do
		browser click '#evidence-next' >/dev/null
		until_true "document.querySelectorAll('[data-log] [data-entry]')[$((entry-1))].hasAttribute('data-chosen')" "Press $((entry-1)) of the arrow opens entry $entry of the list"
		browser wait 100 >/dev/null
		check "document.querySelector('#evidence-next').getBoundingClientRect().top === $top" 'The arrow stays under the mouse'
	done
	check '(row => row.getBoundingClientRect().top > innerHeight)(document.querySelector("[data-log] [data-chosen]"))' 'The row of the entry is below the screen'
	# A link of an entry to another one leaves the focus on the title of that one.
	browser set viewport 1366 768 >/dev/null
	open_page "$orders$waitlist/evidence?entry=EV-002"
	browser focus '[data-step=later] a' >/dev/null
	browser press Enter >/dev/null
	until_true 'location.search !== "?entry=EV-002" && document.activeElement.id === "evidence-entry" && (r => r.top >= 0 && r.bottom <= innerHeight)(document.activeElement.getBoundingClientRect())' 'The focus is on the title of the entry that opened'
	# The menu of milestones closes when the focus leaves it or its button, so it covers no row.
	browser focus '#evidence-milestone' >/dev/null
	browser press Enter >/dev/null
	until_true 'document.querySelector("#evidence-milestones").matches(":popover-open")' 'Enter opens the milestones'
	browser eval '[...document.querySelectorAll("#evidence-milestones a")].at(-1).focus()' >/dev/null
	browser press Tab >/dev/null
	until_true '!document.querySelector("#evidence-milestones").matches(":popover-open") && document.activeElement !== document.body' 'The menu closes when Tab leaves it'
	focus_shown
	browser focus '#evidence-milestone' >/dev/null
	browser press Enter >/dev/null
	until_true 'document.querySelector("#evidence-milestones").matches(":popover-open")' 'Enter opens the milestones again'
	browser press Shift+Tab >/dev/null
	until_true '!document.querySelector("#evidence-milestones").matches(":popover-open") && document.activeElement.matches("[data-segments=action] a")' 'The menu closes when Shift+Tab leaves its button'
	open_page "$orders$busy/trace?ac=AC-02&filter=failing"
	current_filter '#trace-filter-failing'
	# What to trace is chosen in the head of the list, in parts of one size, and the
	# choice that was pressed keeps the focus.
	check '(choices => choices.length > 1 && choices.every(c => Math.abs(c.getBoundingClientRect().width - choices[0].getBoundingClientRect().width) < 1 && c.scrollWidth <= c.clientWidth))([...document.querySelectorAll("[data-panel=trace-list] [data-segments=kind] a")])' 'Every kind to trace has the same width and is whole'
	browser focus '#trace-show-impacts' >/dev/null
	browser press Enter >/dev/null
	until_true 'location.search === "?group=impacts" && document.querySelector("#trace-list").textContent === "Impacts" && document.activeElement.id === "trace-show-impacts" && document.querySelectorAll("[data-segments=kind] [aria-current]").length === 1' 'The kind that was chosen is the only one marked and keeps the focus'
	focus_shown
	# In a long list the view opens a criterion that is out of sight. The choice that led
	# there stays on the screen, level with the ID of the thread beside it.
	browser set viewport 1366 360 >/dev/null
	open_page "$orders$long/trace?group=impacts"
	browser focus '#trace-show-criteria' >/dev/null
	top="$(browser eval 'document.activeElement.getBoundingClientRect().top')"
	browser press Enter >/dev/null
	until_true 'document.querySelector("[data-criterion][data-chosen=first]") && document.querySelector("[data-criterion][data-chosen=first]").getBoundingClientRect().top > innerHeight' 'Criteria opens a row below the screen'
	check "document.activeElement.id === 'trace-show-criteria' && document.activeElement.getBoundingClientRect().top === $top" 'The kind that was pressed stays in its place'
	focus_shown
	check '(middle => Math.abs(middle("#trace-show-criteria > span") - middle("#trace-thread [data-pill]")) < 1)(selector => (r => r.top + r.height / 2)(document.querySelector(selector).getBoundingClientRect()))' 'The kinds stand level with the ID of the thread'
	browser set viewport 1366 768 >/dev/null
	open_page "$orders$busy/plan?m=M02&item=M02.VAL02&filter=open"
	current_filter '#plan-filter-open'
	choose plan-m-M01 0
	browser set viewport 1024 768 >/dev/null
	browser back >/dev/null
	until_true 'document.querySelector("#plan-m-M02").hasAttribute("data-chosen") && document.activeElement.id === "view-title"' 'Back gives focus to the view title when the index is now hidden'
	check '(button => button.getClientRects().length > 0 && button.innerText.match(/M02.*Show them/s) && button.ariaDescribedByElements.map(e => e.innerText).join(" ").includes("4 of 7 marked"))(document.querySelector("#plan-m-selector"))' 'The selector names the chosen milestone and is described by its progress'

	browser set viewport 390 844 >/dev/null
	open_page "$orders$waitlist/review?finding=REV-099"
	check "document.querySelector('[data-notice]')?.textContent.includes('REV-099') && document.querySelector('#review-show-evaluations').getClientRects().length > 0 && document.querySelector('#review-finding-REV-007').getClientRects().length > 0" 'The notice about REV-099 leaves the list of the findings available'
	open_page "$orders$waitlist/review?finding=REV-001"
	check "document.querySelector('[data-notice]') === null && document.querySelector('[data-finding-detail=REV-001]').getClientRects().length > 0" 'A finding that an evaluation resolved opens'
	browser click '#review-back' >/dev/null
	until_true "document.querySelector('#review-show-evaluations').getClientRects().length > 0 && document.querySelector('#review-finding-REV-007').getClientRects().length > 0" 'The way back shows the list of the findings'
	browser click '#review-show-evaluations' >/dev/null
	until_true "location.search === '' && document.querySelector('[data-evaluation-row]')?.getClientRects().length > 0" 'The choice of the evaluations shows their list'
}

# AC-24: each of the six views at both phone sizes and in a narrow window: the bar of the
# views and the time of the last reading on the screen, every control of 44 by 44 px,
# nothing that scrolls sideways, the heading of every panel whole, and every fact of an
# entry of the evidence whole inside its row. A review with one evaluation shows its
# account over what it judged.
six_views() {
	local size path
	for size in "360 640" "390 844" "720 900"; do
		# shellcheck disable=SC2086
		browser set viewport $size >/dev/null
		for path in "" "/read/requirements" "/plan?m=M02" "/plan?m=M02&item=M02.VAL02" "/trace" "/trace?ac=AC-02" "/evidence" "/review" "/review?finding=REV-001"; do
			open_page "$orders$busy$path"
			check '(bar => [...bar.querySelectorAll("[data-view]")].length === 6 && (r => r.top >= 0 && r.bottom <= innerHeight)(bar.getBoundingClientRect()))(document.querySelector("nav:has(#tab-overview)"))' "The bar of the six views is on the screen of $path"
			check '(t => t !== null && t.getClientRects().length > 0 && (r => r.top >= 0 && r.bottom <= innerHeight)(t.getBoundingClientRect()))(document.querySelector("[data-read-at]"))' "The time of the last reading is visible on $path"
			on_a_phone_screen
			check '[...document.querySelectorAll("[data-head] h3 > span:first-child")].every(s => s.getClientRects().length === 0 || s.scrollWidth <= s.clientWidth + 1)' "The heading of every panel is whole on $path"
			check '[...document.querySelectorAll("[data-log] [data-entry]")].every(row => (box => [...row.children].every(c => c.getClientRects().length === 0 || (r => r.left >= box.left && r.right <= box.right && c.scrollWidth <= c.clientWidth + 1)(c.getBoundingClientRect())))(row.getBoundingClientRect()))' "Every fact of an entry is whole inside its row on $path"
		done
		open_page "$orders$dense/review"
		check '((account, judged) => account.bottom <= judged.top && judged.height > 0)(...["review-list", "review-judged"].map(p => document.querySelector(`[data-panel=${p}]`).getBoundingClientRect()))' 'The only evaluation shows its account over what it judged'
		on_a_phone_screen
	done
}

# NFR-09: nothing on a page moves on its own, and under reduced motion no transition or
# animation is left.
still() {
	local motion path
	browser set viewport 1440 900 >/dev/null
	for motion in "" reduced-motion; do
		# shellcheck disable=SC2086
		browser set media light $motion >/dev/null
		for path in "/" "$busy" "$busy/read/requirements" "$busy/plan?m=M02&item=M02.VAL02" "$busy/trace?ac=AC-02" "$busy/evidence" "$busy/review"; do
			open_page "$orders$path"
			check 'document.getAnimations().length === 0' "Nothing on $path moves on its own"
			[ -z "$motion" ] && continue
			check '[...document.querySelectorAll("*")].every(e => (s => s.transitionDuration.split(",").every(d => parseFloat(d) === 0) && s.animationName === "none")(getComputedStyle(e)))' "Under reduced motion no transition or animation is left on $path"
		done
	done
	browser set media light >/dev/null
}

run served
run list
run filter
run spec_table
run select_controls
run empty_project
run project_bar
run theme
run start
run overview
run marks
run standing
run addresses
run read_record
run read_examples
run read_scope
run read_research
run read_impacts
run read_impact_states
run read_scope_tables
run read_choices
run read_choice_history
run reading_column
run requirement_navigation
run structured_criteria
run criterion_navigation
run record_links
run reading_sections
run diagrams
run locks
run sources
run kept_records
run language
run hostile
run outage
run dense
run phone_item
run read_again
run plan_start
run trace_chain
run evidence_filters
run review_groups
run detail_screens
run hidden_list
run kept_reading
run views_start
run every_state_marks
run one_selection
run keyboard_path
run selection_controls
run six_views
run still
run desk

if [ "$ran" -eq 0 ]; then
	printf 'No check is named %s.\n' "${CHECK:-}" >&2
	exit 1
fi
printf 'The interface passed %d checks in a browser.\n' "$ran"
