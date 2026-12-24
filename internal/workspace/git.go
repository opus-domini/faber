package workspace

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/templates"
)

// Check parent directories too. A project in a monorepo still has an index.
func inCheckout(dir string) (bool, error) {
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return false, err
	}
	dir = real
	for {
		_, err := os.Lstat(filepath.Join(dir, ".git"))
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
		parent := filepath.Dir(dir)
		if dir == parent {
			return false, nil
		}
		dir = parent
	}
}

// gitLimit bounds one call of Git, so no command of Faber hangs on it.
var gitLimit = 5 * time.Second

// Only run Git plumbing. Ignore exported repository/config overrides, hooks,
// and filesystem monitors. Visibility must include the user’s ignore rules.
func git(dir, input string, args ...string) ([]byte, error) {
	return gitWith(nil, dir, input, args...)
}

// gitWith returns what Git printed before it failed next to the reason.
func gitWith(env []string, dir, input string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitLimit)
	defer cancel()
	flags := []string{"--no-optional-locks", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=" + os.DevNull, "-c", "core.safecrlf=false", "-c", "core.compression=0"}
	cmd := exec.CommandContext(ctx, "git", append(flags, args...)...) //nolint:gosec // Fixed Git plumbing and canonical paths only.
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(input)
	cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0"}, env...)
	for _, key := range []string{"HOME", "XDG_CONFIG_HOME"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("git %s took more than %s, which is the limit", args[0], gitLimit)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		switch args[0] {
		case "check-ignore", "rev-parse", "config", "symbolic-ref":
			return data, nil
		}
	}
	if err != nil {
		// Git explains the failure on stderr. The exit status alone says nothing.
		if exit != nil {
			if reason := strings.Join(strings.Fields(string(exit.Stderr)), " "); reason != "" {
				return data, fmt.Errorf("cannot verify Git checkout (git %s): %s", args[0], reason)
			}
		}
		return data, fmt.Errorf("cannot verify Git checkout (git %s): %w", args[0], err)
	}
	return data, nil
}

// GitHead names the checked out branch, even before the first commit, or
// the short commit ID of a detached HEAD. Git is optional for the UI.
func GitHead(root *os.Root) (branch, detached string) {
	dir := root.Name()
	if found, err := inCheckout(dir); err != nil || !found {
		return "", ""
	}
	ref, err := git(dir, "", "symbolic-ref", "--quiet", "HEAD")
	if err != nil {
		return "", ""
	}
	if branch, ok := strings.CutPrefix(strings.TrimSpace(string(ref)), "refs/heads/"); ok {
		return branch, ""
	}
	if len(ref) != 0 {
		return "", ""
	}
	id, err := git(dir, "", "rev-parse", "--verify", "--quiet", "--short=8", "HEAD")
	if err != nil {
		return "", ""
	}
	return "", strings.TrimSpace(string(id))
}

// Ignored returns the root entries that Git ignores and does not track, in the
// given order. Outside a checkout Git ignores nothing.
func Ignored(root *os.Root, names []string) ([]string, error) {
	if len(names) == 0 {
		return nil, nil
	}
	dir := root.Name()
	if tracked, err := inCheckout(dir); err != nil || !tracked {
		return nil, err
	}
	// An ignore rule does not hide a file that is already in the index.
	listed, err := git(dir, "", append([]string{"ls-files", "--cached", "-z", "--"}, names...)...)
	if err != nil {
		return nil, err
	}
	tracked := map[string]bool{}
	for file := range strings.SplitSeq(string(listed), "\x00") {
		name, _, _ := strings.Cut(file, "/")
		tracked[name] = true
	}
	hidden, err := git(dir, strings.Join(names, "\x00")+"\x00", "check-ignore", "-z", "--stdin")
	if err != nil {
		return nil, err
	}
	var ignored []string
	for name := range strings.SplitSeq(string(hidden), "\x00") {
		if name != "" && !tracked[name] {
			ignored = append(ignored, name)
		}
	}
	return ignored, nil
}

func checkIndex(dir string, missing bool) error {
	files, err := git(dir, "", "ls-files", "--cached", "-z", "--", ".work", ignoreFile)
	if err != nil {
		return err
	}
	for _, file := range bytes.Split(files, []byte{0}) {
		if len(file) == 0 {
			continue
		}
		if string(file) != ignoreFile {
			return errors.New("tracked material in .work/ requires an ownership decision")
		}
		if missing {
			return errors.New("restore or resolve the deleted .gitignore first")
		}
	}
	head, err := git(dir, "", "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil || len(head) == 0 {
		return err
	}
	deleted, err := git(dir, "", "diff-index", "--cached", "--no-ext-diff", "--no-textconv", "--diff-filter=D", "--name-only", "-z", "HEAD", "--", ignoreFile, ".work")
	if err != nil {
		return err
	}
	if len(deleted) > 0 {
		return errors.New("resolve staged deletions of .gitignore or .work/ before continuing")
	}
	return nil
}

func sharedPaths() ([]string, error) {
	files, err := templates.CanonicalHarnessFiles()
	if err != nil {
		return nil, err
	}
	paths := []string{ignoreFile, manifest.FileName}
	for _, f := range files {
		paths = append(paths, f.Path)
	}
	return paths, nil
}

func checkGit(dir string, missing, protected bool) error {
	if err := checkIndex(dir, missing); err != nil {
		return err
	}
	paths, err := sharedPaths()
	if err != nil {
		return err
	}
	// An ignored path already in the index is still shared.
	hidden, err := git(dir, "", append([]string{"check-ignore", "--"}, paths...)...)
	if err != nil {
		return err
	}
	if len(hidden) > 0 {
		return fmt.Errorf("shared file %q is ignored by Git. Review the project ignore policy", bytes.SplitN(hidden, []byte{10}, 2)[0])
	}
	return checkDirectories(dir, protected)
}

func checkDirectories(dir string, protected bool) error {
	// Even when planning to add the directive, honor an explicit Git negation.
	name := workDir
	if protected {
		name += "/"
	}
	data, err := git(dir, name+"\x00", "check-ignore", "--no-index", "--verbose", "--non-matching", "-z", "--stdin")
	if err != nil {
		return err
	}
	// Verbose, NUL-delimited output has source, line, pattern and path.
	fields := strings.Split(string(data), "\x00")
	if len(fields) != 5 {
		return errors.New("incomplete Git ignore results")
	}
	source, pattern, target := fields[0], fields[2], fields[3]
	if target != name || strings.HasPrefix(pattern, "!") {
		return fmt.Errorf("could not confirm Git ignore policy for %s", name)
	}
	if protected && filepath.Base(source) != ignoreFile {
		return fmt.Errorf("could not confirm shared Git protection for %s", name)
	}
	return nil
}
