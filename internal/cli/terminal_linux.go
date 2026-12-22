package cli

import "syscall"

const readSettings = syscall.TCGETS

// The syscall package does not name this request on every architecture.
const flushInput = 0x540b

func discardInput(fd uintptr) syscall.Errno {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, flushInput, syscall.TCIFLUSH)
	return errno
}
