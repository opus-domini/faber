#!/usr/bin/env bash
# Use immutable source revisions so a changed tag cannot change the baseline.
set -euo pipefail

mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/upgrade.XXXXXXXX")"
trap 'rm -rf "$work"' EXIT
candidate="$work/current/faber"
make build BIN_DIR="$work/current" VERSION=1.0.0-test.1
make build BIN_DIR="$work/older" VERSION=0.1.2

expect_refusal() {
	local reason="$1" code=0
	shift
	"$@" >"$work/refusal" 2>&1 || code=$?
	if [ "$code" -ne 1 ] || ! grep -Fq "$reason" "$work/refusal"; then
		cat "$work/refusal" >&2
		printf 'Expected exit 1 and %s from %s\n' "$reason" "$*" >&2
		exit 1
	fi
}

make build BIN_DIR="$work/invalid" VERSION=local
expect_refusal 'invalid faber_version' "$work/invalid/faber" new demo --dir "$work/empty"
test ! -e "$work/empty"
mkdir "$work/empty"
printf 'module example.com/demo\n' >"$work/empty/go.mod"
cp -a "$work/empty" "$work/before"
expect_refusal 'invalid faber_version' "$work/invalid/faber" init "$work/empty"
diff -r "$work/before" "$work/empty"

check_upgrade() {
	local version="$1" commit="$2"
	local source="$work/faber-$version" project="$work/demo-$version"
	mkdir "$source"
	git archive "$commit" | tar -x -C "$source"
	make -C "$source" build VERSION="$version" COMMIT="$commit"
	local capabilities=(--cli)
	if [ "$version" = 0.3.0 ]; then
		capabilities+=(--api --storage)
	fi
	"$source/bin/faber" new demo --dir "$project" --git-init=false "${capabilities[@]}"
	cp "$project/Makefile" "$work/local"
	cp -a "$project" "$work/preview-$version"
	"$candidate" update "$project" --dry-run
	diff -r "$work/preview-$version" "$project"
	cp "$project/specs/README.md" "$work/specs"
	printf '\nCustom guidance\n' >> "$project/specs/README.md"
	cp -a "$project" "$work/conflict-$version"
	expect_refusal 'conflict' "$candidate" update "$project"
	diff -r "$work/conflict-$version" "$project"
	grep -q 'Custom guidance' "$project/specs/README.md"
	grep -Fq "\"faber_version\": \"$version\"" "$project/.faber.json"
	cp "$work/specs" "$project/specs/README.md"
	"$candidate" update "$project"
	grep -Fq '"faber_version": "1.0.0-test.1"' "$project/.faber.json"
	cmp "$project/Makefile" "$work/local"
	if [ "$version" = 0.3.0 ]; then
		# Updating shared skills must never migrate team-owned application packages.
		test -f "$project/internal/domain/health.go"
		test -f "$project/internal/storage/store.go"
		test ! -e "$project/internal/health"
		for area in cmd internal/api internal/cli internal/domain internal/storage pkg; do
			diff -r "$work/preview-$version/$area" "$project/$area"
		done
		cmp "$work/preview-$version/AGENTS.md" "$project/AGENTS.md"
		cmp "$work/preview-$version/.golangci.yml" "$project/.golangci.yml"
		cmp .agents/skills/sdlc-review/SKILL.md "$project/.agents/skills/sdlc-review/SKILL.md"
	fi
	cp -a "$project" "$work/applied-$version"
	"$candidate" update "$project" --json > "$work/repeat.json"
	grep -Fq '"manifest_updated": false' "$work/repeat.json"
	grep -Fq '"unchanged": 13' "$work/repeat.json"
	expect_refusal 'downgrade' "$work/older/faber" update "$project" --force
	expect_refusal 'downgrade' "$work/older/faber" init "$project" --force
	expect_refusal 'downgrade' "$work/older/faber" new demo --dir "$project" --force
	expect_refusal 'downgrade' "$work/older/faber" check "$project"
	diff -r "$work/applied-$version" "$project"
	printf 'Verified upgrade from %s\n' "$version"
}

check_upgrade 0.1.0 941937ca0429a3581ffb79404a2f20da26686e21
check_upgrade 0.1.3 7bc058a76c2ba9c5e9ad6ac79303480046c72081
check_upgrade 0.2.1 e599c4d8a6b2f81bdb3eadbf8fd5c7c49662c5b1
check_upgrade 0.3.0 9527647e58aa659eddaac66d60b7df804b79f6e8
