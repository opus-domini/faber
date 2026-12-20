package safefs

import (
	"fmt"
	"io"
	"os"
	"syscall"
)

// ProjectIdentity binds a review to this directory even if another checkout
// later occupies the same name. Recheck that the open root is still there.
func ProjectIdentity(root *os.Root) (string, error) {
	info, err := root.Stat(".")
	if err != nil {
		return "", err
	}
	current, err := os.Lstat(root.Name())
	if err != nil || !os.SameFile(info, current) {
		return "", fmt.Errorf("project directory changed during inspection")
	}
	st := info.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d:%d", st.Dev, st.Ino), nil
}

// FileIdentity separates the identity of the inspected inode from the
// permissions a replacement must retain. Keep large numbers exact in JSON.
func FileIdentity(info os.FileInfo) (identity, permissions string) {
	st := info.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d:%d:%d", st.Dev, st.Ino, info.ModTime().UnixNano()), fmt.Sprintf("%d:%d:%o", st.Uid, st.Gid, info.Mode())
}

func singleLink(info os.FileInfo) bool {
	return info.Sys().(*syscall.Stat_t).Nlink == 1
}

// StatSingleLink requires an unaliased regular file within the root.
func StatSingleLink(root *os.Root, rel string) (os.FileInfo, error) {
	info, err := StatRegularNoSymlink(root, rel)
	if err != nil {
		return nil, err
	}
	if !singleLink(info) {
		return nil, fmt.Errorf("hard link not allowed at %s", rel)
	}
	return info, nil
}

// ReadSnapshot checks the path and open descriptor on both sides of the
// bounded read. Refuse aliases even when they name a file inside the root.
func ReadSnapshot(root *os.Root, rel string, limit int) ([]byte, os.FileInfo, error) {
	info, err := StatSingleLink(root, rel)
	if err != nil {
		return nil, nil, err
	}
	if info.Size() > int64(limit) {
		return nil, nil, fmt.Errorf("%s exceeds %d bytes", rel, limit)
	}
	f, err := root.OpenFile(rel, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = f.Close() }()
	opened, err := f.Stat()
	if err != nil || !SameFileMetadata(info, opened) {
		return nil, nil, fmt.Errorf("file changed while opening %s", rel)
	}
	if err := checkAccess(f, opened); err != nil {
		return nil, nil, fmt.Errorf("cannot verify permissions on %s: %w", rel, err)
	}
	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil {
		return nil, nil, err
	}
	current, err := StatRegularNoSymlink(root, rel)
	if err != nil || !SameFileMetadata(info, current) || !singleLink(current) || int64(len(data)) != info.Size() {
		return nil, nil, fmt.Errorf("file changed while reading %s", rel)
	}
	return data, info, nil
}

// CheckPrivateDir verifies a directory owned only by this user with no
// inherited file permissions. It does not claim or modify an existing path.
func CheckPrivateDir(root *os.Root, rel string) error {
	if err := RejectAncestorSymlinks(root, rel+"/entry"); err != nil {
		return err
	}
	dir, err := root.OpenFile(rel, os.O_RDONLY|syscall.O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	info, err := dir.Stat()
	if err != nil {
		return err
	}
	if info.Mode() != os.ModeDir|0o700 || int(info.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		return fmt.Errorf("expected a private directory with mode 0700 at %s", rel)
	}
	return checkAccess(dir, info)
}
