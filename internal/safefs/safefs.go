// Package safefs reads and writes project files through an os.Root.
//
// The os.Root confines every operation to the project: the operating system
// refuses a path that leaves it, including through a symbolic link. The
// symlink checks here are a stricter policy on top of that confinement, and
// they are advisory. They inspect the path before the operation and cannot
// rule out a link that appears in between.
//
// A write goes to a temporary file that is synced to disk and then renamed or
// hard-linked into place, so a reader never sees a partial file.
package safefs

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// OpenDir resolves dir to an absolute directory path and opens a confined os.Root on it.
func OpenDir(dir string) (string, *os.Root, error) {
	if strings.TrimSpace(dir) == "" {
		return "", nil, errors.New("directory path must not be blank")
	}
	// filepath.Abs cleans ".." before looking up symlinks and missing components.
	// Resolve the original path exactly as the operating system would.
	if !filepath.IsAbs(dir) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", nil, err
		}
		dir = cwd + string(filepath.Separator) + dir
	}
	absRoot, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", nil, fmt.Errorf("resolve directory path: %w", err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		// os.Stat already returns a *PathError naming the operation and path.
		return "", nil, err
	}
	if !info.IsDir() {
		return "", nil, fmt.Errorf("%s is not a directory", absRoot)
	}
	rootFS, err := os.OpenRoot(absRoot)
	if err != nil {
		// os.OpenRoot already returns a *PathError naming the path.
		return "", nil, fmt.Errorf("open confined root: %w", err)
	}
	return absRoot, rootFS, nil
}

// LockWait is how long a writer waits for another one. A Faber command holds
// the lock for milliseconds, so the wait covers a person and an agent that
// write at the same moment and still fails soon when a command hangs.
const LockWait = 500 * time.Millisecond

// ErrWriterBusy distinguishes contention from a failed filesystem operation.
var ErrWriterBusy = errors.New("cannot lock project for writing: another faber command is writing to it. Run this command again")

