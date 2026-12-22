package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
)

const runAsFaber = "FABER_TEST_RUN_AS_FABER"

// Before init, a command in t.TempDir() can discover and change a real project
// above the fixture. Refuse that layout before running any CLI tests.
func TestMain(m *testing.M) {
	// A test can run a printed command in a shell, where this binary is faber.
	if os.Getenv(runAsFaber) != "" {
		os.Exit(Execute(context.Background()))
	}
	if err := checkCLITempRoot(os.TempDir()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// A hook of Git, or the shell of the developer, can export these. They name
	// another repository or another person.
	for _, entry := range os.Environ() {
		if name, _, _ := strings.Cut(entry, "="); strings.HasPrefix(name, "GIT_") {
			_ = os.Unsetenv(name)
		}
	}
	os.Exit(m.Run())
}

func checkCLITempRoot(root string) error {
	if !filepath.IsAbs(root) {
		return fmt.Errorf("CLI tests require an absolute temporary directory, got %q", root)
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	// Getwd may preserve the spelling in PWD or return the resolved path.
	for _, dir := range []string{filepath.Clean(root), resolved} {
		for {
			if _, err := os.Lstat(filepath.Join(dir, manifest.FileName)); err == nil {
				return fmt.Errorf("CLI tests require a temporary directory outside the Faber project at %s", dir)
			} else if !os.IsNotExist(err) {
				return err
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return nil
}

func TestCLITempRoot(t *testing.T) {
	project, outside := t.TempDir(), t.TempDir()
	inside := filepath.Join(project, ".work", "tmp")
	if err := os.MkdirAll(inside, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := checkCLITempRoot(inside); err != nil {
		t.Fatal(err)
	}
	putFile(t, filepath.Join(project, manifest.FileName), "{}")
	into, out := filepath.Join(outside, "into"), filepath.Join(project, "out")
	if err := os.Symlink(inside, into); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, out); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{".", project, inside, into, out} {
		if err := checkCLITempRoot(dir); err == nil {
			t.Errorf("accepted unsafe CLI test directory %q", dir)
		}
	}
	if err := checkCLITempRoot(outside); err != nil {
		t.Fatal(err)
	}
}
