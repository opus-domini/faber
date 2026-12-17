package workspace_test

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/audit"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/updater"
	"github.com/opus-domini/faber/internal/workspace"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1"}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v %s", args, err, out)
	}
}

func openRoot(t *testing.T, dir string) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return root
}

func write(t *testing.T, root *os.Root, path, content string) {
	t.Helper()
	if err := root.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func requireText(t *testing.T, root *os.Root, path, text string) {
	t.Helper()
	data, err := root.ReadFile(path)
	if err != nil || string(data) != text {
		t.Fatalf("%s got %q, %v", path, data, err)
	}
}

func TestGitHead(t *testing.T) {
	gitHome(t)
	dir := t.TempDir()
	root := openRoot(t, dir)
	if branch, detached := workspace.GitHead(root); branch != "" || detached != "" {
		t.Fatalf("outside a repository: %q %q", branch, detached)
	}
	runGit(t, dir, "init", "-q", "-b", "demo/start")
	// A nested project and an exported Git directory must not change whose HEAD is read.
	if err := root.Mkdir("project", 0o700); err != nil {
		t.Fatal(err)
	}
	nested := openRoot(t, filepath.Join(dir, "project"))
	t.Setenv("GIT_DIR", t.TempDir())
	if branch, detached := workspace.GitHead(nested); branch != "demo/start" || detached != "" {
		t.Fatalf("before the first commit: %q %q", branch, detached)
	}
	runGit(t, dir, "-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "fixture")
	runGit(t, dir, "switch", "-q", "-c", "topic/orders")
	if branch, detached := workspace.GitHead(nested); branch != "topic/orders" || detached != "" {
		t.Fatalf("after switching branches: %q %q", branch, detached)
	}
	runGit(t, dir, "switch", "--detach", "-q")
	head, err := root.ReadFile(".git/HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if branch, detached := workspace.GitHead(root); branch != "" || len(detached) < 8 || !strings.HasPrefix(string(head), detached) {
		t.Fatalf("detached at %s: %q %q", head, branch, detached)
	}
	t.Setenv("PATH", t.TempDir())
	if branch, detached := workspace.GitHead(root); branch != "" || detached != "" {
		t.Fatalf("without Git: %q %q", branch, detached)
	}
}

func TestAdoptionGitPolicy(t *testing.T) {
	for _, tc := range []struct {
		name, original, after string
		block                 bool
	}{
		{"append", "# team\r\nbin/", "# team\r\nbin/\r\n/.work/\r\n", false},
		{"absent newline", "dist/", "dist/\n/.work/\n", false},
		{"ordered negation", "!/.work/\n/.work/\n", "!/.work/\n/.work/\n", false},
		{"shared wildcard", "/.wo*/\n", "/.wo*/\n", false},
		{"negative pattern", "/.work/\n!/.w*/\n", "", true},
		{"negative bracket class", "!/.w[!X]rk/\n", "", true},
		{"negative directory", "/.work/\n!/*/\n", "", true},
		{"blanket allowlist", "*\n!**/*\n", "", true},
		{"hidden skills", "/.work/\n/.agents/\n", "", true},
		{"hidden contract", "/.work/\nspecs/README.md\n", "", true},
		{"binary", "text\x00data", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			runGit(t, dir, "init", "-q")
			root := openRoot(t, dir)
			write(t, root, ".gitignore", tc.original)
			p, err := updater.Init(dir, updater.InitOptions{DryRun: true})
			if err != nil || p.CanApply == tc.block || p.Verification != nil || len(p.Applied) != 0 {
				t.Fatalf("preview %+v %v", p, err)
			}
			requireText(t, root, ".gitignore", tc.original)
			r, err := updater.Init(dir, updater.InitOptions{})
			if err != nil || r.OK == tc.block {
				t.Fatalf("apply %+v %v", r, err)
			}
			if tc.block {
				requireText(t, root, ".gitignore", tc.original)
				for _, path := range []string{".work", ".agents", "specs", ".faber.json"} {
					if _, err := root.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
						t.Fatalf("wrote %s", path)
					}
				}
				return
			}
			requireText(t, root, ".gitignore", tc.after)
			if info, err := root.Lstat(".gitignore"); err != nil || info.Mode().Perm() != 0o600 {
				t.Fatalf("mode changed: %v %v", info, err)
			}
			runGit(t, dir, "check-ignore", "-q", "--no-index", ".work/tmp/output")
			// The adoption left nothing for a later preparation to write.
			if paths, err := workspace.Prepare(root, false); err != nil || len(paths) != 0 {
				t.Fatalf("prepare after adoption: %v %v", paths, err)
			}
			requireText(t, root, ".gitignore", tc.after)
		})
	}
}

