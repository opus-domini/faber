// Package workspace protects local material independently of the project stack.
package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"syscall"

	"github.com/opus-domini/faber/internal/safefs"
)

const (
	ignoreFile = ".gitignore"
	workDir    = ".work"
	tmpDir     = ".work/tmp"
	marker     = ".work/.faber-tmp"
	ownership  = "Faber may remove .work/tmp/ in this checkout.\n"
)

// Plan lists only the writes necessary to prepare this checkout.
type Plan struct {
	Paths      []string
	Git        bool
	original   []byte
	info       fs.FileInfo
	appendRule bool
	// marked: an earlier run wrote the marker, so the workspace already belongs to Faber.
	marked bool
}

// Inspect verifies directory types, repository policy and tracking.
// A missing root directive is repaired by an adoption or by Prepare.
func Inspect(root *os.Root) (Plan, error) {
	var p Plan
	if err := safefs.RejectAncestorSymlinks(root, tmpDir+"/entry"); err != nil {
		return p, err
	}
	for _, dir := range []string{"refs", "notes"} {
		if err := safefs.RejectAncestorSymlinks(root, workDir+"/"+dir+"/entry"); err != nil {
			return p, err
		}
	}
	info, err := safefs.StatRegularNoSymlink(root, ignoreFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return p, err
	}
	if info != nil {
		p.info = info
		p.original, err = root.ReadFile(ignoreFile)
		if err != nil {
			return p, err
		}
	}
	if bytes.IndexByte(p.original, 0) >= 0 {
		return p, errors.New(".gitignore must be a text file")
	}
	p.Git, err = inCheckout(root.Name())
	if err != nil {
		return p, err
	}
	protected, err := p.ignoreRule(root)
	if err != nil {
		return p, err
	}
	p.appendRule = !protected
	if p.Git {
		if err = checkGit(root.Name(), info == nil, protected); err != nil {
			return p, err
		}
	}
	return p, nil
}

// ignoreRule reports whether the root .gitignore already ignores .work/.
func (p *Plan) ignoreRule(root *os.Root) (bool, error) {
	policy := string(p.original)
	if p.Git {
		fold, err := git(root.Name(), "", "config", "--bool", "--get", "core.ignorecase")
		if err != nil {
			return false, err
		}
		if strings.TrimSpace(string(fold)) == "true" {
			policy = strings.ToLower(policy)
		}
	}
	return directoryRule(policy, workDir)
}

// Require an unambiguous rule for the whole root directory. Preserve order.
// Descendant-only patterns cannot prove that the whole directory is private.
func directoryRule(content, name string) (bool, error) {
	var ignored, uncertain bool
	for raw := range strings.SplitSeq(strings.TrimPrefix(content, "\ufeff"), "\n") {
		rule := strings.TrimRight(strings.TrimSuffix(raw, "\r"), " ")
		if rule == "" || strings.HasPrefix(rule, "#") {
			continue
		}
		pattern, negated := strings.CutPrefix(rule, "!")
		pattern = strings.TrimSuffix(strings.TrimPrefix(pattern, "/"), "/")
		pattern = strings.TrimPrefix(pattern, "**/")
		if strings.Contains(pattern, "/") {
			if strings.HasPrefix(pattern, name+"/") && !ignored {
				uncertain = true
			}
			continue
		}
		// A missing directory can hide a directory-only exception from Git,
		// including on case-insensitive checkouts. Never override a possible exception.
		if negated {
			pattern = strings.ToLower(pattern)
		}
		match, err := path.Match(pattern, name)
		// Git uses ! inside a bracket class for negation, unlike path.Match.
		if err != nil || strings.Contains(pattern, "[:") || strings.Contains(pattern, "[!") {
			uncertain = true
			continue
		}
		if match {
			ignored = !negated
			uncertain = negated
		}
	}
	if uncertain {
		return false, fmt.Errorf("resolve ambiguous or negated .gitignore rules for %s/", name)
	}
	return ignored, nil
}

// Protected reports whether the current policy is sufficient without edits.
func (p Plan) Protected() bool { return !p.appendRule }

// Prepare determines whether the checkout can be provisioned without claiming user data.
// A workspace without the marker must be empty. One that carries the marker an earlier run
// wrote already belongs to Faber: a lost ignore rule comes back around it and the
// temporary files stay where they are.
func (p *Plan) Prepare(root *os.Root) error {
	data, err := safefs.ReadRegularNoSymlink(root, marker)
	switch {
	case err == nil && string(data) != ownership:
		return errors.New("unrecognized " + marker + "; preserve it outside .work/ first")
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		return err
	}
	p.marked = err == nil
	if p.appendRule {
		if err := p.allowAppend(root); err != nil {
			return err
		}
		p.Paths = append(p.Paths, ignoreFile)
	}
	for _, dir := range []string{workDir, tmpDir, ".work/refs"} {
		if _, err := root.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
			p.Paths = append(p.Paths, dir)
		} else if err != nil {
			return err
		}
	}
	if p.marked {
		return nil
	}
	if err = empty(root, tmpDir); err != nil {
		return err
	}
	p.Paths = append(p.Paths, marker)
	return nil
}

