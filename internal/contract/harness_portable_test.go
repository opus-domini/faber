package contract_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// This file is faber-only: generated repositories do not ship the harness
// sources, so they do not ship TestHarnessPortableText.

const harnessDir = "internal/templates/assets/harness"

// harnessDenyList holds faber-only and vendor-only phrases that must never
// appear in the shipped harness. faber new, faber init, and faber update copy
// the harness into greenfield and adopted repositories alike, driven by any
// agent, so its text must not carry scaffold-only recipes (the `make tidy` step
// or the scaffold commit message), faber's own repository targets or paths, or
// one vendor's directory layout. The list catches these known leaks, not every
// assumption a skill could make. It stays narrow on purpose: plain "faber"
// (`.faber.json`, `author: faber`) and generic phrases such as "visual
// self-check" remain allowed. Matching ignores case.
var harnessDenyList = []string{
	"with faber",       // scaffold-only commit message
	"faber's",          // faber-specific possessive copy
	"faber new",        // greenfield-only command
	".claude",          // one vendor's skills directory
	"bin/faber",        // faber's own build output
	"make self-check",  // faber's own Makefile target
	"make skills-link", // vendor-specific generated target
	"make tidy",        // scaffold-only recipe step
}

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
	const file = "skills/sdlc-demo/SKILL.md"
	cases := []struct {
		name    string
		line    string
		phrases []string
	}{
		{name: "scaffold commit message", line: `git commit -m "chore: scaffold demo with faber"`, phrases: []string{"with faber"}},
		{name: "faber possessive wording", line: "Persist into Faber's canonical slots.", phrases: []string{"faber's"}},
		{name: "greenfield command", line: "Run `faber new demo` first.", phrases: []string{"faber new"}},
		{name: "vendor skills directory", line: "Link each skill under `.claude/skills/`.", phrases: []string{".claude"}},
		{name: "faber build output", line: "Run `bin/faber check .` before review.", phrases: []string{"bin/faber"}},
		{name: "faber self-check target", line: "Gate the change with `make self-check`.", phrases: []string{"make self-check"}},
		{name: "skills-link target", line: "Run `make skills-link` for your agent.", phrases: []string{"make skills-link"}},
		{name: "tidy target", line: "Run `make tidy && make ci-fast` first.", phrases: []string{"make tidy"}},
		{name: "case is ignored", line: "Scaffolded With Faber, then committed.", phrases: []string{"with faber"}},
		{name: "every phrase on a line is reported", line: "Run `make tidy`, then `bin/faber check .`.", phrases: []string{"bin/faber", "make tidy"}},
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

func TestHarnessPortableTextAllowsPortableText(t *testing.T) {
	harness := fstest.MapFS{
		"skills/sdlc-preview/SKILL.md": {Data: []byte("4. **Optional visual self-check:** capture a screenshot before sharing.\n")},
		"skills/sdlc-plan/SKILL.md": {Data: []byte("metadata:\n  author: faber\n" +
			"Read `.faber.json` (when present); this file is managed by faber.\nRun `make ci-fast`.\n")},
		"skills/sdlc-preview/assets/mark.bin": {Data: []byte("\x00 .claude/skills make tidy with faber")},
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
