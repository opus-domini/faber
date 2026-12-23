package workspace_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/workspace"
)

func seen(t *testing.T, root *os.Root, path string) []string {
	t.Helper()
	var texts []string
	found, err := workspace.FindVersion(root, path, func(text []byte) bool {
		texts = append(texts, string(text))
		return false
	})
	if err != nil || found != nil {
		t.Fatalf("%q %v", found, err)
	}
	return texts
}

func TestFindVersion(t *testing.T) {
	top := t.TempDir()
	runGit(t, top, "init", "-q", "-b", "main")
	runGit(t, top, "config", "user.name", "Ana Lima")
	runGit(t, top, "config", "user.email", "ana@example.com")
	// The project is a directory of a larger checkout, with a name that Git
	// would read as a pattern.
	project := filepath.Join(top, "services [a]")
	if err := os.MkdirAll(project, 0o750); err != nil {
		t.Fatal(err)
	}
	root := openRoot(t, project)
	const path = "specs/plan.md"
	if got := seen(t, root, path); len(got) != 0 {
		t.Fatal("no commit yet", got)
	}
	save := func(text string) {
		t.Helper()
		if text == "" {
			runGit(t, project, "rm", "-q", path)
		} else {
			if err := root.MkdirAll(filepath.Dir(path), 0o750); err != nil {
				t.Fatal(err)
			}
			write(t, root, path, text)
			runGit(t, project, "add", path)
		}
		runGit(t, project, "commit", "-q", "-m", "Save")
	}
	save("one\n")
	save("two\r\nwithout a last line ending")
	runGit(t, project, "checkout", "-q", "-b", "side")
	save("side\n")
	runGit(t, project, "checkout", "-q", "main")
	save("")
	save("four\n")
	if got := seen(t, root, path); !slices.Equal(got, []string{"four\n", "two\r\nwithout a last line ending", "one\n"}) {
		t.Fatalf("%q", got)
	}
	// A merge that keeps the text of one side must not hide the other one.
	runGit(t, project, "merge", "-q", "-s", "ours", "-m", "Merge", "side")
	if got := seen(t, root, path); !slices.Contains(got, "side\n") {
		t.Fatalf("%q", got)
	}
	// Uncommitted text, and text on a branch that was not merged, are not there.
	write(t, root, path, "draft\n")
	runGit(t, project, "checkout", "-q", "-b", "other")
	runGit(t, project, "commit", "-q", "-a", "-m", "Other")
	runGit(t, project, "checkout", "-q", "main")
	if got := seen(t, root, path); slices.Contains(got, "draft\n") {
		t.Fatalf("%q", got)
	}
	found, err := workspace.FindVersion(root, path, func(text []byte) bool { return strings.HasPrefix(string(text), "two") })
	if err != nil || string(found) != "two\r\nwithout a last line ending" {
		t.Fatalf("%q %v", found, err)
	}
	if got := seen(t, root, "specs/other.md"); len(got) != 0 {
		t.Fatalf("%q", got)
	}
}

// More versions than one batch, and a match in the last one.
func TestFindVersionInALongHistory(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "Ana Lima")
	runGit(t, dir, "config", "user.email", "ana@example.com")
	root := openRoot(t, dir)
	for i := range 70 {
		write(t, root, "a.md", strings.Repeat("x", i+1))
		runGit(t, dir, "add", "a.md")
		runGit(t, dir, "commit", "-q", "-m", "Save")
	}
	looked := 0
	found, err := workspace.FindVersion(root, "a.md", func(text []byte) bool { looked++; return len(text) == 1 })
	if err != nil || string(found) != "x" || looked != 70 {
		t.Fatalf("%q %d %v", found, looked, err)
	}
	// A gap in the first batch still counts after the last one.
	removeObject(t, dir, "HEAD:a.md")
	if found, err := workspace.FindVersion(root, "a.md", func([]byte) bool { return false }); found != nil || err == nil {
		t.Fatalf("a missing version must not read as a history without the text: %q %v", found, err)
	}
}

func removeObject(t *testing.T, dir, name string) {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "git", "-C", dir, "rev-parse", name).Output()
	if err != nil {
		t.Fatal(err)
	}
	id := strings.TrimSpace(string(out))
	if err := os.Remove(filepath.Join(dir, ".git", "objects", id[:2], id[2:])); err != nil {
		t.Fatal(err)
	}
}

func TestFindVersionWithoutAnAnswer(t *testing.T) {
	never := func([]byte) bool { t.Fatal("nothing to look at"); return false }
	if found, err := workspace.FindVersion(openRoot(t, t.TempDir()), "a.md", never); found != nil || err != nil {
		t.Fatalf("no checkout: %q %v", found, err)
	}
	broken := t.TempDir()
	root := openRoot(t, broken)
	write(t, root, ".git", "gitdir: "+filepath.Join(broken, "missing")+"\n")
	if found, err := workspace.FindVersion(root, "a.md", never); found != nil || err == nil {
		t.Fatalf("a broken checkout must not read as a history without the text: %q %v", found, err)
	}
}