func (p Plan) allowAppend(root *os.Root) error {
	if p.Git {
		if err := checkInheritedRules(root.Name()); err != nil {
			return err
		}
	}
	if err := p.unclaimed(root); err != nil {
		return err
	}
	if p.info != nil && p.info.Mode().Perm()&0o222 == 0 {
		return errors.New("cannot append to a read-only .gitignore")
	}
	if p.info != nil && p.info.Sys().(*syscall.Stat_t).Nlink != 1 {
		return errors.New("refusing to edit a hard-linked .gitignore")
	}
	return nil
}

func empty(root *os.Root, name string) error {
	dir, err := root.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	_, err = dir.Readdirnames(1)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("refusing to claim existing material in %s/; preserve it outside that directory first", name)
}

// Apply publishes each planned workspace change, reporting completed writes.
func (p Plan) Apply(root *os.Root, applied *[]string) error {
	// Verify the effective policy before publishing any local material, including
	// when a previously valid ignore file has changed since planning.
	verified := false
	for _, name := range p.Paths {
		if name != ignoreFile && !verified {
			current, err := Inspect(root)
			if err != nil {
				return err
			}
			if !current.Protected() {
				return errors.New("workspace protection changed since planning")
			}
			verified = true
		}
		var err error
		switch name {
		case ignoreFile:
			err = p.protect(root)
		case workDir, tmpDir, ".work/refs":
			err = root.Mkdir(name, 0o700)
		case marker:
			if err = empty(root, tmpDir); err == nil {
				err = safefs.CreateFileMode(root, marker, []byte(ownership), 0o600)
			}
		}
		if err != nil {
			return err
		}
		*applied = append(*applied, name)
	}
	return nil
}

// unclaimed refuses to ignore a .work/ that holds material Faber did not put there. A
// workspace Faber marked is its own, so a lost rule may come back around it.
func (p Plan) unclaimed(root *os.Root) error {
	if !p.marked {
		return empty(root, workDir)
	}
	if data, err := safefs.ReadRegularNoSymlink(root, marker); err != nil || string(data) != ownership {
		return errors.New("workspace marker changed since planning")
	}
	return nil
}

func (p Plan) protect(root *os.Root) error {
	if err := p.unclaimed(root); err != nil {
		return err
	}
	if p.info == nil {
		return safefs.CreateFile(root, ignoreFile, []byte("/.work/\n"))
	}
	// Append to the original inode. A temp-file rename could erase another editor's changes.
	f, err := root.OpenFile(ignoreFile, os.O_RDWR|os.O_APPEND|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(info, p.info) || info.Mode() != p.info.Mode() || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		return errors.New(".gitignore changed since planning")
	}
	current, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, p.original) {
		return errors.New(".gitignore edited since planning")
	}
	eol := "\n"
	if bytes.Contains(current, []byte("\r\n")) {
		eol = "\r\n"
	}
	suffix := "/.work/" + eol
	if len(current) > 0 && current[len(current)-1] != '\n' {
		suffix = eol + suffix
	}
	if _, err = f.WriteString(suffix); err != nil {
		return err
	}
	return f.Sync()
}

// RequireProtection fails unless Git is told to ignore .work/. A command that removes or
// vouches for local material calls it first, so nothing kept there can reach a commit.
func RequireProtection(root *os.Root) error {
	state, err := Inspect(root)
	if err != nil {
		return err
	}
	if !state.Protected() {
		return errors.New(".gitignore does not protect .work/. Run `faber work prepare` to add the rule")
	}
	return nil
}

// RequirePrepared checks the ignore policy and ownership before publishing disposable files.
func RequirePrepared(root *os.Root) error {
	if err := RequireProtection(root); err != nil {
		return err
	}
	return requireMarker(root)
}

func requireMarker(root *os.Root) error {
	data, err := safefs.ReadRegularNoSymlink(root, marker)
	if err != nil || string(data) != ownership {
		return errors.New("unrecognized .work/tmp/; preserve its contents and run `faber work prepare` with an empty temporary directory")
	}
	return nil
}

// Prepare makes one checkout ready for local material: it restores the ignore rule when
// the root .gitignore lost it, creates the local directories and writes the marker that
// lets Clean remove .work/tmp/. A new clone needs it once, because Git never carries
// .work/. It returns the paths it wrote, or would write in a preview. After a failure it
// returns the paths written before the error.
func Prepare(root *os.Root, preview bool) ([]string, error) {
	if !preview {
		lock, err := safefs.Lock(root)
		if err != nil {
			return nil, err
		}
		defer func() { _ = lock.Close() }()
	}
	p, err := Inspect(root)
	if err != nil {
		return nil, err
	}
	if err = p.Prepare(root); err != nil {
		return nil, err
	}
	if preview {
		return p.Paths, nil
	}
	applied := []string{}
	err = p.Apply(root, &applied)
	return applied, err
}

// Clean removes only a checkout's designated disposable directory. The ignore
// policy, the directory types, Git tracking and the ownership marker guard the
// deletion. The state of the shared skills does not.
func Clean(root *os.Root, preview bool) (bool, error) {
	if !preview {
		lock, err := safefs.Lock(root)
		if err != nil {
			return false, err
		}
		defer func() { _ = lock.Close() }()
	}
	if err := RequireProtection(root); err != nil {
		return false, err
	}
	if _, err := root.Lstat(tmpDir); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if err := requireMarker(root); err != nil {
		return false, err
	}
	if preview {
		return true, nil
	}
	dir, err := root.OpenRoot(workDir)
	if err != nil {
		return false, err
	}
	defer func() { _ = dir.Close() }()
	return true, dir.RemoveAll("tmp")
}
