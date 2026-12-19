package safefs

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

// Ask fgetattrlist for the size of ATTR_CMN_EXTENDED_SECURITY. Without
// an ACL the result consists of the size and an empty attrreference_t.
func checkAccess(file *os.File, _ os.FileInfo) error {
	const (
		attrBitmapCount      = 5
		attrExtendedSecurity = 0x00400000
		reportFullSize       = 0x00000004
	)
	attrs := struct {
		count, reserved                 uint16
		common, volume, dir, file, fork uint32
	}{count: attrBitmapCount, common: attrExtendedSecurity}
	var result struct{ size, offset, length uint32 }
	// #nosec G103 -- Both structs are local. The kernel receives the exact buffer size.
	_, _, errno := syscall.Syscall6(syscall.SYS_FGETATTRLIST, file.Fd(), uintptr(unsafe.Pointer(&attrs)),
		uintptr(unsafe.Pointer(&result)), unsafe.Sizeof(result), reportFullSize, 0)
	runtime.KeepAlive(file)
	if errno != 0 {
		return fmt.Errorf("cannot inspect ACL: %w", errno)
	}
	if uintptr(result.size) != unsafe.Sizeof(result) || result.length != 0 {
		return errACL
	}
	return nil
}