// The first commits of a shallow clone stand for all the earlier ones. A file
// that they hold can have versions that this clone does not have.
func TestFindVersionInAShallowClone(t *testing.T) {
	origin, clone := t.TempDir(), filepath.Join(t.TempDir(), "clone")
	runGit(t, origin, "init", "-q", "-b", "main")
	runGit(t, origin, "config", "user.name", "Ana Lima")
	runGit(t, origin, "config", "user.email", "ana@example.com")
	source := openRoot(t, origin)
	write(t, source, "gone.md", "here\n")
	for i, name := range []string{"old.md", "old.md", "new.md"} {
		if name == "new.md" {
			runGit(t, origin, "rm", "-q", "gone.md")
		}
		write(t, source, name, strconv.Itoa(i)+"\n")
		runGit(t, origin, "add", "-A")
		runGit(t, origin, "commit", "-q", "-m", "Save")
	}
	never := func([]byte) bool { return false }
	for _, name := range []string{"old.md", "new.md", "gone.md"} {
		if found, err := workspace.FindVersion(source, name, never); found != nil || err != nil {
			t.Fatalf("the whole history has no such version: %q %v", found, err)
		}
	}
	runGit(t, origin, "clone", "-q", "--depth", "2", "file://"+origin, clone)
	root := openRoot(t, clone)
	for _, name := range []string{"old.md", "gone.md"} {
		if found, err := workspace.FindVersion(root, name, never); found != nil || err == nil || !strings.Contains(err.Error(), "`git fetch --unshallow`") {
			t.Fatalf("%s: %q %v", name, found, err)
		}
	}
	if found, err := workspace.FindVersion(root, "old.md", func([]byte) bool { return true }); len(found) == 0 || err != nil {
		t.Fatalf("a version that is here needs no other: %q %v", found, err)
	}
	// This clone has the commit that added the file, so it has every version.
	if found, err := workspace.FindVersion(root, "new.md", never); found != nil || err != nil {
		t.Fatalf("%q %v", found, err)
	}
}

// A search that fails on its way says so. An empty answer would read as a
// history without the text.
func TestFindVersionThatFails(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "Ana Lima")
	runGit(t, dir, "config", "user.email", "ana@example.com")
	root := openRoot(t, dir)
	write(t, root, "a.md", "one\n")
	runGit(t, dir, "add", "a.md")
	runGit(t, dir, "commit", "-q", "-m", "Save")
	runGit(t, dir, "rm", "-q", "a.md")
	runGit(t, dir, "commit", "-q", "-m", "Delete")
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	// The search also calls rev-parse before it lists the commits. Only the call
	// that asks about a version names the file after a colon.
	for call, args := range map[string]string{"rev-list": "rev-list", "cat-file": "cat-file", "rev-parse": ":./a.md"} {
		t.Run(call, func(t *testing.T) {
			bin := t.TempDir()
			script := "#!/bin/sh\ncase \"$*\" in *" + args + "*) echo 'fatal: broken pack' >&2; exit 128;; esac\nexec '" + real + "' \"$@\"\n"
			if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin)
			found, err := workspace.FindVersion(root, "a.md", func([]byte) bool { return false })
			if found != nil || err == nil || !strings.Contains(err.Error(), "(git "+call+"): fatal: broken pack") {
				t.Fatalf("%q %v", found, err)
			}
		})
	}
}

// A partial clone has the newest version and not the ones before it.
func TestFindVersionInAPartialClone(t *testing.T) {
	source, clone := t.TempDir(), filepath.Join(t.TempDir(), "clone")
	runGit(t, source, "init", "-q")
	runGit(t, source, "config", "user.name", "Ana Lima")
	runGit(t, source, "config", "user.email", "ana@example.com")
	runGit(t, source, "config", "uploadpack.allowFilter", "true")
	from := openRoot(t, source)
	for _, text := range []string{"one\n", "two\n", "three\n"} {
		write(t, from, "a.md", text)
		runGit(t, source, "add", "a.md")
		runGit(t, source, "commit", "-q", "-m", "Save")
	}
	runGit(t, source, "clone", "-q", "--filter=blob:none", "file://"+source, clone)
	if err := os.RemoveAll(filepath.Join(source, ".git")); err != nil {
		t.Fatal(err)
	}
	root := openRoot(t, clone)
	found, err := workspace.FindVersion(root, "a.md", func(text []byte) bool { return string(text) == "three\n" })
	if err != nil || string(found) != "three\n" {
		t.Fatalf("%q %v", found, err)
	}
	// The version it looks for can be one that is not here.
	if found, err = workspace.FindVersion(root, "a.md", func(text []byte) bool { return string(text) == "one\n" }); found != nil || err == nil {
		t.Fatalf("a missing version must not read as a history without the text: %q %v", found, err)
	}
}

