#!/usr/bin/env bash
# Exercise two releases and a local build without fetching history or running project code.
set -euo pipefail

mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/upgrade.XXXXXXXX")"
trap 'rm -rf "$work"' EXIT
project="$work/project"
current="$work/current/faber"
baseline="$work/baseline/faber"
make build BIN_DIR="$work/current" VERSION=0.0.2
make build BIN_DIR="$work/baseline" VERSION=0.0.1
make build BIN_DIR="$work/local" VERSION=dev

expect_refusal() {
	local reason="$1" code=0
	shift
	"$@" >"$work/refusal" 2>&1 || code=$?
	if [ "$code" -ne 1 ] || ! grep -Eq "$reason" "$work/refusal"; then
		cat "$work/refusal" >&2
		printf 'Expected exit 1 and %s from %s\n' "$reason" "$*" >&2
		exit 1
	fi
}

mkdir -p "$project/.agents/skills/team" "$project/docs"
git -C "$project" init -q
printf '# Local policy\n' >"$project/AGENTS.md"
printf '# Release checklist\n' >"$project/.agents/skills/team/SKILL.md"
printf '# Existing site\n' >"$project/docs/README.md"
"$baseline" -C "$project" init --docs-lang en --specs-lang pt-BR
"$baseline" -C "$project" check

# Simulate a previous distribution with one genuinely different managed file.
skill=.agents/skills/faber-plan/SKILL.md
python3 - "$project" "$skill" <<'PYTHON'
import hashlib, json, pathlib, sys
root, name = pathlib.Path(sys.argv[1]), sys.argv[2]
skill = root / name
manifest = root / ".faber.json"
data = json.loads(manifest.read_bytes())
skill.write_bytes(skill.read_bytes() + b"\nPrevious distribution.\n")
data["managed_files"][name] = "sha256:" + hashlib.sha256(skill.read_bytes()).hexdigest()
manifest.write_text(json.dumps(data, indent=2) + "\n")
PYTHON

cp -a "$project" "$work/before"
"$current" -C "$project" update --dry-run
"$work/local/faber" -C "$project" update --dry-run
expect_refusal 'dev build' "$work/local/faber" -C "$project" update --force
diff -r "$work/before" "$project"

# A later conflict must also prevent the first planned update.
printf '\nTeam edit\n' >>"$project/specs/README.md"
cp -a "$project" "$work/conflict"
expect_refusal 'Conflict +specs/README\.md' "$current" -C "$project" update
diff -r "$work/conflict" "$project"
cp "$work/before/specs/README.md" "$project/specs/README.md"

"$current" -C "$project" update
"$current" -C "$project" check
cmp "$skill" "$project/$skill"
for path in AGENTS.md .gitignore docs .agents/skills/team; do
	diff -r "$work/before/$path" "$project/$path"
done
grep -Fq '"faber_version": "0.0.2"' "$project/.faber.json"
grep -Fq '"specs_lang": "pt-BR"' "$project/.faber.json"
cp -a "$project" "$work/applied"
"$current" -C "$project" update --json >"$work/repeat.json"
grep -Fq '"manifest_updated": false' "$work/repeat.json"
grep -Fq '"unchanged": 11' "$work/repeat.json"
expect_refusal 'downgrade' "$baseline" -C "$project" update --force
expect_refusal 'already uses Faber' "$baseline" -C "$project" init
expect_refusal 'downgrade' "$baseline" -C "$project" check
diff -r "$work/applied" "$project"

# Invalid metadata must not be replaced even with --force.
printf '{"schema_version":999}\n' >"$project/.faber.json"
cp -a "$project" "$work/unsupported"
expect_refusal 'schema_version' "$current" -C "$project" update --force
expect_refusal 'schema_version' "$current" -C "$project" init
diff -r "$work/unsupported" "$project"
printf 'Verified managed updates, ownership, idempotence and release ordering.\n'