func TestGitExclusions(t *testing.T) {
	for _, tc := range []struct{ name, rule string }{
		{"hidden manifest", ".faber.json\n"},
		{"hidden skills", ".agents/\n"},
		{"explicit negation", "!/.work/\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			runGit(t, dir, "init", "-q")
			root := openRoot(t, dir)
			write(t, root, "exclusions", tc.rule)
			if err := root.Mkdir(".work", 0o700); err != nil {
				t.Fatal(err)
			}
			runGit(t, dir, "config", "--local", "core.excludesFile", filepath.Join(dir, "exclusions"))
			if r, err := updater.Init(dir, updater.InitOptions{}); err != nil || r.OK || len(r.Blockers) == 0 || len(r.Applied) != 0 {
				t.Fatal("failed to respect effective Git policy", r, err)
			}
			if _, err := root.Lstat(".gitignore"); !errors.Is(err, fs.ErrNotExist) {
				t.Fatal("modified policy", err)
			}
		})
	}
}

func TestGitMaterial(t *testing.T) {
	dir := t.TempDir()
	root := openRoot(t, dir)
	runGit(t, dir, "init", "-q")
	write(t, root, ".git/info/exclude", ".work/\n")
	if r, err := updater.Init(dir, updater.InitOptions{}); err != nil || !r.OK {
		t.Fatalf("adopt %+v %v", r, err)
	}
	requireText(t, root, ".gitignore", "/.work/\n")
	write(t, root, ".work/tmp/keep", "versioned")
	runGit(t, dir, "add", "-f", "--", ".work/tmp/keep")
	if r, err := audit.Check(dir); err != nil || r.Passed || r.Findings[0].Passed {
		t.Fatalf("check %v %+v", err, r)
	}
	for _, preview := range []bool{true, false} {
		if _, err := workspace.Clean(root, preview); err == nil || !strings.Contains(err.Error(), "tracked") {
			t.Fatalf("cleanup: %v", err)
		}
		requireText(t, root, ".work/tmp/keep", "versioned")
	}
}

