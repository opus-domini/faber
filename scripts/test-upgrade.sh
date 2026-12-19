#!/usr/bin/env bash
# Exercise three releases and a local build without fetching history or running project code.
set -euo pipefail

mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/upgrade.XXXXXXXX")"
trap 'rm -rf "$work"' EXIT
project="$work/project"
current="$work/current/faber"
baseline="$work/baseline/faber"
make build-go BIN_DIR="$work/current" VERSION=0.0.2
make build-go BIN_DIR="$work/baseline" VERSION=0.0.1
make build-go BIN_DIR="$work/local" VERSION=dev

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
skill=.agents/skills/faber-preview/SKILL.md
grep -Fq 'faber ui <id-or-slug> --port 0' "$project/$skill"
grep -Fq '`/plan`' "$project/$skill"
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
rm -r "${project:?}/$(dirname "$added")"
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

# A recorded portal moves with the skills, in one batch. The team's docs/index.html stays
# as it is.
next="$work/next/faber"
make build-go BIN_DIR="$work/next" VERSION=0.0.3
site="$work/site"
mkdir -p "$site"
git -C "$site" init -q
"$current" -C "$site" init
"$current" -C "$site" docs init
printf '<title>Order Service</title>\n' >"$site/docs/index.html"
theme=docs/assets/faber/theme.css
sidebar=docs/assets/faber/sidebar.js
# Simulate the release before: a theme and a skill with other content, both recorded.
python3 - "$site" "$theme" "$skill" <<'PYTHON'
import hashlib, json, pathlib, sys
root = pathlib.Path(sys.argv[1])
manifest = root / ".faber.json"
data = json.loads(manifest.read_bytes())
for name in sys.argv[2:]:
    path = root / name
    path.write_bytes(path.read_bytes() + b"\nPrevious distribution.\n")
    data["managed_files"][name] = "sha256:" + hashlib.sha256(path.read_bytes()).hexdigest()
manifest.write_text(json.dumps(data, indent=2) + "\n")
PYTHON
"$next" -C "$site" check >"$work/earlier-portal"
grep -Eq 'managed files to update: 2' "$work/earlier-portal"
cp -a "$site" "$work/site-before"
"$next" -C "$site" update --dry-run >"$work/preview-portal"
cat "$work/preview-portal"
grep -Fxq 'Harness and portal 0.0.3' "$work/preview-portal"
grep -Eq "Would update +$theme" "$work/preview-portal"
grep -Eq "Would update +$skill" "$work/preview-portal"
diff -r "$work/site-before" "$site"

# One byte appended to another portal file stops the skill and the theme too.
printf '\n' >>"$site/$sidebar"
cp -a "$site" "$work/site-conflict"
expect_refusal "Conflict +$sidebar +locally modified" "$next" -C "$site" update
grep -Fq 'a style sheet or a script of your own that docs/index.html loads' "$work/refusal"
expect_refusal "managed files differ from the recorded baseline: $sidebar" "$next" -C "$site" check
diff -r "$work/site-conflict" "$site"

"$next" -C "$site" update --force
"$next" -C "$site" check
# This repository holds the shipped files: its own managed files are the canonical ones.
for path in "$theme" "$sidebar" "$skill"; do
	cmp "$path" "$site/$path"
done
cmp "$work/site-before/docs/index.html" "$site/docs/index.html"
grep -Fq '"faber_version": "0.0.3"' "$site/.faber.json"
"$next" -C "$site" update --json >"$work/repeat-portal.json"
grep -Fq '"manifest_updated": false' "$work/repeat-portal.json"
grep -Fq '"unchanged": 19' "$work/repeat-portal.json"
grep -Fq '"portal": true' "$work/repeat-portal.json"
expect_refusal 'downgrade' "$current" -C "$site" update --force
# An older binary never rewrites what a newer one recorded, with any command.
cp "$site/.faber.json" "$work/site-manifest"
for command in 'docs eject' 'docs eject --dry-run' 'docs init'; do
	# shellcheck disable=SC2086 # the command is two or three words
	expect_refusal 'refusing faber downgrade from 0\.0\.3 to 0\.0\.2' "$current" -C "$site" $command
	grep -Fq 'Install the recorded faber release or a newer one before writing' "$work/refusal"
	cmp "$work/site-manifest" "$site/.faber.json"
done

# A team that edited a portal file may leave before the update that would stop on it:
# the newer binary ejects, and the update then moves the skill and nothing under docs/.
leave="$work/leave"
cp -a "$work/site-conflict" "$leave"
"$next" -C "$leave" docs eject >"$work/eject"
grep -Fxq 'Stopped recording 8 portal files in .faber.json. Every file under docs/ is still in place.' "$work/eject"
diff -r "$work/site-conflict/docs" "$leave/docs"
"$next" -C "$leave" update >"$work/update-after-eject"
if grep -Fq 'docs/' "$work/update-after-eject"; then
	cat "$work/update-after-eject" >&2
	exit 1
