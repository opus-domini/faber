package workspace_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/workspace"
)

func content(t *testing.T, root *os.Root) string {
	t.Helper()
	got, err := workspace.Content(root)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func revision(t *testing.T, dir, name string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "git", "-C", dir, "rev-parse", "--short", name).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// found names the commit that holds a content, or nothing.
func found(t *testing.T, root *os.Root, digest string) string {
	t.Helper()
	commits, err := workspace.FindContent(root, []string{digest, "sha256:other"})
	if err != nil || commits["sha256:other"] != "" {
		t.Fatalf("%v %v", commits, err)
	}
	return commits[digest]
}

// A content is the same before and after its commit, and no record changes it.
// It works for a project inside a larger checkout and for both kinds of hash.
func TestContent(t *testing.T) {
	for name, c := range map[string]struct{ format, project string }{
		"the top of a checkout":    {"sha1", "."},
		"a directory of a project": {"sha1", "services [a]"},
		"SHA-256 objects":          {"sha256", "."},
	} {
		t.Run(name, func(t *testing.T) {
			top := t.TempDir()
			dir := filepath.Join(top, c.project)
			if err := os.MkdirAll(filepath.Join(dir, "specs"), 0o750); err != nil {
				t.Fatal(err)
			}
			root := openRoot(t, dir)
			if got := content(t, root); got != "" {
				t.Fatal("no checkout, and yet", got)
			}
			runGit(t, top, "init", "-q", "-b", "main", "--object-format="+c.format)
			runGit(t, top, "config", "user.name", "Ana Lima")
			runGit(t, top, "config", "user.email", "ana@example.com")
			if got := content(t, root); got != "" {
				t.Fatal("no commit, and yet", got)
			}
			write(t, openRoot(t, top), "beside.txt", "one")
			write(t, root, ".gitignore", "*.log\n")
			write(t, root, "a.go", "one")
			write(t, root, "specs/plan.md", "one")
			runGit(t, top, "add", "-A")
			runGit(t, top, "commit", "-qm", "Start")
			objects := func() string {
				out, err := exec.CommandContext(t.Context(), "git", "-C", dir, "count-objects").Output()
				if err != nil {
					t.Fatal(err)
				}
				return string(out)
			}
			stored := objects()
			start := content(t, root)

			// What changes nothing outside specs/ keeps the content.
			write(t, root, "specs/plan.md", "two")
			write(t, root, "specs/review.md", "one")
			write(t, root, "trace.log", "one")
			if got := content(t, root); got != start || start == "" {
				t.Fatalf("a record or an ignored file moved %q to %q", start, got)
			}
			if c.project != "." {
				write(t, openRoot(t, top), "beside.txt", "two")
				if got := content(t, root); got != start {
					t.Fatal("a file beside the project moved the content")
				}
			}

			// An edit, a new file, a mode and a deletion each move it.
			seen := map[string]string{start: "the start"}
			moved := func(what string) string {
				t.Helper()
				got := content(t, root)
				if seen[got] != "" {
					t.Fatalf("%s gives the content of %s", what, seen[got])
				}
				seen[got] = what
				return got
			}
			write(t, root, "a.go", "two")
			moved("an edit")
			write(t, root, "b.go", "one")
			moved("a new file")
			if err := root.Chmod("b.go", 0o700); err != nil {
				t.Fatal(err)
			}
			moved("a mode")
			if err := root.Remove("a.go"); err != nil {
				t.Fatal(err)
			}
			last := moved("a deletion")

			// Reading leaves the index as it was, and stores no object.
			out, err := exec.CommandContext(t.Context(), "git", "-C", dir, "status", "--porcelain", "--", "a.go", "b.go").Output()
			if err != nil || !strings.Contains(string(out), " D ") || !strings.Contains(string(out), "?? ") {
				t.Fatalf("the index changed: %q %v", out, err)
			}
			if after := objects(); after != stored {
				t.Fatalf("objects stayed behind: %s, then %s", stored, after)
			}

			// A commit holds the content, and so does the same change on another base.
			if got := found(t, root, start); got != revision(t, top, "HEAD") {
				t.Fatalf("the start is %q", got)
			}
			if got := found(t, root, last); got != "" {
				t.Fatalf("a commit %s holds what nobody committed", got)
			}
			runGit(t, top, "add", "-A")
			runGit(t, top, "commit", "-qm", "Change")
			change := revision(t, top, "HEAD")
			if got := content(t, root); got != last {
				t.Fatal("the commit moved the content")
			}
			write(t, root, "specs/plan.md", "three")
			runGit(t, top, "commit", "-qam", "Write a record")
			if got := found(t, root, last); got != change {
				t.Fatalf("want the oldest commit %s, got %q", change, got)
			}
			runGit(t, top, "commit", "-q", "--amend", "--allow-empty", "-m", "Another message")
			if got := found(t, root, last); got != change {
				t.Fatalf("a new message moved it to %q", got)
			}
			runGit(t, top, "checkout", "-q", "--orphan", "other")
			runGit(t, top, "commit", "-qm", "The same files in one commit")
			if got := found(t, root, last); got != revision(t, top, "HEAD") {
				t.Fatalf("the rewritten history has it at %q", got)
			}
		})
	}
}

// The settings of a person do not decide what counts as a change.
func TestContentIgnoresPersonalSettings(t *testing.T) {
	// Git takes a list of object directories, and this path looks like one.
	dir := filepath.Join(t.TempDir(), `a:b "c"`)
	root := openRoot(t, mkdir(t, dir))
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "Ana Lima")
	runGit(t, dir, "config", "user.email", "ana@example.com")
	for _, file := range []string{"in/a.go", "out/b.go"} {
		mkdir(t, filepath.Join(dir, filepath.Dir(file)))
		write(t, root, file, "one\n")
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-qm", "Start")
	runGit(t, dir, "config", "status.showUntrackedFiles", "no")
	runGit(t, dir, "config", "core.autocrlf", "input")
	runGit(t, dir, "config", "core.safecrlf", "true")
	seen := map[string]bool{content(t, root): true}
	moved := func(what string) {
		t.Helper()
		if name, err := workspace.Revision(root); err != nil || !strings.HasSuffix(name, ", uncommitted") {
			t.Fatalf("%s: revision %q, %v", what, name, err)
		}
		got := content(t, root)
		if seen[got] {
			t.Fatalf("%s did not move the content", what)
		}
		seen[got] = true
	}
	write(t, root, "new.go", "one\r\n")
	moved("a new file")
	runGit(t, dir, "sparse-checkout", "set", "in")
	mkdir(t, filepath.Join(dir, "out"))
	write(t, root, "out/b.go", "two\n")
	moved("an edit outside a sparse checkout")
	write(t, root, "out/c.go", "one\n")
	moved("a new file outside a sparse checkout")

	// A repository without a commit has nothing that names what it holds.
	runGit(t, dir, "init", "-q", "nested")
	write(t, root, "nested/a.go", "one\n")
	if name, err := workspace.Revision(root); err != nil || name == "" {
		t.Fatalf("revision %q, %v", name, err)
	}
	if got, err := workspace.Content(root); err == nil || got != "" {
		t.Fatalf("a file that Git cannot read has the content %q", got)
	}
}

func mkdir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestContentWithoutAnAnswer(t *testing.T) {
	dir := t.TempDir()
	root := openRoot(t, dir)
	if commits, err := workspace.FindContent(root, []string{"sha256:any"}); err != nil || len(commits) != 0 {
		t.Fatalf("no checkout: %v %v", commits, err)
	}
	runGit(t, dir, "init", "-q")
	if commits, err := workspace.FindContent(root, []string{"sha256:any"}); err != nil || len(commits) != 0 {
		t.Fatalf("no commit: %v %v", commits, err)
	}
	write(t, root, "a.go", "one")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "-c", "user.name=Ana Lima", "-c", "user.email=ana@example.com", "commit", "-qm", "Start")
	if commits, err := workspace.FindContent(root, nil); err != nil || len(commits) != 0 {
		t.Fatalf("no question: %v %v", commits, err)
	}
	t.Setenv("PATH", "")
	if got, err := workspace.Content(root); got != "" || err == nil {
		t.Fatalf("%q %v", got, err)
	}
	if commits, err := workspace.FindContent(root, []string{"sha256:any"}); err == nil {
		t.Fatalf("no Git: %v", commits)
	}
}

// Two writes in the same instant leave a file with the same size and time, and
// only the time of the index tells Git to read it again.
func TestContentSeesAChangeInTheSameInstant(t *testing.T) {
	dir := t.TempDir()
	root := openRoot(t, dir)
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "Ana Lima")
	runGit(t, dir, "config", "user.email", "ana@example.com")
	runGit(t, dir, "config", "core.trustctime", "false")
	instant := time.Now().Add(-time.Minute)
	set := func(name string) {
		t.Helper()
		if err := os.Chtimes(filepath.Join(dir, name), instant, instant); err != nil {
			t.Fatal(err)
		}
	}
	write(t, root, "a.go", "one")
	set("a.go")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-qm", "Start")
	before := content(t, root)
	write(t, root, "a.go", "two")
	set("a.go")
	set(".git/index")
	if after := content(t, root); after == before {
		t.Fatal("the change went unnoticed")
	}
}