// Git answers alike for a version that the checkout lacks and for a commit that
// deleted the file. Only the first one leaves the search without an answer.
func TestFindVersionWithoutOneObject(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "Ana Lima")
	runGit(t, dir, "config", "user.email", "ana@example.com")
	// The project is below the top of the repository.
	project := filepath.Join(dir, "app")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	root := openRoot(t, project)
	write(t, root, "other.md", "stays\n")
	for _, text := range []string{"one\n", "", "two\n", "", "three\n"} {
		if write(t, root, "a.md", text); text == "" {
			runGit(t, dir, "rm", "-q", "-f", "app/a.md")
		}
		runGit(t, dir, "add", "-A")
		runGit(t, dir, "commit", "-q", "-m", "Save")
	}
	is := func(want string) func([]byte) bool { return func(text []byte) bool { return string(text) == want } }
	if found, err := workspace.FindVersion(root, "a.md", is("none")); found != nil || err != nil {
		t.Fatalf("a commit that deleted the file is no gap: %q %v", found, err)
	}
	removeObject(t, dir, "HEAD~2:app/a.md")
	for _, text := range []string{"one\n", "three\n"} {
		if found, err := workspace.FindVersion(root, "a.md", is(text)); string(found) != text || err != nil {
			t.Fatalf("a version on either side of the gap still counts: %q %v", found, err)
		}
	}
	found, err := workspace.FindVersion(root, "a.md", is("two\n"))
	if found != nil || err == nil || !strings.Contains(err.Error(), "does not have every version of the file. Get them with `git fetch --refetch --no-filter`") {
		t.Fatalf("%q %v", found, err)
	}
}

func TestFindVersionStopsAtTheLimit(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\nexec /bin/sleep 20\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	workspace.LimitGit(t, 50*time.Millisecond)
	found, err := workspace.FindVersion(openRoot(t, dir), "a.md", func([]byte) bool { return true })
	if found != nil || err == nil || !strings.Contains(err.Error(), "took more than 50ms, which is the limit") {
		t.Fatalf("%q %v", found, err)
	}
}

func TestRevision(t *testing.T) {
	dir := t.TempDir()
	root := openRoot(t, dir)
	want := func(want string) {
		t.Helper()
		if got, err := workspace.Revision(root); err != nil || got != want {
			t.Fatalf("want %q, got %q %v", want, got, err)
		}
	}
	want("")
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "Ana Lima")
	runGit(t, dir, "config", "user.email", "ana@example.com")
	write(t, root, "a.go", "a")
	want("")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-qm", "Start")
	out, err := exec.CommandContext(t.Context(), "git", "-C", dir, "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(string(out))
	if err := root.MkdirAll("docs/specs", 0o750); err != nil {
		t.Fatal(err)
	}
	if err := root.Mkdir("specs", 0o750); err != nil {
		t.Fatal(err)
	}
	write(t, root, "specs/a.md", "a")
	want(head)
	write(t, root, "docs/specs/a.md", "a")
	want(head + ", uncommitted")
	t.Setenv("PATH", "")
	if got, err := workspace.Revision(root); got != "" || err == nil {
		t.Fatalf("%q %v", got, err)
	}
}

func TestUserName(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	dir := t.TempDir()
	root := openRoot(t, dir)
	if got := workspace.UserName(root); got != "" {
		t.Fatal(got)
	}
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[user]\n\tname = \"  Ana Lima \"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := workspace.UserName(root); got != "Ana Lima" {
		t.Fatalf("%q", got)
	}
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "Build agent")
	if got := workspace.UserName(root); got != "Build agent" {
		t.Fatalf("the repository's own name comes first, got %q", got)
	}
	// A shell can export its own configuration, and Git reads that too.
	other := filepath.Join(home, "other")
	if err := os.WriteFile(other, []byte("[user]\n\tname = From a file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", other)
	if got := workspace.UserName(openRoot(t, t.TempDir())); got != "From a file" {
		t.Fatalf("%q", got)
	}
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "user.name")
	t.Setenv("GIT_CONFIG_VALUE_0", "From the shell")
	if got := workspace.UserName(root); got != "From the shell" {
		t.Fatalf("%q", got)
	}
	t.Setenv("PATH", "")
	if got := workspace.UserName(root); got != "" {
		t.Fatalf("%q", got)
	}
}
