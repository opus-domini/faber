package safefs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
)

// SameFileMetadata checks the identity, ownership and stat fields of an
// inspected input. ACLs need a separate check on the open file.
func SameFileMetadata(before, after os.FileInfo) bool {
	return os.SameFile(before, after) && sameOwner(before, after) &&
		before.Mode() == after.Mode() && before.Size() == after.Size() && before.ModTime().Equal(after.ModTime())
}

func sameOwner(a, b os.FileInfo) bool {
	first, second := a.Sys().(*syscall.Stat_t), b.Sys().(*syscall.Stat_t)
	return first.Uid == second.Uid && first.Gid == second.Gid
}

// macOS inherits the directory group. Linux normally uses the effective
// group unless the directory has setgid. Check the actual staged file too,
// since a mount can override the default.
func creationGroup(dir os.FileInfo) int {
	if runtime.GOOS == "darwin" || dir.Mode()&os.ModeSetgid != 0 {
		return int(dir.Sys().(*syscall.Stat_t).Gid)
	}
	return os.Getegid()
}

// CreationPermissions describes a new file under the nearest existing
// parent, without creating a directory or a probe file.
func CreationPermissions(root *os.Root, rel string, mode os.FileMode) (string, error) {
	parent, err := writableParent(root, rel)
	if err != nil {
		return "", err
	}
	dir, err := checkParent(root, parent)
	if err != nil {
		return "", fmt.Errorf("cannot verify inherited permissions for %s: %w", rel, err)
	}
	return fmt.Sprintf("%d:%d:%o", os.Geteuid(), creationGroup(dir), mode), nil
}

func checkCreation(root *os.Root, dest string, stage *os.File, original os.FileInfo) error {
	dir, err := checkParent(root, filepath.Dir(dest))
	if err != nil {
		return err
	}
	st := original.Sys().(*syscall.Stat_t)
	if int(st.Uid) != os.Geteuid() || int(st.Gid) != creationGroup(dir) {
		return fmt.Errorf("unexpected owner or group of staged file for %s", dest)
	}
	return checkAccess(stage, original)
}

func checkParent(root *os.Root, path string) (os.FileInfo, error) {
	parent, err := root.OpenFile(path, os.O_RDONLY|syscall.O_DIRECTORY, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = parent.Close() }()
	dir, err := parent.Stat()
	if err != nil {
		return nil, err
	}
	return dir, checkAccess(parent, dir)
}

// StatForReplacement refuses permissions a new file cannot safely reproduce.
// The staged file's actual owner and group must also match before use.
func StatForReplacement(root *os.Root, rel string) (os.FileInfo, error) {
	info, err := statTarget(root, rel)
	if err != nil {
		return nil, err
	}
	dir, err := checkParent(root, filepath.Dir(rel))
	if err != nil {
		return nil, fmt.Errorf("cannot verify inherited permissions for %s: %w", rel, err)
	}
	if int(info.Sys().(*syscall.Stat_t).Gid) != creationGroup(dir) {
		return nil, fmt.Errorf("cannot preserve group of %s", rel)
	}
	return info, nil
}

func statTarget(root *os.Root, rel string) (os.FileInfo, error) {
	info, err := StatSingleLink(root, rel)
	if err != nil {
		return nil, err
	}
	if info.Mode() != info.Mode().Perm() {
		return nil, fmt.Errorf("cannot preserve special mode bits on %s", rel)
	}
	if info.Mode().Perm()&0o200 == 0 {
		return nil, fmt.Errorf("cannot replace read-only file %s", rel)
	}
	if int(info.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		return nil, fmt.Errorf("cannot preserve owner of %s", rel)
	}
	file, err := root.OpenFile(rel, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	if err := checkAccess(file, info); err != nil {
		return nil, fmt.Errorf("cannot preserve permissions on %s: %w", rel, err)
	}
	current, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !SameFileMetadata(info, current) {
		return nil, fmt.Errorf("file changed while checking permissions on %s", rel)
	}
	return info, nil
}

// Inspect both inodes before writing any candidate bytes and again after
// verification. A default directory ACL can grant access to a new file
// even when the original has no ACL and both files have the same mode.
func checkReplacement(root *os.Root, dest string, stage *os.File, original os.FileInfo, perm os.FileMode) (os.FileInfo, error) {
	if err := checkAccess(stage, original); err != nil {
		return nil, fmt.Errorf("cannot preserve staged permissions for %s: %w", dest, err)
	}
	current, err := statTarget(root, dest)
	if err != nil {
		return nil, err
	}
	if current.Mode() != perm || !sameOwner(current, original) {
		return nil, fmt.Errorf("cannot preserve owner, group and mode of %s", dest)
	}
	return current, nil
}

var errACL = errors.New("extended ACL is present")