func TestCleanGuardsOnlyTheDeletion(t *testing.T) {
	adopt := func(t *testing.T) *os.Root {
		t.Helper()
		dir := t.TempDir()
		runGit(t, dir, "init", "-q")
		root := openRoot(t, dir)
		if r, err := updater.Init(dir, updater.InitOptions{}); err != nil || !r.OK {
			t.Fatal(r, err)
		}
		write(t, root, ".work/tmp/result", "discard")
		write(t, root, ".work/refs/source", "keep")
		return root
	}

	// The state of the shared harness is not a reason to keep temporary files.
	for name, drift := range map[string]func(*os.Root) error{
		"edited skill": func(root *os.Root) error {
			return root.WriteFile(".agents/skills/faber-plan/SKILL.md", []byte("team wording\n"), 0o600)
		},
		"script without the executable bit": func(root *os.Root) error {
			return root.Chmod(".agents/skills/faber-preview/scripts/check-preview.sh", 0o644)
		},
		"removed skill":    func(root *os.Root) error { return root.RemoveAll(".agents/skills/faber-docs") },
		"removed manifest": func(root *os.Root) error { return root.Remove(".faber.json") },
	} {
		t.Run(name, func(t *testing.T) {
			root := adopt(t)
			if err := drift(root); err != nil {
				t.Fatal(err)
			}
			if existed, err := workspace.Clean(root, true); err != nil || !existed {
				t.Fatalf("dry run: %v %v", existed, err)
			}
			requireText(t, root, ".work/tmp/result", "discard")
			if existed, err := workspace.Clean(root, false); err != nil || !existed {
				t.Fatalf("clean: %v %v", existed, err)
			}
			if _, err := root.Lstat(".work/tmp"); !errors.Is(err, fs.ErrNotExist) {
				t.Fatal("temporary directory survived", err)
			}
			requireText(t, root, ".work/refs/source", "keep")
		})
	}

	// Everything that does guard the deletion still refuses it.
	for name, tc := range map[string]struct {
		damage func(*os.Root) error
		want   string
	}{
		"foreign marker":     {func(root *os.Root) error { return root.WriteFile(".work/.faber-tmp", []byte("mine\n"), 0o600) }, "unrecognized .work/tmp/"},
		"missing marker":     {func(root *os.Root) error { return root.Remove(".work/.faber-tmp") }, "unrecognized .work/tmp/"},
		"unprotected":        {func(root *os.Root) error { return root.WriteFile(".gitignore", []byte("dist/\n"), 0o600) }, "Run `faber work prepare` to add the rule"},
		"negated":            {func(root *os.Root) error { return root.WriteFile(".gitignore", []byte("/.work/\n!/.work/\n"), 0o600) }, ".gitignore rules for .work/"},
		"linked temporary":   {func(root *os.Root) error { return relink(root, ".work/tmp") }, "symlink"},
		"linked workspace":   {func(root *os.Root) error { return relink(root, ".work") }, "symlink"},
		"linked ignore file": {func(root *os.Root) error { return relink(root, ".gitignore") }, "symlink"},
	} {
		t.Run(name, func(t *testing.T) {
			root := adopt(t)
			if err := tc.damage(root); err != nil {
				t.Fatal(err)
			}
			for _, preview := range []bool{true, false} {
				if _, err := workspace.Clean(root, preview); err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("preview=%v: expected %q, got %v", preview, tc.want, err)
				}
			}
			for _, kept := range []string{"moved/tmp/result", "moved/result", ".work/tmp/result"} {
				if data, err := root.ReadFile(kept); err == nil && string(data) == "discard" {
					return
				}
			}
			t.Fatal("refused clean removed the temporary files")
		})
	}
}

// relink moves name aside and leaves a symbolic link to it in its place.
func relink(root *os.Root, name string) error {
	if err := root.Rename(name, "moved"); err != nil {
		return err
	}
	return root.Symlink(filepath.Join(root.Name(), "moved"), name)
}

func TestWorkspaceRefusals(t *testing.T) {
	for _, name := range []string{"tracked before adoption", "deleted policy", "missing Git", "file", "symbolic link", "hard link", "read-only", "exposed references", "unknown marker", "unowned tmp"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			root := openRoot(t, dir)
			runGit(t, dir, "init", "-q")
			var err error
			switch name {
			case "tracked before adoption":
				root.Mkdir(".work", 0o700)
				write(t, root, ".work/prior", "old")
				runGit(t, dir, "add", "-f", "--", ".work/prior")
			case "deleted policy":
				write(t, root, ".gitignore", "prior")
				runGit(t, dir, "add", "--", ".gitignore")
				err = root.Remove(".gitignore")
			case "missing Git":
				t.Setenv("PATH", "")
			case "file":
				write(t, root, ".work", "prior")
			case "symbolic link":
				write(t, root, "team", "keep")
				err = root.Symlink("team", ".gitignore")
			case "hard link":
				write(t, root, "team", "keep")
				err = root.Link("team", ".gitignore")
			case "read-only":
				write(t, root, ".gitignore", "keep")
				err = root.Chmod(".gitignore", 0o444)
			case "exposed references":
				err = root.MkdirAll(".work/refs", 0o700)
			case "unknown marker":
				write(t, root, ".gitignore", ".work/\n")
				root.Mkdir(".work", 0o700)
				write(t, root, ".work/.faber-tmp", "prior")
			case "unowned tmp":
				write(t, root, ".gitignore", ".work/\n")
				root.MkdirAll(".work/tmp", 0o700)
				write(t, root, ".work/tmp/prior", "prior")
			}
			if err != nil {
				t.Fatal(err)
			}
			r, err := updater.Init(dir, updater.InitOptions{})
			if err != nil || r.OK || len(r.Blockers) == 0 || len(r.Applied) > 0 {
				t.Fatalf("unexpected report %+v %v", r, err)
			}
			if _, err := root.Lstat(".faber.json"); !errors.Is(err, fs.ErrNotExist) {
				t.Fatal("manifest written")
			}
		})
	}
}

