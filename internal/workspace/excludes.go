package workspace

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/opus-domini/faber/internal/safefs"
)

// Git can omit a directory-only negation from check-ignore until the directory
// exists. Before adding a new project rule, also check inherited exceptions
// without creating a probe directory or touching the index.
func checkInheritedRules(dir string) error {
	paths, err := git(dir, "", "rev-parse", "--show-toplevel", "--path-format=absolute", "--git-path", "info/exclude")
	if err != nil {
		return err
	}
	top, exclude, ok := strings.Cut(strings.TrimSuffix(string(paths), "\n"), "\n")
	if !ok || !filepath.IsAbs(top) || !filepath.IsAbs(exclude) || strings.Contains(exclude, "\n") {
		return errors.New("cannot locate inherited Git ignore policies")
	}
	global, err := excludesFile(dir, top)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(top, dir)
	if err != nil || !filepath.IsLocal(rel) {
		return errors.New("cannot resolve the project within its Git checkout")
	}
	target := filepath.ToSlash(filepath.Join(rel, workDir))
	// Git follows a symbolic link for these two files, as dotfile managers create.
	for _, source := range []string{global, exclude} {
		if err := checkExceptions(source, target, true); err != nil {
			return err
		}
	}
	for rel != "." {
		rel = filepath.Dir(rel)
		base := filepath.Join(top, rel)
		name, err := filepath.Rel(base, filepath.Join(dir, workDir))
		if err != nil {
			return err
		}
		if err := checkExceptions(filepath.Join(base, ignoreFile), filepath.ToSlash(name), false); err != nil {
			return err
		}
	}
	return nil
}

func excludesFile(dir, top string) (string, error) {
	value, err := git(dir, "", "config", "--null", "--path", "--get", "core.excludesFile")
	if err != nil {
		return "", err
	}
	if len(value) > 0 {
		file := strings.TrimSuffix(string(value), "\x00")
		if file == "" || filepath.IsAbs(file) {
			return file, nil
		}
		return filepath.Join(top, file), nil
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "git", "ignore"), nil
}

// checkExceptions refuses an ignore file with a rule that could expose .work/.
func checkExceptions(file, target string, follow bool) error {
	data, err := readExclusions(file, follow)
	if err != nil {
		return err
	}
	for line := range strings.SplitSeq(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
		if pattern, ok := strings.CutPrefix(line, "!"); ok && couldMatchDirectory(pattern, target) {
			return fmt.Errorf("resolve inherited Git exception for %s in %s before adopting", target, file)
		}
	}
	return nil
}

// readExclusions reads one ignore file the way Git does and returns nothing
// for a file Git would not find. follow is false for a .gitignore inside the
// checkout, which Git refuses to read through a link.
func readExclusions(file string, follow bool) ([]byte, error) {
	if file == "" || file == os.DevNull {
		return nil, nil
	}
	flags := os.O_RDONLY | syscall.O_NONBLOCK
	if !follow {
		flags |= syscall.O_NOFOLLOW
	}
	f, err := os.OpenFile(file, flags, 0) //nolint:gosec // Git names this file. It is read, never executed.
	switch {
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		return nil, nil
	case !follow && errors.Is(err, syscall.ELOOP):
		return nil, fmt.Errorf("%s is a symbolic link, which Git does not read. Replace it with a regular file before adopting", file)
	case err != nil:
		return nil, unreadable(file, err)
	}
	defer func() { _ = f.Close() }()
	if actual, err := filepath.EvalSymlinks(file); err != nil {
		return nil, unreadable(file, err)
	} else if private(file) || private(actual) {
		return nil, fmt.Errorf("private notes cannot serve as the Git exclusions file %s", file)
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("expected a regular Git exclusions file at %s", file)
	}
	const maxSize = 1 << 20
	data, err := io.ReadAll(io.LimitReader(f, maxSize+1))
	if err != nil {
		return nil, unreadable(file, err)
	}
	if len(data) > maxSize {
		return nil, fmt.Errorf("cannot verify the Git exclusions file %s. It is larger than 1 MiB", file)
	}
	return data, nil
}

func private(file string) bool {
	return strings.Contains(filepath.ToSlash(filepath.Clean(file)), "/.work/notes/")
}

func unreadable(file string, err error) error {
	return fmt.Errorf("cannot read the Git exclusions file %s: %w", file, safefs.Cause(err))
}

func couldMatchDirectory(rule, target string) bool {
	pattern := strings.TrimSuffix(strings.TrimRight(rule, "\r "), "/")
	if !strings.Contains(pattern, "/") || strings.Contains(pattern, "**") {
		// Match unanchored basenames. For recursive wildcards, conservatively
		// reject a possible exception even if its prefix is inconclusive.
		pattern, target = path.Base(pattern), path.Base(target)
	}
	pattern = strings.TrimPrefix(pattern, "/")
	match, err := path.Match(strings.ToLower(pattern), strings.ToLower(target))
	return match || err != nil || strings.Contains(pattern, "[!") || strings.Contains(pattern, "[:")
}
