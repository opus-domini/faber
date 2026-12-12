#!/usr/bin/env bash
# Run the same documented first build as a user, including the actual SPA.
set -euo pipefail

binary="$1"
if [[ "$binary" != /* ]]; then
	binary="$PWD/$binary"
fi
mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/generated.XXXXXXXX")"
trap 'rm -rf "$work"' EXIT
cd "$work"

check_project() {
	local name="$1"
	shift
	"$binary" new "$name" --git-init=false "$@"
	"$binary" check "$name"
	make -C "$name" tidy ci-fast
}

check_project health
check_project standalone --storage
check_project pg-job --daemon --storage postgres
check_project cobra --cli --api --storage
check_project time --web --daemon --omarchy --storage --specs-lang pt-BR
test -s time/internal/ui/dist/index.html
test -d time/internal/ui/dist/assets