fi
cmp "$skill" "$leave/$skill"
diff -r "$work/site-conflict/docs" "$leave/docs"
"$next" -C "$leave" check

# A site the manifest does not record is never touched, whatever it keeps where the
# portal files would go.
own="$work/own"
cp -a "$work/applied" "$own"
mkdir -p "$own/docs/assets/faber" "$own/docs/assets/css"
printf '<title>Our own site</title>\n' >"$own/docs/index.html"
printf '/* our own theme */\n' >"$own/$theme"
printf '/* written by an earlier Faber */\n' >"$own/docs/assets/css/theme.css"
cp -a "$own/docs" "$work/own-docs"
"$next" -C "$own" update --dry-run >"$work/preview-own"
grep -Fxq 'Harness 0.0.3' "$work/preview-own"
if grep -Fq 'docs/' "$work/preview-own"; then
	cat "$work/preview-own" >&2
	exit 1
fi
"$next" -C "$own" update
"$next" -C "$own" update --force
"$next" -C "$own" check
diff -r "$work/own-docs" "$own/docs"
grep -Fq '"faber_version": "0.0.3"' "$own/.faber.json"
if grep -Fq '"docs/' "$own/.faber.json"; then
	printf 'The manifest records a file under docs/\n' >&2
	exit 1
fi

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

# Read an interrupted edit with the exact example installed in a team project.
(
	export project="$work/recovery"
	export PATH="$work/current:$PATH"
	git init -q "$project"
	faber -C "$project" init --lang en >/dev/null
	id="$(faber -C "$project" spec new verify-draft-recovery --compact --date 2026-12-18)"
	mkdir "$work/inspection"
	cd "$work/inspection"
	awk '/^```sh$/ { inside=1; next } /^```$/ && inside { exit } inside' \
		"$project/.agents/skills/faber-requirements/SKILL.md" >inspect.sh
	faber -C "$project" requirements show "$id" --index --json >index
	faber -C "$project" requirements show "$id" >base.md
	printf '%s\n' '[{"op":"add","kind":"G","text":"Keep the deadline."},{"op":"add","kind":"FR","text":"Stop at noon."}]' >request
	edit=(faber -C "$project" requirements edit "$id" --expect "$(jq -er .digest index)" --input - --json)
	"${edit[@]}" --dry-run <request >preview
	# The check stays partial. It cannot tell us which effects survived.
	file="$project/specs/$id/requirements.md"
	inspect_partial() {
		local code=0
		sh inspect.sh G-01 FR-01 >"$1" || code=$?
		test "$code" -eq 1
		grep -Fq '"state": "partial"' "$1"
		grep -Fq '"check_exit": 1' "$1"
		grep -Fq '"check_ok": false' "$1"
	}
	inspect_partial before
	grep -Fq 'G-01 is missing' before
	grep -Fq 'FR-01 is missing' before
	grep -Fq '"matches_reviewed_result": false' before
	"${edit[@]}" --expect-after "$(jq -er .after preview)" <request >/dev/null
	faber -C "$project" requirements show "$id" >saved.md
	inspect_partial after
	grep -Fq '"matches_reviewed_result": true' after
	test "$(grep -c '"item": {' after)" -eq 2
	cmp saved.md "$file"

	# A peer removed one addition. Inspection must preserve the remaining text.
	sed '/^- FR-01:/d' saved.md >peer.md
	cp peer.md "$file"
	inspect_partial interrupted
	grep -Fq 'FR-01 is missing' interrupted
	test "$(grep -c '"item": {' interrupted)" -eq 1
	grep -Fq '"matches_reviewed_result": false' interrupted
	grep -A1 '"missing_from_index": \[' interrupted | grep -Fq '"FR-01"'
	cmp peer.md "$file"

	# The script must not confirm a subset or trust a contradictory exit.
	if sh inspect.sh G-01 >subset || grep -q matches_reviewed_result subset; then
		echo 'Inspection ignored one of the reviewed items' >&2
		exit 1
	fi
	mkdir bin
	cat >bin/faber <<'SH'
#!/bin/sh
"$real_faber" "$@"
rc=$?
if [ "$4" = check ]; then exit 0; fi
exit "$rc"
SH
	chmod +x bin/faber
	if real_faber="$work/current/faber" PATH="$PWD/bin:$PATH" sh inspect.sh G-01 FR-01 >conflict ||
		grep -q matches_reviewed_result conflict; then
		echo 'Inspection accepted a contradictory check exit' >&2
		exit 1
	fi
	grep -Fq '"ok": false' conflict
	printf 'Unobserved change\n' >>base.md
	if sh inspect.sh G-01 FR-01 >wrong || grep -q matches_reviewed_result wrong; then
		echo 'Inspection accepted a base different from its index' >&2
		exit 1
	fi
	cmp peer.md "$file"
)
printf 'Verified managed updates, retired files, the portal, ownership, idempotence and release ordering.\n'
