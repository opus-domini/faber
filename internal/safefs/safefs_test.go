package safefs_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/safefs"
)

func TestOpenDirAndCleanRel(t *testing.T) {
	dir := t.TempDir()
	abs, root, err := safefs.OpenDir(dir)
	if err != nil {
		t.Fatalf("OpenDir: %v", err)
	}
	defer root.Close()
	if abs == "" {
		t.Fatal("expected non-empty absolute path")
	}

	missing := filepath.Join(dir, "missing")
	_, _, err = safefs.OpenDir(missing)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("OpenDir(missing) err = %v, want fs.ErrNotExist", err)
	}
	if n := strings.Count(err.Error(), missing); n != 1 {
		t.Fatalf("OpenDir(missing) error names the path %d times, want 1: %q", n, err.Error())
	}
	plain := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(plain, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := safefs.OpenDir(plain); err == nil {
		t.Fatal("expected error when path is a regular file")
	}

	for _, bad := range []string{"", " ", "./ ", ".", "..", "../escape", "/abs/path", `dir\file`} {
		if _, err := safefs.CleanRel(bad); err == nil {
			t.Errorf("CleanRel(%q) succeeded, want error", bad)
		}
	}
	got, err := safefs.CleanRel("a/b/c.txt")
	if err != nil || filepath.ToSlash(got) != "a/b/c.txt" {
		t.Fatalf("CleanRel valid path: got=%q err=%v", got, err)
	}
}

func TestOpenDirUnopenableDirectoryNamesPathOnce(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires POSIX permission checks for a non-root user")
	}
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	_, _, err := safefs.OpenDir(locked)
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("OpenDir(locked) err = %v, want fs.ErrPermission", err)
	}
	if !strings.HasPrefix(err.Error(), "open confined root: ") {
		t.Fatalf("OpenDir(locked) error must state the failed operation: %q", err.Error())
	}
	if n := strings.Count(err.Error(), locked); n != 1 {
		t.Fatalf("OpenDir(locked) error names the path %d times, want 1: %q", n, err.Error())
	}
}