// Lock serializes Faber writers without creating a lock file in the project.
// The kernel releases the advisory lock when the caller closes the directory.
func Lock(root *os.Root) (*os.File, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	deadline := time.Now().Add(LockWait)
	for {
		err = syscall.Flock(int(dir.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return dir, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			_ = dir.Close()
			return nil, fmt.Errorf("cannot lock project for writing: %w", err)
		}
		if !time.Now().Before(deadline) {
			_ = dir.Close()
			return nil, ErrWriterBusy
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Cause returns a file error without the system call and path that the
// standard library puts in front, so the caller can name the file itself.
func Cause(err error) error {
	var failed *fs.PathError
	if errors.As(err, &failed) {
		return failed.Err
	}
	return err
}

// CleanRel validates and cleans a slash- or OS-separated relative file path inside a root.
func CleanRel(rel string) (string, error) {
	if strings.TrimSpace(rel) == "" || strings.HasPrefix(rel, "/") || strings.Contains(rel, `\`) {
		return "", fmt.Errorf("unsafe relative path %q", rel)
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if strings.TrimSpace(clean) == "" || filepath.IsAbs(clean) || clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe relative path %q", rel)
	}
	return clean, nil
}

// RejectAncestorSymlinks verifies that no existing directory component above rel is a symlink or regular file.
func RejectAncestorSymlinks(root *os.Root, rel string) error {
	clean, err := CleanRel(rel)
	if err != nil {
		return err
	}
	parts := strings.Split(filepath.ToSlash(clean), "/")
	cur := ""
	for i := range len(parts) - 1 {
		if cur == "" {
			cur = parts[i]
		} else {
			cur = cur + "/" + parts[i]
		}
		info, statErr := root.Lstat(filepath.FromSlash(cur))
		if statErr != nil {
			if errors.Is(statErr, fs.ErrNotExist) {
				return nil
			}
			return fmt.Errorf("stat ancestor %s: %w", cur, statErr)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to traverse symlink directory at %s", cur)
		}
		if !info.IsDir() {
			return fmt.Errorf("expected directory at %s, found regular file", cur)
		}
	}
	return nil
}

// StatRegularNoSymlink validates that rel and all of its ancestor directories exist
// without traversing symlinks, and that rel is a regular file (not a directory).
func StatRegularNoSymlink(root *os.Root, rel string) (os.FileInfo, error) {
	clean, err := CleanRel(rel)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(filepath.ToSlash(clean), "/")
	cur := ""
	for i, part := range parts {
		if cur == "" {
			cur = part
		} else {
			cur = cur + "/" + part
		}
		info, statErr := root.Lstat(filepath.FromSlash(cur))
		if statErr != nil {
			return nil, statErr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("symlink not allowed at %s", cur)
		}
		if i < len(parts)-1 && !info.IsDir() {
			return nil, fmt.Errorf("expected directory at %s", cur)
		}
		if i == len(parts)-1 {
			if info.IsDir() {
				return nil, fmt.Errorf("%s is a directory", filepath.ToSlash(clean))
			}
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("%s is not a regular file", rel)
			}
			return info, nil
		}
	}
	return nil, fmt.Errorf("invalid path %q", rel)
}

// CheckWritable reports whether a write to rel could start: the closest ancestor that
// exists must be a directory with a write bit. A command asks this for every file of a
// plan before the first write. It creates no probe file, so the write itself can still
// fail, for example after a permissions change.
func CheckWritable(root *os.Root, rel string) error {
	_, err := writableParent(root, rel)
	return err
}

func writableParent(root *os.Root, rel string) (string, error) {
	for parent := path.Dir(rel); ; parent = path.Dir(parent) {
		info, err := root.Lstat(parent)
		// A missing directory is judged by its parent, and so is a path below a file:
		// the file is the ancestor that stands in the way.
		if parent != "." && (errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)) {
			continue
		}
		if err != nil {
			return "", err
		}
		if !info.IsDir() || info.Mode().Perm()&0o222 == 0 {
			return "", fmt.Errorf("cannot write %s under %s", rel, parent)
		}
		return parent, nil
	}
}

// ReadRegularNoSymlink reads a regular file confined to root while rejecting symlinks on all path segments.
func ReadRegularNoSymlink(root *os.Root, rel string) ([]byte, error) {
	if _, err := StatRegularNoSymlink(root, rel); err != nil {
		return nil, err
	}
	clean, err := CleanRel(rel)
	if err != nil {
		return nil, err
	}
	return root.ReadFile(clean)
}

// WriteFileAtomic safely writes data to rel inside root using a unique temporary file
// created with O_CREATE|O_EXCL followed by Chmod, Sync and atomic Rename.
// It rejects symlinks on both ancestor directories and the leaf path, and refuses overwriting directories.
func WriteFileAtomic(root *os.Root, rel string, data []byte, perm os.FileMode) error {
	return WriteFileAtomicIf(root, rel, data, perm, nil)
}

// WriteFileAtomicIf calls verify after syncing the temporary file. For a
// guarded replacement, both files must have the same access permissions.
// A failed verification leaves the destination intact.
// Writers that require mutual exclusion must also use the project lock.
func WriteFileAtomicIf(root *os.Root, rel string, data []byte, perm os.FileMode, verify func() error) error {
	return writeFile(root, rel, data, perm, true, verify)
}

// CreateFile publishes a complete new file without replacing a concurrent writer.
func CreateFile(root *os.Root, rel string, data []byte) error {
	return CreateFileMode(root, rel, data, 0o644)
}

// CreateFileIf verifies the inputs after staging, before exclusive publication.
func CreateFileIf(root *os.Root, rel string, data []byte, verify func() error) error {
	return CreateFileModeIf(root, rel, data, 0o644, verify)
}

// CreateFileModeIf checks the inputs before exclusive publication with the requested permissions.
func CreateFileModeIf(root *os.Root, rel string, data []byte, perm os.FileMode, verify func() error) error {
	return writeFile(root, rel, data, perm, false, verify)
}

// CreateFileMode publishes a complete file with the requested permissions exclusively.
func CreateFileMode(root *os.Root, rel string, data []byte, perm os.FileMode) error {
	return writeFile(root, rel, data, perm, false, nil)
}

func writeFile(root *os.Root, rel string, data []byte, perm os.FileMode, replace bool, verify func() error) error {
	clean, err := CleanRel(rel)
	if err != nil {
		return err
	}
	slashRel := filepath.ToSlash(clean)

	if err := RejectAncestorSymlinks(root, clean); err != nil {
		return err
	}
	if info, statErr := root.Lstat(clean); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to overwrite symlink at %s", slashRel)
		}
		if info.IsDir() {
			return fmt.Errorf("refusing to overwrite directory at %s", slashRel)
		}
	} else if !errors.Is(statErr, fs.ErrNotExist) {
		return fmt.Errorf("stat %s: %w", slashRel, statErr)
	}

	parent := filepath.Dir(clean)
	if parent != "." {
		if err := root.MkdirAll(parent, 0o750); err != nil {
			return fmt.Errorf("create parent dir for %s: %w", slashRel, err)
		}
	}

	tmpRel, tmpFile, err := createUniqueTemp(root, parent, filepath.Base(clean))
	if err != nil {
		return fmt.Errorf("create temp file for %s: %w", slashRel, err)
	}
	return publishTemp(root, tmpRel, tmpFile, clean, data, perm, replace, verify)
}

// Keep the descriptor open through verification and cleanup. This pins
// the inode even when another process unlinks or substitutes the path.
func publishTemp(root *os.Root, path string, file *os.File, dest string, data []byte, perm os.FileMode, replace bool, verify func() error) error {
	defer func() { _ = file.Close() }()
	original, err := file.Stat()
	if err != nil {
		return err
	}
	moved := false
	defer func() {
		if !moved {
			removeTemp(root, path, original)
		}
	}()
	var target os.FileInfo
	if verify != nil {
		if replace {
			target, err = checkReplacement(root, dest, file, original, perm)
		} else {
			err = checkCreation(root, dest, file, original)
		}
		if err != nil {
			return err
		}
	}
	if err := syncTemp(file, data, perm); err != nil {
		return fmt.Errorf("write %s: %w", dest, err)
	}
	if verify != nil {
		if err := verify(); err != nil {
			return err
		}
		if err := checkTemp(root, path, file, original, data, perm); err != nil {
			return err
		}
	}
	if !replace {
		return root.Link(path, dest)
	}
	if target != nil {
		current, err := checkReplacement(root, dest, file, original, perm)
		if err != nil {
			return err
		}
		if !SameFileMetadata(target, current) {
			return fmt.Errorf("destination changed before replacing %s", dest)
		}
	}
	if err := root.Rename(path, dest); err != nil {
		return fmt.Errorf("rename temp file to %s: %w", dest, err)
	}
	moved = true
	return nil
}

func removeTemp(root *os.Root, path string, original os.FileInfo) {
	if current, err := StatRegularNoSymlink(root, path); err == nil && os.SameFile(original, current) {
		_ = root.Remove(path)
	}
}

func checkTemp(root *os.Root, path string, file *os.File, original os.FileInfo, data []byte, perm os.FileMode) error {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	body, err := io.ReadAll(io.LimitReader(file, int64(len(data))+1))
	if err != nil {
		return err
	}
	current, err := StatRegularNoSymlink(root, path)
	if err != nil {
		return err
	}
	if !os.SameFile(original, current) || !singleLink(current) || !sameOwner(original, current) || current.Mode() != perm || current.Size() != int64(len(data)) || !bytes.Equal(body, data) {
		return errors.New("staged file changed before publication")
	}
	return checkAccess(file, current)
}

func createUniqueTemp(root *os.Root, parent, base string) (string, *os.File, error) {
	const maxAttempts = 8
	var rnd [8]byte
	for range maxAttempts {
		if _, err := rand.Read(rnd[:]); err != nil {
			return "", nil, fmt.Errorf("generate temp suffix: %w", err)
		}
		name := ".faber-tmp-" + base + "-" + hex.EncodeToString(rnd[:])
		tmpRel := name
		if parent != "." {
			tmpRel = filepath.Join(parent, name)
		}
		f, err := root.OpenFile(tmpRel, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
		if err != nil {
			if errors.Is(err, fs.ErrExist) {
				continue
			}
			return "", nil, err
		}
		return tmpRel, f, nil
	}
	return "", nil, errors.New("exhausted unique temporary filename attempts")
}

func syncTemp(f *os.File, data []byte, perm os.FileMode) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Chmod(perm); err != nil {
		return err
	}
	// Without this a crash after the rename can leave an empty file under the final name.
	return f.Sync()
}
