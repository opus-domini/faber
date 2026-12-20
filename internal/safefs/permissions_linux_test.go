package safefs_test

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/opus-domini/faber/internal/safefs"
)

// The ACL denies one user access even though the other bits permit reads.
// Encode Linux's posix_acl_xattr directly so CI does not need setfacl.
func denialACL() []byte {
	acl := binary.LittleEndian.AppendUint32(nil, 2)
	for _, entry := range []struct {
		tag, perm uint16
		id        uint32
	}{
		{1, 6, 0xffffffff},  // owner
		{2, 0, 65534},       // named user
		{4, 4, 0xffffffff},  // group
		{16, 4, 0xffffffff}, // mask
		{32, 4, 0xffffffff}, // other
	} {
		acl = binary.LittleEndian.AppendUint16(acl, entry.tag)
		acl = binary.LittleEndian.AppendUint16(acl, entry.perm)
		acl = binary.LittleEndian.AppendUint32(acl, entry.id)
	}
	return acl
}

func permissionDraft(t *testing.T, dir string, mode os.FileMode) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	if err := root.WriteFile("draft", []byte("old"), mode); err != nil {
		t.Fatal(err)
	}
	if err := root.Chmod("draft", mode); err != nil {
		t.Fatal(err)
	}
	return root
}

func stagedDraft(t *testing.T, root *os.Root) string {
	t.Helper()
	entries, err := os.ReadDir(root.Name())
	if err != nil || len(entries) != 2 {
		t.Fatal(entries, err)
	}
	stage := entries[0].Name()
	if data, err := root.ReadFile(stage); err != nil || string(data) != "new" {
		t.Fatal("candidate must be staged", string(data), err)
	}
	return stage
}

func TestGuardedReplacementACL(t *testing.T) {
	const access = "system.posix_acl_access"
	const inherited = "system.posix_acl_default"
	for _, change := range []string{"initial", "inherited", "destination", "stage"} {
		t.Run(change, func(t *testing.T) {
			dir := t.TempDir()
			root := permissionDraft(t, dir, 0o644)
			name := filepath.Join(dir, "draft")
			original, err := os.Stat(name)
			if err != nil {
				t.Fatal(err)
			}
			acl := denialACL()
			apply := func(path, attr string) {
				t.Helper()
				if err := syscall.Setxattr(path, attr, acl, 0); err != nil {
					t.Fatal(err)
				}
				if attr == access {
					if info, err := os.Stat(path); err != nil || info.Mode() != 0o644 {
						t.Fatal("the ACL must leave mode 0644", info, err)
					}
				}
			}
			switch change {
			case "initial":
				apply(name, access)
				if _, _, err := safefs.ReadSnapshot(root, "draft", 3); err == nil {
					t.Fatal("the same mode does not prove unchanged permissions")
				}
			case "inherited":
				apply(dir, inherited)
				if _, err := safefs.CreationPermissions(root, "new/nested/record", 0o644); err == nil {
					t.Fatal("a new destination would inherit an ACL")
				}
				if err := safefs.CreateFileIf(root, "record", []byte("candidate"), func() error {
					t.Fatal("staged data in a directory with an inherited ACL")
					return nil
				}); err == nil {
					t.Fatal("inherited ACL accepted")
				}
			}
			afterStaging := change == "stage" || change == "destination"
			if _, err := safefs.StatForReplacement(root, "draft"); (err == nil) != afterStaging {
				t.Fatalf("unexpected preview result: %v", err)
			}
			verified := false
			err = safefs.WriteFileAtomicIf(root, "draft", []byte("new"), 0o644, func() error {
				verified = true
				stage := filepath.Join(dir, stagedDraft(t, root))
				switch change {
				case "destination":
					apply(name, access)
				case "stage":
					apply(stage, access)
				}
				return nil
			})
			if err == nil || verified != afterStaging {
				t.Fatalf("expected refusal at the right boundary, verified=%v err=%v", verified, err)
			}
			assertOriginal(t, root, original)
			if change != "stage" {
				path, attr := name, access
				if change == "inherited" {
					path, attr = dir, inherited
				}
				got := make([]byte, len(acl))
				if n, err := syscall.Getxattr(path, attr, got); err != nil || n != len(acl) || !bytes.Equal(got, acl) {
					t.Fatalf("lost ACL on %s: %x, %v", path, got, err)
				}
			}
		})
	}
}