func TestConcurrentPolicyEdit(t *testing.T) {
	dir := t.TempDir()
	root := openRoot(t, dir)
	write(t, root, ".gitignore", "# before\n")
	plan, err := workspace.Inspect(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Prepare(root); err != nil {
		t.Fatal(err)
	}
	write(t, root, ".gitignore", "# new edit\n")
	var applied []string
	if err := plan.Apply(root, &applied); err == nil || len(applied) != 0 {
		t.Fatal("overwrote concurrent change")
	}
	requireText(t, root, ".gitignore", "# new edit\n")
	lock, err := safefs.Lock(root)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if _, err := updater.Init(dir, updater.InitOptions{}); err == nil || !strings.Contains(err.Error(), "lock") {
		t.Fatalf("concurrent adoption: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".work")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("concurrent write")
	}
}

func TestProtectionChangedBeforeProvisioning(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	root := openRoot(t, dir)
	write(t, root, ".gitignore", "/.work/\n")
	plan, err := workspace.Inspect(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Prepare(root); err != nil {
		t.Fatal(err)
	}
	write(t, root, ".gitignore", "!/.work/\n")
	var applied []string
	if err := plan.Apply(root, &applied); err == nil || len(applied) != 0 {
		t.Fatal("created workspace without protection", applied, err)
	}
	requireText(t, root, ".gitignore", "!/.work/\n")
	if _, err := root.Lstat(".work"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("exposed local material", err)
	}
}

func TestCloneWithForeignTemporaries(t *testing.T) {
	dir := t.TempDir()
	root := openRoot(t, dir)
	if r, err := updater.Init(dir, updater.InitOptions{}); err != nil || !r.OK {
		t.Fatal(r, err)
	}
	if err := root.RemoveAll(".work"); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.Clean(root, false); err != nil {
		t.Fatal(err)
	}
	root.MkdirAll(".work/tmp", 0o700)
	write(t, root, ".work/tmp/foreign", "prior")
	if _, err := workspace.Clean(root, false); err == nil {
		t.Fatal("claimed foreign temporary files")
	}
	// Preparing the checkout does not claim them either, in a preview or for real.
	for _, preview := range []bool{true, false} {
		if paths, err := workspace.Prepare(root, preview); err == nil || !strings.Contains(err.Error(), "refusing to claim existing material") {
			t.Fatalf("preview=%v: claimed foreign temporary files: %v %v", preview, paths, err)
		}
	}
	requireText(t, root, ".work/tmp/foreign", "prior")
	if _, err := root.Lstat(".work/.faber-tmp"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a refused preparation wrote the marker: %v", err)
	}
	if err := root.Rename(".work/tmp", "saved"); err != nil {
		t.Fatal(err)
	}
	if paths, err := workspace.Prepare(root, false); err != nil || len(paths) == 0 {
		t.Fatal(paths, err)
	}
	write(t, root, ".work/tmp/new", "temporary")
	if existed, err := workspace.Clean(root, false); err != nil || !existed {
		t.Fatal(existed, err)
	}
	requireText(t, root, "saved/foreign", "prior")
}

func TestInheritGitExceptions(t *testing.T) {
	for _, tc := range []struct{ name, sub, file, rule string }{
		{"folded", "", ".gitignore", "!/.WORK/\n"},
		{"local", "", ".git/info/exclude", "!/.work/\n"},
		{"config", "", "exclusions", "!/.w*/\n"},
		{"parent", "subdir", ".gitignore", "!/subdir/.work/\n"},
		{"recursive", "team/subdir", ".gitignore", "!**/.work/\n"},
		{"nested", "team/subdir", "team/.gitignore", "!subdir/.work/\n"},
	} {
		for _, state := range []string{"missing", "present"} {
			t.Run(tc.name+"/"+state, func(t *testing.T) {
				top := t.TempDir()
				runGit(t, top, "init", "-q")
				project := filepath.Join(top, tc.sub)
				if err := os.MkdirAll(project, 0o700); err != nil {
					t.Fatal(err)
				}
				if state == "present" {
					if err := os.Mkdir(filepath.Join(project, ".work"), 0o700); err != nil {
						t.Fatal(err)
					}
				}
				root := openRoot(t, top)
				write(t, root, tc.file, tc.rule)
				runGit(t, top, "config", "--local", "core.ignorecase", "true")
				if tc.file == "exclusions" {
					runGit(t, top, "config", "--local", "core.excludesFile", filepath.Join(top, tc.file))
				}
				for _, preview := range []bool{true, false} {
					r, err := updater.Init(project, updater.InitOptions{DryRun: preview})
					if err != nil || r.OK || r.CanApply || len(r.Applied) > 0 || len(r.Blockers) == 0 {
						t.Fatalf("ignored exception: %v %+v", err, r)
					}
					requireText(t, root, tc.file, tc.rule)
					for _, name := range []string{".work", ".work/tmp", ".work/refs", ".work/.faber-tmp", ".gitignore", ".agents", "specs", ".faber.json", ".git/index"} {
						full := filepath.Join(tc.sub, name)
						if name == ".git/index" {
							full = name
						}
						if full == tc.file || (state == "present" && name == ".work") {
							continue
						}
						if _, err := root.Lstat(full); !errors.Is(err, fs.ErrNotExist) {
							t.Fatal("unexpected write", full, err)
						}
					}
				}
			})
		}
	}
}

func TestPreserveCaseInsensitivePolicy(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "--local", "core.ignorecase", "true")
	root := openRoot(t, dir)
	const policy = "# Team\n/.WORK/\n"
	write(t, root, ".gitignore", policy)
	for _, preview := range []bool{true, false} {
		r, err := updater.Init(dir, updater.InitOptions{DryRun: preview})
		if err != nil || !r.OK || !r.CanApply {
			t.Fatal(err, r)
		}
		requireText(t, root, ".gitignore", policy)
	}
}

func TestUnrelatedInheritedExclusions(t *testing.T) {
	top := t.TempDir()
	runGit(t, top, "init", "-q")
	root := openRoot(t, top)
	write(t, root, ".gitignore", "!/other/.work/\n!**/docs/\n")
	dir := filepath.Join(top, "project")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	r, err := updater.Init(dir, updater.InitOptions{})
	if err != nil || !r.OK {
		t.Fatal(err, r)
	}
	requireText(t, root, ".gitignore", "!/other/.work/\n!**/docs/\n")
	requireText(t, root, "project/.gitignore", "/.work/\n")
}

// gitHome points the code under test at a private Git configuration directory.
func gitHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	if err := os.MkdirAll(filepath.Join(home, ".config", "git"), 0o700); err != nil {
		t.Fatal(err)
	}
	return home
}

func TestGlobalExclusionsFile(t *testing.T) {
	adopt := func(t *testing.T) (updater.Report, *os.Root) {
		t.Helper()
		dir := t.TempDir()
		runGit(t, dir, "init", "-q")
		r, err := updater.Init(dir, updater.InitOptions{})
		if err != nil {
			t.Fatal(err)
		}
		return r, openRoot(t, dir)
	}
	link := func(t *testing.T, home, content string) {
		t.Helper()
		target := filepath.Join(home, "dotfiles", "gitignore")
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(home, ".config", "git", "ignore")); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("symbolic link managed by dotfiles", func(t *testing.T) {
		link(t, gitHome(t), ".DS_Store\n*.swp\n")
		r, root := adopt(t)
		if !r.OK || len(r.Blockers) != 0 {
			t.Fatalf("a linked global ignore file blocked adoption: %+v", r)
		}
		requireText(t, root, ".gitignore", "/.work/\n")
	})
	t.Run("link to nothing", func(t *testing.T) {
		home := gitHome(t)
		if err := os.Symlink(filepath.Join(home, "gone"), filepath.Join(home, ".config", "git", "ignore")); err != nil {
			t.Fatal(err)
		}
		if r, _ := adopt(t); !r.OK {
			t.Fatalf("Git treats a dangling link as no file: %+v", r)
		}
	})
	t.Run("configuration directory is a file", func(t *testing.T) {
		home := gitHome(t)
		if err := os.Remove(filepath.Join(home, ".config", "git")); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(home, ".config", "git"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if r, _ := adopt(t); !r.OK {
			t.Fatalf("Git treats this as no file: %+v", r)
		}
	})

	// The link is followed, so an exception behind it still blocks adoption.
	for name, tc := range map[string]struct {
		prepare func(t *testing.T, home string)
		want    string
	}{
		"exception behind the link": {
			func(t *testing.T, home string) { link(t, home, "*.swp\n!.work/\n") },
			"resolve inherited Git exception for .work in ",
		},
		"link loop": {
			func(t *testing.T, home string) {
				file := filepath.Join(home, ".config", "git", "ignore")
				if err := os.Symlink(file, file); err != nil {
					t.Fatal(err)
				}
			},
			"cannot read the Git exclusions file ",
		},
		"directory": {
			func(t *testing.T, home string) {
				if err := os.Mkdir(filepath.Join(home, ".config", "git", "ignore"), 0o700); err != nil {
					t.Fatal(err)
				}
			},
			// Git refuses the directory first. Its own explanation reaches the user.
			"cannot verify Git checkout (git check-ignore): fatal: ",
		},
		"private notes behind the link": {
			func(t *testing.T, home string) {
				notes := filepath.Join(home, "project", ".work", "notes")
				if err := os.MkdirAll(notes, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(notes, "ignore"), []byte("*.swp\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(notes, "ignore"), filepath.Join(home, ".config", "git", "ignore")); err != nil {
					t.Fatal(err)
				}
			},
			"private notes cannot serve as the Git exclusions file ",
		},
	} {
		t.Run(name, func(t *testing.T) {
			home := gitHome(t)
			tc.prepare(t, home)
			r, root := adopt(t)
			file := filepath.Join(home, ".config", "git", "ignore")
			if r.OK || len(r.Blockers) != 1 || !strings.Contains(r.Blockers[0], tc.want) || !strings.Contains(r.Blockers[0], file) {
				t.Fatalf("expected %q naming %s, got %+v", tc.want, file, r.Blockers)
			}
			for _, raw := range []string{"openat", "open ", "path escapes"} {
				if strings.Contains(r.Blockers[0], raw) {
					t.Fatalf("system call text in %q", r.Blockers[0])
				}
			}
			if _, err := root.Lstat(".faber.json"); !errors.Is(err, fs.ErrNotExist) {
				t.Fatal("blocked adoption wrote the manifest")
			}
		})
	}
}

func TestLinkedParentIgnoreFile(t *testing.T) {
	top := t.TempDir()
	runGit(t, top, "init", "-q")
	root := openRoot(t, top)
	write(t, root, "shared-ignore", "dist/\n")
	if err := root.Symlink("shared-ignore", ".gitignore"); err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(top, "service")
	if err := os.Mkdir(project, 0o700); err != nil {
		t.Fatal(err)
	}
	r, err := updater.Init(project, updater.InitOptions{})
	want := filepath.Join(top, ".gitignore") + " is a symbolic link, which Git does not read. Replace it with a regular file first"
	if err != nil || r.OK || len(r.Blockers) != 1 || r.Blockers[0] != want {
		t.Fatalf("expected %q, got %+v %v", want, r.Blockers, err)
	}
	// The same policy in a regular file is read and accepted.
	if err := root.Remove(".gitignore"); err != nil {
		t.Fatal(err)
	}
	write(t, root, ".gitignore", "dist/\n")
	if r, err := updater.Init(project, updater.InitOptions{}); err != nil || !r.OK {
		t.Fatalf("regular parent ignore file: %+v %v", r, err)
	}
}

func TestGitFailureCarriesItsReason(t *testing.T) {
	dir := t.TempDir()
	root := openRoot(t, dir)
	write(t, root, ".git", "gitdir: "+filepath.Join(dir, "missing")+"\n")
	_, err := workspace.Inspect(root)
	if err == nil || !strings.HasPrefix(err.Error(), "cannot verify Git checkout (git config): fatal: ") || !strings.Contains(err.Error(), filepath.Join(dir, ".git")) {
		t.Fatalf("expected Git's own reason, got %v", err)
	}
	if strings.Contains(err.Error(), "exit status") {
		t.Fatalf("bare exit status in %q", err)
	}
	// A healthy checkout reports nothing.
	healthy := t.TempDir()
	runGit(t, healthy, "init", "-q")
	if _, err := workspace.Inspect(openRoot(t, healthy)); err != nil {
		t.Fatal(err)
	}
}

// Only .work/ is the workspace. Root directories named like its children
// belong to the team: they neither block adoption nor get cleaned.
func TestOnlyWorkIsTheWorkspace(t *testing.T) {
	for _, policy := range []string{"", "/.work/\n"} {
		dir := t.TempDir()
		runGit(t, dir, "init", "-q")
		root := openRoot(t, dir)
		if policy != "" {
			write(t, root, ".gitignore", policy)
		}
		for _, name := range []string{"refs", "tmp"} {
			if err := root.Mkdir(name, 0o700); err != nil {
				t.Fatal(err)
			}
			write(t, root, name+"/kept", "team file")
		}
		r, err := updater.Init(dir, updater.InitOptions{})
		if err != nil || !r.OK {
			t.Fatalf("policy %q: the team's root directories blocked adoption: %+v %v", policy, r, err)
		}
		requireText(t, root, ".gitignore", "/.work/\n")
		requireText(t, root, "refs/kept", "team file")
		requireText(t, root, "tmp/kept", "team file")
		if _, err := workspace.Clean(root, false); err != nil {
			t.Fatal(err)
		}
		requireText(t, root, "tmp/kept", "team file")
	}
}

// A new clone of an adopted project has no .work/, because Git never carries it. One
// preparation makes it ready, a preview writes nothing, and a second run finds nothing
// left to do. A checkout that lost the ignore rule gets it back the same way.
func TestPrepareMakesACloneReady(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	root := openRoot(t, dir)
	if r, err := updater.Init(dir, updater.InitOptions{}); err != nil || !r.OK {
		t.Fatal(r, err)
	}
	if err := root.RemoveAll(".work"); err != nil {
		t.Fatal(err)
	}
	want := []string{".work", ".work/tmp", ".work/refs", ".work/.faber-tmp"}

	planned, err := workspace.Prepare(root, true)
	if err != nil || !slices.Equal(planned, want) {
		t.Fatalf("preview: %v %v", planned, err)
	}
	if _, err := root.Lstat(".work"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a preview wrote .work/: %v", err)
	}
	written, err := workspace.Prepare(root, false)
	if err != nil || !slices.Equal(written, want) {
		t.Fatalf("prepare: %v %v", written, err)
	}
	if again, err := workspace.Prepare(root, false); err != nil || len(again) != 0 {
		t.Fatalf("second run: %v %v", again, err)
	}
	// The marker is what lets clean remove the temporary directory.
	write(t, root, ".work/tmp/coverage.out", "mode: atomic\n")
	if existed, err := workspace.Clean(root, false); err != nil || !existed {
		t.Fatal(existed, err)
	}

	// Without the rule Git could commit local material, so the rule comes first. The
	// workspace is in use by then: what it holds stays where it is.
	if err := root.Mkdir(".work/tmp", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := root.Mkdir(".work/notes", 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, root, ".work/tmp/coverage.out", "mode: atomic\n")
	write(t, root, ".work/notes/idea.md", "mine\n")
	write(t, root, ".gitignore", "dist/\n")
	if err := workspace.RequireProtection(root); err == nil {
		t.Fatal("a checkout without the rule counted as protected")
	}
	restored, err := workspace.Prepare(root, false)
	if err != nil || !slices.Equal(restored, []string{".gitignore"}) {
		t.Fatalf("restore the rule: %v %v", restored, err)
	}
	requireText(t, root, ".gitignore", "dist/\n/.work/\n")
	requireText(t, root, ".work/tmp/coverage.out", "mode: atomic\n")
	requireText(t, root, ".work/notes/idea.md", "mine\n")
	if err := workspace.RequireProtection(root); err != nil {
		t.Fatal(err)
	}

	// The marker is what tells Faber's workspace from somebody else's directory. Without
	// it, or with another text in it, the rule stays out and nothing is written.
	for name, damage := range map[string]func() error{
		"no marker":      func() error { return root.Remove(".work/.faber-tmp") },
		"foreign marker": func() error { return root.WriteFile(".work/.faber-tmp", []byte("mine\n"), 0o600) },
	} {
		write(t, root, ".gitignore", "dist/\n")
		if err := damage(); err != nil {
			t.Fatal(err)
		}
		for _, preview := range []bool{true, false} {
			if paths, err := workspace.Prepare(root, preview); err == nil {
				t.Fatalf("%s, preview=%v: claimed a directory Faber did not mark: %v", name, preview, paths)
			}
		}
		requireText(t, root, ".gitignore", "dist/\n")
	}
}

// A plan is checked again when it is applied. Between the two steps another process may
// replace the marker or put files in a workspace that was empty, and then the ignore rule
// must stay out: Faber would be hiding material it never saw.
func TestWorkspaceChangedBeforeProtection(t *testing.T) {
	for name, tc := range map[string]struct {
		marked bool
		change func(root *os.Root) error
		want   string
	}{
		"marker replaced": {true, func(root *os.Root) error {
			return root.WriteFile(".work/.faber-tmp", []byte("mine\n"), 0o600)
		}, "workspace marker changed since planning"},
		"material arrived": {false, func(root *os.Root) error {
			if err := root.Mkdir(".work", 0o700); err != nil {
				return err
			}
			return root.WriteFile(".work/keep.txt", []byte("mine\n"), 0o600)
		}, "refusing to claim existing material in .work/"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			runGit(t, dir, "init", "-q")
			root := openRoot(t, dir)
			if tc.marked {
				if _, err := workspace.Prepare(root, false); err != nil {
					t.Fatal(err)
				}
			}
			write(t, root, ".gitignore", "dist/\n")
			plan, err := workspace.Inspect(root)
			if err != nil {
				t.Fatal(err)
			}
			if err := plan.Prepare(root); err != nil {
				t.Fatal(err)
			}
			if err := tc.change(root); err != nil {
				t.Fatal(err)
			}
			var applied []string
			if err := plan.Apply(root, &applied); err == nil || !strings.Contains(err.Error(), tc.want) || len(applied) != 0 {
				t.Fatalf("applied %v, error %v, want %q", applied, err, tc.want)
			}
			requireText(t, root, ".gitignore", "dist/\n")
		})
	}
}

// A person may prepare the workspace and use it before adopting the project. The marker
// says the directory is Faber's, so the adoption keeps what is there, with or without
// the ignore rule in place.
func TestAdoptionKeepsAPreparedWorkspace(t *testing.T) {
	for _, ruleLost := range []bool{false, true} {
		dir := t.TempDir()
		runGit(t, dir, "init", "-q")
		root := openRoot(t, dir)
		if _, err := workspace.Prepare(root, false); err != nil {
			t.Fatal(err)
		}
		if err := root.Mkdir(".work/notes", 0o700); err != nil {
			t.Fatal(err)
		}
		write(t, root, ".work/tmp/run.log", "output\n")
		write(t, root, ".work/notes/idea.md", "mine\n")
		if ruleLost {
			if err := root.Remove(".gitignore"); err != nil {
				t.Fatal(err)
			}
		}
		r, err := updater.Init(dir, updater.InitOptions{})
		if err != nil || !r.OK {
			t.Fatalf("rule lost=%v: %v %+v", ruleLost, err, r.Blockers)
		}
		requireText(t, root, ".gitignore", "/.work/\n")
		requireText(t, root, ".work/tmp/run.log", "output\n")
		requireText(t, root, ".work/notes/idea.md", "mine\n")
	}
}
