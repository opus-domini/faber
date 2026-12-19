package safefs

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

// Query the descriptor opened through os.Root. The standard library's
// Getxattr takes a path and would require a second, unconfined lookup.
func checkAccess(file *os.File, info os.FileInfo) error {
	defer runtime.KeepAlive(file)
	names := []string{"system.posix_acl_access", "security.capability"}
	if info.IsDir() {
		names = []string{"system.posix_acl_default"}
	}
	for _, name := range names {
		key := []byte(name + "\x00")
		// #nosec G103 -- The kernel reads a fixed NUL-terminated key during this call.
		_, _, errno := syscall.Syscall6(syscall.SYS_FGETXATTR, file.Fd(), uintptr(unsafe.Pointer(&key[0])), 0, 0, 0, 0)
		if errno == syscall.ENODATA {
			continue
		}
		if errno != 0 {
			return fmt.Errorf("cannot inspect %s: %w", name, errno)
		}
		if name == "security.capability" {
			return fmt.Errorf("%s is present", name)
		}
		return errACL
	}
	return nil
}