func TestWriteFileAtomicAndReadRegularNoSymlink(t *testing.T) {
	dir := t.TempDir()
	_, root, err := safefs.OpenDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	if err := safefs.WriteFileAtomic(root, "nested/script.sh", []byte("#!/bin/sh\necho hi\n"), 0o755); err != nil {
		t.Fatalf("WriteFileAtomic: %v", err)
	}
	info, err := safefs.StatRegularNoSymlink(root, "nested/script.sh")
	if err != nil {
		t.Fatalf("StatRegularNoSymlink: %v", err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("expected executable permission, got %v", info.Mode())
	}

	data, err := safefs.ReadRegularNoSymlink(root, "nested/script.sh")
	if err != nil || !strings.Contains(string(data), "echo hi") {
		t.Fatalf("ReadRegularNoSymlink: data=%q err=%v", string(data), err)
	}

	// Ensure no temporary files remain in nested/.
	entries, err := os.ReadDir(filepath.Join(dir, "nested"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "script.sh" {
		t.Fatalf("unexpected temp files left behind: %+v", entries)
	}

	// Overwriting an existing file atomically replaces its contents.
	if err := safefs.WriteFileAtomic(root, "nested/script.sh", []byte("#!/bin/sh\necho v2\n"), 0o755); err != nil {
		t.Fatalf("WriteFileAtomic overwrite: %v", err)
	}
	data, err = safefs.ReadRegularNoSymlink(root, "nested/script.sh")
	if err != nil || !strings.Contains(string(data), "echo v2") {
		t.Fatalf("expected updated content, got %q err=%v", string(data), err)
	}
}

func TestSymlinkAndDirectoryDefenses(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	externalDir := t.TempDir()

	_, root, err := safefs.OpenDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// Leaf symlink must be rejected on read and write.
	if err := os.Symlink(outside, filepath.Join(dir, "leaf-link")); err != nil {
		t.Fatal(err)
	}
	if _, err := safefs.ReadRegularNoSymlink(root, "leaf-link"); err == nil {
		t.Fatal("expected ReadRegularNoSymlink to reject leaf symlink")
	}
	if err := safefs.WriteFileAtomic(root, "leaf-link", []byte("evil"), 0o644); err == nil {
		t.Fatal("expected WriteFileAtomic to reject leaf symlink")
	}

	// Ancestor directory symlink must be rejected on read and write.
	if err := os.Symlink(externalDir, filepath.Join(dir, "symdir")); err != nil {
		t.Fatal(err)
	}
	if err := safefs.RejectAncestorSymlinks(root, "symdir/file.txt"); err == nil {
		t.Fatal("expected RejectAncestorSymlinks to reject symlink ancestor")
	}
	if err := safefs.WriteFileAtomic(root, "symdir/file.txt", []byte("evil"), 0o644); err == nil {
		t.Fatal("expected WriteFileAtomic to reject symlink ancestor")
	}
	if _, err := safefs.StatRegularNoSymlink(root, "symdir/file.txt"); err == nil {
		t.Fatal("expected StatRegularNoSymlink to reject symlink ancestor")
	}

	// Directory at target path must be rejected.
	if err := os.MkdirAll(filepath.Join(dir, "adir"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := safefs.WriteFileAtomic(root, "adir", []byte("x"), 0o644); err == nil {
		t.Fatal("expected WriteFileAtomic to refuse overwriting directory")
	}
	if _, err := safefs.StatRegularNoSymlink(root, "adir"); err == nil {
		t.Fatal("expected StatRegularNoSymlink to reject directory")
	}

	// Regular file where ancestor dir is expected must be rejected.
	if err := os.WriteFile(filepath.Join(dir, "plain"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := safefs.RejectAncestorSymlinks(root, "plain/child.txt"); err == nil {
		t.Fatal("expected RejectAncestorSymlinks to reject regular file ancestor")
	}

	got, err := os.ReadFile(outside)
	if err != nil || string(got) != "untouched" {
		t.Fatalf("external file modified: %v %q", err, string(got))
	}
}

func FuzzCleanRel(f *testing.F) {
	seeds := []string{
		"",
		" ",
		".",
		"..",
		"../escape",
		"/abs/path",
		`dir\file`,
		"a/b/c.txt",
		"a/../b",
		"a/../../b",
		"./a/b",
		"specs/README.md",
		".agents/skills/faber-plan/SKILL.md",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		got, err := safefs.CleanRel(input)
		if err != nil {
			return
		}
		if got == "" || got == "." || got == ".." {
			t.Fatalf("CleanRel(%q) returned unsafe path %q", input, got)
		}
		if filepath.IsAbs(got) || strings.HasPrefix(got, ".."+string(filepath.Separator)) || strings.Contains(got, `\`) {
			t.Fatalf("CleanRel(%q) leaked unsafe path %q", input, got)
		}
		again, err := safefs.CleanRel(filepath.ToSlash(got))
		if err != nil || again != got {
			t.Fatalf("CleanRel not idempotent: CleanRel(%q)=%q, CleanRel(%q)=(%q, %v)", input, got, filepath.ToSlash(got), again, err)
		}
	})
}

func TestCauseDropsOnlyTheSystemCallAndPath(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	_, missing := root.Open("absent/file.md")
	if missing == nil || !strings.Contains(missing.Error(), "absent/file.md") {
		t.Fatalf("expected a path error, got %v", missing)
	}
	for name, err := range map[string]error{"direct": missing, "wrapped": fmt.Errorf("read record: %w", missing)} {
		cause := safefs.Cause(err)
		if cause.Error() != "no such file or directory" || !errors.Is(cause, fs.ErrNotExist) {
			t.Errorf("%s: got %q, want the cause alone and still fs.ErrNotExist", name, cause)
		}
	}
	// An error that names no path is the caller's own wording and stays whole.
	plain := errors.New("symlink not allowed at docs")
	if got := safefs.Cause(plain); !errors.Is(got, plain) || got.Error() != plain.Error() {
		t.Errorf("plain error changed to %v", got)
	}
}

// A plan asks whether each write could start before the first one does. The answer comes
// from the closest directory that exists, so a file several missing directories deep is
// judged by the one that would have to create them.
func TestCheckWritableReadsTheClosestExistingParent(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	for _, name := range []string{"open", "closed"} {
		if err := root.Mkdir(name, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := root.WriteFile("open/file", []byte("text"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := root.Chmod("closed", 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, "closed"), 0o755) })

	for rel, want := range map[string]string{
		"new.md":             "",
		"open/new.md":        "",
		"open/a/b/new.md":    "",
		"missing/a/new.md":   "",
		"closed/new.md":      "cannot write closed/new.md under closed",
		"closed/a/b/new.md":  "cannot write closed/a/b/new.md under closed",
		"open/file/new.md":   "cannot write open/file/new.md under open/file",
		"open/file/a/new.md": "cannot write open/file/a/new.md under open/file",
	} {
		err := safefs.CheckWritable(root, rel)
		if got := fmt.Sprint(err); (want == "" && err != nil) || (want != "" && got != want) {
			t.Errorf("%s: got %v, want %q", rel, err, want)
		}
	}
	// The question creates nothing.
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 2 {
		t.Fatalf("the check left something behind: %v %v", entries, err)
	}
}

func TestLockWaitsForAnotherWriter(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	held, err := safefs.Lock(root)
	if err != nil {
		t.Fatal(err)
	}
	// A writer that finishes within the wait lets the next one in.
	const busy = 60 * time.Millisecond
	time.AfterFunc(busy, func() { _ = held.Close() })
	start := time.Now()
	next, err := safefs.Lock(root)
	if err != nil {
		t.Fatalf("a writer that took %v was not waited for: %v", busy, err)
	}
	defer next.Close()
	if waited := time.Since(start); waited < busy/2 {
		t.Fatalf("two writers held the project after %v", waited)
	}
	// A writer that outlasts the wait is named, with what to do next.
	start = time.Now()
	late, err := safefs.Lock(root)
	if err == nil {
		_ = late.Close()
		t.Fatal("locked a project that another writer holds")
	}
	if waited := time.Since(start); waited < safefs.LockWait || waited > 10*safefs.LockWait {
		t.Fatalf("waited %v, want about %v", waited, safefs.LockWait)
	}
	for _, want := range []string{"cannot lock project for writing", "another faber command", "Run this command again"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%q does not say %q", err, want)
		}
	}
	if err = next.Close(); err != nil {
		t.Fatal(err)
	}
	free, err := safefs.Lock(root)
	if err != nil {
		t.Fatalf("a released project stayed locked: %v", err)
	}
	_ = free.Close()
}

func TestGuardRunsAfterStaging(t *testing.T) {
	for _, action := range []string{"replace", "rewrite", "chmod", "special-stage", "special-target", "hardlink", "symlink", "replace-fail"} {
		t.Run(action, func(t *testing.T) {
			dir := t.TempDir()
			root, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			if err := root.WriteFile("file", []byte("old"), 0600); err != nil {
				t.Fatal(err)
			}
			var stage string
			err = safefs.WriteFileAtomicIf(root, "file", []byte("new"), 0600, func() error {
				files, err := os.ReadDir(dir)
				if err != nil || len(files) != 2 {
					t.Fatal(err, files)
				}
				stage = files[0].Name()
				switch action {
				case "rewrite":
					return root.WriteFile(stage, []byte("BAD"), 0600)
				case "chmod":
					return root.Chmod(stage, 0644)
				case "hardlink":
					return root.Link(stage, "alias")
				case "special-stage", "special-target":
					path := stage
					if action == "special-target" {
						path = "file"
					}
					if err := root.Chmod(path, os.ModeSetgid|0o600); err != nil {
						t.Fatal(err)
					}
					if info, err := root.Lstat(path); err != nil || info.Mode() != os.ModeSetgid|0o600 {
						t.Fatal("expected setgid without changing ordinary permissions", info, err)
					}
					return nil
				}
				if err := root.Remove(stage); err != nil {
					t.Fatal(err)
				}
				if action == "symlink" {
					return root.Symlink("file", stage)
				}
				if err := root.WriteFile(stage, []byte("new"), 0600); err != nil {
					t.Fatal(err)
				}
				if action == "replace-fail" {
					return errors.New("changed")
				}
				return nil
			})
			if err == nil || stage == "" {
				t.Fatal("guard did not refuse a changed file")
			}
			if data, err := root.ReadFile("file"); err != nil || string(data) != "old" {
				t.Fatal(string(data), err)
			}
			_, err = root.Lstat(stage)
			if action == "rewrite" || action == "chmod" || action == "special-stage" || action == "special-target" || action == "hardlink" {
				if !errors.Is(err, os.ErrNotExist) {
					t.Fatal(err)
				}
				if action == "special-target" {
					if info, err := root.Lstat("file"); err != nil || info.Mode() != os.ModeSetgid|0o600 {
						t.Fatal("lost the peer's special permissions", info, err)
					}
				}
				if action == "hardlink" {
					if data, err := root.ReadFile("alias"); err != nil || string(data) != "new" {
						t.Fatal("lost peer alias", err)
					}
				}
			} else if err != nil {
				t.Fatalf("lost peer replacement: %v", err)
			}
		})
	}
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	const name = "review.md"
	if err = root.WriteFile(name, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	changed := errors.New("editor saved")
	err = safefs.WriteFileAtomicIf(root, name, []byte("candidate"), 0o600, func() error {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 2 {
			t.Fatalf("expected a staged replacement: %v %v", entries, err)
		}
		for _, entry := range entries {
			if entry.Name() != name {
				if body, err := root.ReadFile(entry.Name()); err != nil || string(body) != "candidate" {
					t.Fatalf("staged %q: %v", body, err)
				}
			}
		}
		if err := root.WriteFile(name, []byte("manual save"), 0o600); err != nil {
			t.Fatal(err)
		}
		return changed
	})
	if !errors.Is(err, changed) {
		t.Fatal(err)
	}
	if body, err := root.ReadFile(name); err != nil || string(body) != "manual save" {
		t.Fatalf("lost concurrent edit: %q %v", body, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatalf("temporary file remained: %v %v", entries, err)
	}
}

func TestExclusiveCreateChecksInputs(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	changed := errors.New("inputs changed")
	err = safefs.CreateFileIf(root, "execution.md", []byte("draft"), func() error {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 1 || entries[0].Name() == "execution.md" {
			t.Fatalf("staged file: %v %v", entries, err)
		}
		return changed
	})
	if !errors.Is(err, changed) {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("published or leaked file: %v %v", entries, err)
	}
}
