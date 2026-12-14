#!/usr/bin/env bash
# Keep one issue in step with the weekly comparison of versions. The workflow
# .github/workflows/versions.yml passes the exit code of the comparison and the file of its
# report. On 1 an entry is behind: the issue is opened, or its body replaced. On 0 every
# entry is current, held or floating: an open issue is closed. Any other code means the
# comparison is not whole, and missing data must neither open nor close the issue, so
# nothing changes and the run fails.
set -euo pipefail

code="$1"
report="$2"
title="Versions behind the latest stable"
run="${GITHUB_SERVER_URL:-https://github.com}/${GITHUB_REPOSITORY:-}/actions/runs/${GITHUB_RUN_ID:-}"
today="$(date -u +%F)"

case "$code" in
0 | 1) ;;
*)
	printf 'The comparison exited %s: it is not whole, so the issue stays as it is.\n' "$code" >&2
	exit 1
	;;
esac

# The open issues are listed, not searched: the search index can lag behind an issue
# opened a moment before, and a second issue would follow.
issue="$(gh issue list --state open --limit 1000 --json number,title \
	--jq ".[] | select(.title == \"$title\") | .number" | head -n 1)"

if [ "$code" = 0 ]; then
	if [ -n "$issue" ]; then
		gh issue close "$issue" --comment "Every entry is current, held or floating on $today. Run: $run"
	fi
	exit 0
fi

body="$(mktemp)"
trap 'rm -f "$body"' EXIT
{
	printf 'The weekly comparison found an entry behind on %s. Move it, or hold it with a reason and a date in %s. A release pull request cannot merge until then.\n\n' "$today" "\`internal/versions/inventory.go\`"
	printf '```text\n'
	cat "$report"
	printf '```\n\nRun: %s\n' "$run"
} >"$body"

if [ -n "$issue" ]; then
	gh issue edit "$issue" --body-file "$body"
else
	gh issue create --title "$title" --body-file "$body"
fi