func assertOriginal(t *testing.T, root *os.Root, original os.FileInfo) {
	t.Helper()
	entries, err := os.ReadDir(root.Name())
	if err != nil || len(entries) != 1 || entries[0].Name() != "draft" {
		t.Fatal("unexpected directory contents", entries, err)
	}
	if data, err := root.ReadFile("draft"); err != nil || string(data) != "old" {
		t.Fatal("changed destination", string(data), err)
	}
	got, err := root.Lstat("draft")
	if err != nil || !os.SameFile(original, got) || got.Mode() != original.Mode() {
		t.Fatal("changed file or permissions", got, err)
	}
}

func TestGuardedReplacementOwnership(t *testing.T) {
	groups, err := os.Getgroups()
	if err != nil {
		t.Fatal(err)
	}
	other := -1
	for _, group := range groups {
		if group != os.Getegid() {
			other = group
			break
		}
	}
	if os.Geteuid() == 0 {
		other = 65534
	}
	if other < 0 {
		t.Skip("requires a supplementary group or permission to chown")
	}
	changes := []string{"initial", "destination", "stage", "inherited group"}
	if os.Geteuid() == 0 {
		changes = append(changes, "owner")
	}
	for _, change := range changes {
		t.Run(change, func(t *testing.T) {
			dir := t.TempDir()
			if change == "inherited group" {
				if err := os.Chown(dir, -1, other); err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(dir, os.ModeSetgid|0o700); err != nil {
					t.Fatal(err)
				}
			}
			root := permissionDraft(t, dir, 0o640)
			var err error
			switch change {
			case "initial":
				err = root.Chown("draft", -1, other)
			case "owner":
				err = root.Chown("draft", 65534, -1)
			}
			if err != nil {
				t.Fatal(err)
			}
			original, err := root.Lstat("draft")
			if err != nil {
				t.Fatal(err)
			}
			afterStaging := change == "stage" || change == "destination"
			if _, err := safefs.StatForReplacement(root, "draft"); (err == nil) != (afterStaging || change == "inherited group") {
				t.Fatalf("unexpected preview result: %v", err)
			}
			verified := false
			err = safefs.WriteFileAtomicIf(root, "draft", []byte("new"), 0o640, func() error {
				verified = true
				stage := stagedDraft(t, root)
				var err error
				switch change {
				case "destination":
					err = root.Chown("draft", -1, other)
				case "stage":
					err = root.Chown(stage, -1, other)
				}
				if err != nil {
					t.Fatal(err)
				}
				return nil
			})
			if change == "inherited group" {
				if err != nil || !verified {
					t.Fatalf("refused matching inherited group: %v", err)
				}
				if data, err := root.ReadFile("draft"); err != nil || string(data) != "new" {
					t.Fatal(string(data), err)
				}
			} else {
				if err == nil || verified != afterStaging {
					t.Fatalf("expected refusal, verified=%v err=%v", verified, err)
				}
				assertOriginal(t, root, original)
			}
			current, err := root.Stat("draft")
			if err != nil || current.Mode() != 0o640 {
				t.Fatal(current, err)
			}
			want, got := original.Sys().(*syscall.Stat_t), current.Sys().(*syscall.Stat_t)
			gid := int(want.Gid)
			if change == "destination" || change == "inherited group" {
				gid = other
			}
			if want.Uid != got.Uid || gid != int(got.Gid) {
				t.Fatalf("got %d:%d, want %d:%d", got.Uid, got.Gid, want.Uid, gid)
			}
		})
	}
}
