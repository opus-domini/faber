//go:build !linux

package cli

import (
	"syscall"
	"unsafe"
)

const readSettings = syscall.TIOCGETA

func discardInput(fd uintptr) syscall.Errno {
	queue := int32(syscall.TCIFLUSH)
	// #nosec G103 -- The value is local and has the size the request reads.
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCFLUSH, uintptr(unsafe.Pointer(&queue)))
	return errno
}
