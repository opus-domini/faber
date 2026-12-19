package contract_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const harnessDir = "internal/templates/assets/harness"

// harnessDenyList holds faber-only and vendor-only phrases that must never
// appear in the shipped harness. faber init and faber update copy the harness
// into repositories of any language, driven by any agent, so its text must not
// name faber's own Makefile targets, scripts or paths, one toolchain's files,
// or one vendor's directory layout. Nor may it send an agent to the manifest:
// a skill asks the CLI, which finds the project from any directory and prints
// only what the skill needs. The list catches these known leaks, not every
// assumption a skill could make. It stays narrow on purpose: plain "faber"
// (`faber check`) and generic phrases such as "visual self-check" remain
// allowed. Matching ignores case.
var harnessDenyList = []string{
	"make ci-fast", "make ci-full", "make docs-check", "make docs-serve",
	"make self-check", "make skills-link", "make tidy", // faber's own Makefile targets
	"go-test-nonempty.sh",    // faber's own test wrapper
	"go.mod", "package.json", // one toolchain's files
	"faber's",                                // faber-specific possessive copy
	".claude",                                // one vendor's skills directory
	"bin/faber",                              // faber's own build output
	"/adr/",                                  // fixed ADR directory instead of the project's sidebar
	".faber.json", "docs_lang", "specs_lang", // the manifest and its fields: faber check prints what they hold
	"agents.md",         // one convention's file instead of "the project instructions"
	"python3", "rm -rf", // one toolchain's server, and a shell recipe faber work clean replaces
}

// Skills describe decisions and invoke the CLI. A shell program embedded in
// the instructions would put validation and runtime dependencies on the agent.
var shellFence = regexp.MustCompile("^ {0,3}(?:`{3,}|~{3,})[ \\t]*(?:sh|shell|bash|zsh|fish|powershell|pwsh)\\b")

// TestHarnessPortableText fails when a text file under the embedded harness
// contains a harnessDenyList phrase.
func TestHarnessPortableText(t *testing.T) {
	root, err := os.OpenRoot(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("open repository root: %v", err)
	}
	defer func() { _ = root.Close() }()

	harness, err := fs.Sub(root.FS(), harnessDir)
	if err != nil {
		t.Fatalf("open %s: %v", harnessDir, err)
	}
	problems, scanned, err := checkHarnessPortableText(harness)
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range problems {
		t.Errorf("%s/%s: shipped harness text must hold in any adopted repository and for any agent", harnessDir, msg)
	}
	t.Logf("scanned %d harness text files", scanned)
	if scanned == 0 {
		t.Errorf("vacuous run: no text files scanned under %s", harnessDir)
	}
}

