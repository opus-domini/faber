package faber_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/faber/pkg/faber"
)

const (
	versionSymbol = "github.com/opus-domini/faber/pkg/faber.version"
	commitSymbol  = "github.com/opus-domini/faber/pkg/faber.commit"
)

// stamped links testdata/stamp with the given linker flags and returns what the
// program reports about itself.
func stamped(t *testing.T, ldflags string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("links a program")
	}
	bin := filepath.Join(t.TempDir(), "stamp")
	build := exec.CommandContext(t.Context(), "go", "build", "-ldflags", ldflags, "-o", bin, "./testdata/stamp")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	out, err := exec.CommandContext(t.Context(), bin).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(string(out), "\n")
}

// A release reports its version only while every build recipe names the
// variables this package declares. A renamed variable still builds, and the
// binary then calls itself "dev".
func TestBuildRecipesStampTheBinary(t *testing.T) {
	for _, recipe := range []string{"Makefile", "install.sh", ".goreleaser.yaml"} {
		body, err := os.ReadFile(filepath.Join("..", "..", recipe))
		if err != nil {
			t.Fatal(err)
		}
		for _, symbol := range []string{versionSymbol, commitSymbol} {
			if !strings.Contains(string(body), "-X "+symbol+"=") {
				t.Errorf("%s does not stamp %s", recipe, symbol)
			}
		}
	}
	if got := stamped(t, "-X "+versionSymbol+"=1.2.3 -X "+commitSymbol+"=abc1234"); got != "1.2.3|abc1234" {
		t.Fatalf("stamped build reports %q, want 1.2.3|abc1234", got)
	}
}

func TestUnstampedBuildIsDev(t *testing.T) {
	// The test binary itself is linked without flags.
	if got := faber.Version() + "|" + faber.Commit(); got != "dev|" {
		t.Errorf("build without flags reports %q, want dev|", got)
	}
	// A recipe that passes an empty version must not produce a nameless binary.
	if got := stamped(t, "-X "+versionSymbol+"= -X "+commitSymbol+"="); got != "dev|" {
		t.Errorf("build with empty stamps reports %q, want dev|", got)
	}
	// Stamping one value leaves the other at its default.
	if got := stamped(t, "-X "+commitSymbol+"=abc1234"); got != "dev|abc1234" {
		t.Errorf("build with only a commit reports %q, want dev|abc1234", got)
	}
}
