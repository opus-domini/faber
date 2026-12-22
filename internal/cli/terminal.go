package cli

import (
	"os"
	"syscall"
	"unsafe"
)

// isTerminal asks the system for the terminal settings of a stream. A pipe, a
// file and /dev/null have none, although /dev/null is a character device.
func isTerminal(stream any) bool {
	var settings syscall.Termios
	return control(stream, func(fd uintptr) syscall.Errno {
		// #nosec G103 -- The struct is local and has the size the request writes.
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, readSettings, uintptr(unsafe.Pointer(&settings)))
		return errno
	}) == nil
}

// discardTyped drops the input that a terminal holds and nobody has read yet.
func discardTyped(stream any) error { return control(stream, discardInput) }

func control(stream any, request func(fd uintptr) syscall.Errno) error {
	f, ok := stream.(*os.File)
	if !ok || f == nil {
		return syscall.ENOTTY
	}
	conn, err := f.SyscallConn()
	if err != nil {
		return err
	}
	var errno syscall.Errno
	if err := conn.Control(func(fd uintptr) { errno = request(fd) }); err != nil {
		return err
	}
	if errno != 0 {
		return errno
	}
	return nil
}