// checkHarnessPortableText returns one "path:line: contains %q" problem per
// harnessDenyList phrase found in a text file of harness, and the number of
// text files scanned. Files containing a NUL byte are binary and skipped.
func checkHarnessPortableText(harness fs.FS) (problems []string, scanned int, err error) {
	err = fs.WalkDir(harness, ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		raw, readErr := fs.ReadFile(harness, p)
		if readErr != nil {
			return readErr
		}
		if bytes.IndexByte(raw, 0) >= 0 {
			return nil
		}
		scanned++
		for i, line := range strings.Split(strings.ToLower(string(raw)), "\n") {
			if strings.HasSuffix(p, "/SKILL.md") && shellFence.MatchString(line) {
				problems = append(problems, fmt.Sprintf("%s:%d: put shell logic in the Go CLI", p, i+1))
			}
			for _, phrase := range harnessDenyList {
				if strings.Contains(line, phrase) {
					problems = append(problems, fmt.Sprintf("%s:%d: contains %q", p, i+1, phrase))
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, 0, fmt.Errorf("walk harness: %w", err)
	}
	return problems, scanned, nil
}

func TestHarnessPortableTextDetectsLeaks(t *testing.T) {
	const file = "skills/faber-demo/SKILL.md"
	cases := []struct {
		name    string
		line    string
		phrases []string
	}{
		{name: "faber possessive wording", line: "Persist into Faber's canonical slots.", phrases: []string{"faber's"}},
		{name: "vendor skills directory", line: "Link each skill under `.claude/skills/`.", phrases: []string{".claude"}},
		{name: "faber build output", line: "Run `bin/faber check .` before review.", phrases: []string{"bin/faber"}},
		{name: "fixed ADR directory", line: "Record decisions in `docs/architecture/adr/`.", phrases: []string{"/adr/"}},
		{name: "faber self-check target", line: "Gate the change with `make self-check`.", phrases: []string{"make self-check"}},
		{name: "skills-link target", line: "Run `make skills-link` for your agent.", phrases: []string{"make skills-link"}},
		{name: "tidy target", line: "Run `make tidy && make ci-fast` first.", phrases: []string{"make ci-fast", "make tidy"}},
		{name: "case is ignored", line: "Run `Make Self-Check` before review.", phrases: []string{"make self-check"}},
		{name: "every phrase on a line is reported", line: "Run `make tidy`, then `bin/faber check .`.", phrases: []string{"make tidy", "bin/faber"}},
		{name: "manifest read", line: "Read `.faber.json` when present.", phrases: []string{".faber.json"}},
		{name: "manifest named among other files", line: "Never edit `docs/`, `.faber.json` or branches.", phrases: []string{".faber.json"}},
		{name: "records language field", line: "Write the records in `project.specs_lang`.", phrases: []string{"specs_lang"}},
		{name: "documentation language field", line: "ADRs follow `project.docs_lang`.", phrases: []string{"docs_lang"}},
		{name: "one convention's instruction file", line: "Look for commands in AGENTS.md and CI.", phrases: []string{"agents.md"}},
		{name: "one toolchain's server", line: "python3 -m http.server --bind 127.0.0.1", phrases: []string{"python3"}},
		{name: "shell removal recipe", line: "Remove the views with `rm -rf .work/tmp/previews/<slug>`.", phrases: []string{"rm -rf"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			harness := fstest.MapFS{file: {Data: []byte("# Demo\n\n" + tc.line + "\n")}}
			problems, scanned, err := checkHarnessPortableText(harness)
			if err != nil {
				t.Fatalf("checkHarnessPortableText: %v", err)
			}
			var want []string
			for _, phrase := range tc.phrases {
				want = append(want, fmt.Sprintf("%s:3: contains %q", file, phrase))
			}
			if !slices.Equal(problems, want) || scanned != 1 {
				t.Fatalf("got %d scanned, problems %q; want 1 scanned, problems %q", scanned, problems, want)
			}
		})
	}
}

func TestSkillShellPrograms(t *testing.T) {
	const file = "skills/faber-demo/SKILL.md"
	for _, fence := range []string{"```sh", "~~~~ Bash", "  ```shell"} {
		files := fstest.MapFS{file: {Data: []byte("Run `faber ui`.\n" + fence + "\nset -eu\n")}}
		problems, _, err := checkHarnessPortableText(files)
		if err != nil || !slices.Equal(problems, []string{file + ":2: put shell logic in the Go CLI"}) {
			t.Fatal(fence, problems, err)
		}
	}
}

func TestHarnessPortableTextAllowsPortableText(t *testing.T) {
	harness := fstest.MapFS{
		"skills/faber-preview/SKILL.md": {Data: []byte("4. **Optional visual self-check:** capture a screenshot before sharing.\n")},
		"skills/faber-plan/SKILL.md": {Data: []byte("Run `faber plan check <id>`.\n" +
			"Use the Docs language that `faber check` prints; this file is managed by faber.\nRead the project instructions.\nRun the checks defined by the team.\n")},
		"skills/faber-preview/assets/mark.bin": {Data: []byte("\x00 .claude/skills make tidy bin/faber")},
	}
	problems, scanned, err := checkHarnessPortableText(harness)
	if err != nil {
		t.Fatalf("checkHarnessPortableText: %v", err)
	}
	if len(problems) != 0 {
		t.Errorf("portable text flagged: %q", problems)
	}
	if scanned != 2 {
		t.Errorf("scanned %d files, want 2 text files (binary skipped)", scanned)
	}
}
