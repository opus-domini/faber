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

# Simulate a previous distribution: one managed file with other content, one that the
# current distribution no longer ships, and one skill it did not have yet.
skill=.agents/skills/faber-plan/SKILL.md
retired=.agents/skills/faber-retired/SKILL.md
added=.agents/skills/faber-docs/SKILL.md
python3 - "$project" "$skill" "$retired" "$added" <<'PYTHON'
import hashlib, json, pathlib, sys
root, name, retired, added = pathlib.Path(sys.argv[1]), sys.argv[2], sys.argv[3], sys.argv[4]
skill = root / name
manifest = root / ".faber.json"
data = json.loads(manifest.read_bytes())
skill.write_bytes(skill.read_bytes() + b"\nPrevious distribution.\n")
(root / retired).parent.mkdir()
(root / retired).write_bytes(b"---\nname: faber-retired\ndescription: Shipped by a previous distribution.\n---\n")
for path in (name, retired):
    data["managed_files"][path] = "sha256:" + hashlib.sha256((root / path).read_bytes()).hexdigest()
(root / added).unlink()
(root / added).parent.rmdir()
del data["managed_files"][added]
manifest.write_text(json.dumps(data, indent=2) + "\n")
PYTHON

# A newer binary accepts the earlier harness as it stands and points at the update.
"$current" -C "$project" check >"$work/earlier"
grep -Eq 'managed files to update: 3' "$work/earlier"
grep -Fq 'update --dry-run' "$work/earlier"

cp -a "$project" "$work/before"
"$current" -C "$project" update --dry-run >"$work/preview"
cat "$work/preview"
grep -Eq "Would remove +$retired" "$work/preview"
grep -Eq "Would create +$added" "$work/preview"
"$work/local/faber" -C "$project" update --dry-run
expect_refusal 'dev build' "$work/local/faber" -C "$project" update --force
# The portal is recorded beside a harness of the same release. On an earlier one, docs
# init points at the update and writes nothing.
expect_refusal 'another faber release: \.faber\.json names 0\.0\.1 and this binary is 0\.0\.2' "$current" -C "$project" docs init
grep -Fq 'update` to bring the harness to this binary' "$work/refusal"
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
cmp "$added" "$project/$added"
test ! -e "$project/$(dirname "$retired")"
if grep -Fq "$retired" "$project/.faber.json"; then
	printf 'The manifest still records %s\n' "$retired" >&2
	exit 1
fi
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

# On its own release a harness must be whole: a skill removed together with its manifest
# entry is still missing, and the update puts it back.
rm -r "$project/$(dirname "$added")"
python3 - "$project/.faber.json" "$added" <<'PYTHON'
import json, pathlib, sys
manifest = pathlib.Path(sys.argv[1])
data = json.loads(manifest.read_bytes())
del data["managed_files"][sys.argv[2]]
manifest.write_text(json.dumps(data, indent=2) + "\n")
PYTHON
expect_refusal 'no longer records what faber 0\.0\.2 installed' "$current" -C "$project" check
"$current" -C "$project" update
"$current" -C "$project" check
diff -r "$work/applied" "$project"

# Invalid metadata must not be replaced even with --force.
printf '{"schema_version":999}\n' >"$project/.faber.json"
cp -a "$project" "$work/unsupported"
expect_refusal 'schema_version' "$current" -C "$project" update --force
expect_refusal 'schema_version' "$current" -C "$project" init
diff -r "$work/unsupported" "$project"

# A manifest cannot hand a file of the project to an update, even with --force.
python3 - "$work/applied/.faber.json" "$project" <<'PYTHON'
import hashlib, json, pathlib, sys
data = json.loads(pathlib.Path(sys.argv[1]).read_bytes())
root = pathlib.Path(sys.argv[2])
data["managed_files"]["AGENTS.md"] = "sha256:" + hashlib.sha256((root / "AGENTS.md").read_bytes()).hexdigest()
(root / ".faber.json").write_text(json.dumps(data, indent=2) + "\n")
PYTHON
cp -a "$project" "$work/claimed"
expect_refusal 'outside the files Faber installs' "$current" -C "$project" update --force
expect_refusal 'outside the files Faber installs' "$current" -C "$project" check
diff -r "$work/claimed" "$project"
printf 'Verified managed updates, retired files, ownership, idempotence and release ordering.\n'
