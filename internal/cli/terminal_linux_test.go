package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// openTerminal returns both ends of a pseudo-terminal. A program reads and
// writes the second one, and the first one is the keyboard and the screen.
func openTerminal(t *testing.T) (person, program *os.File) {
	t.Helper()
	person, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = person.Close() })
	var number uint32
	conn, err := person.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var unlocked int32
	var errno [2]syscall.Errno
	if err := conn.Control(func(fd uintptr) {
		_, _, errno[0] = syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&unlocked)))
		_, _, errno[1] = syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCGPTN, uintptr(unsafe.Pointer(&number)))
	}); err != nil || errno[0] != 0 || errno[1] != 0 {
		t.Fatal(err, errno)
	}
	program, err = os.OpenFile("/dev/pts/"+strconv.Itoa(int(number)), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = program.Close() })
	return person, program
}

// screen collects what the program shows.
type screen struct {
	sync.Mutex
	shown bytes.Buffer
}

func (s *screen) String() string {
	s.Lock()
	defer s.Unlock()
	return strings.ReplaceAll(s.shown.String(), "\r\n", "\n")
}

func (s *screen) follow(from io.Reader) {
	buf := make([]byte, 4096)
	for {
		n, err := from.Read(buf)
		s.Lock()
		s.shown.Write(buf[:n])
		s.Unlock()
		if err != nil {
			return
		}
	}
}

const askedFor = "? [y/N] "

// atTerminal runs a command whose input and output are one terminal. Once the
// question is on the screen it calls answer, which types into keyboard.
func atTerminal(t *testing.T, answer func(keyboard io.Writer, cancel func()), args ...string) (int, string) {
	t.Helper()
	return session{answer: answer}.run(t, args...)
}

// session is one run with a terminal as output. The input is the same terminal
// unless another one is given. Early is typed before the command starts.
type session struct {
	input  *os.File
	early  string
	answer func(keyboard io.Writer, cancel func())
}

func (s session) run(t *testing.T, args ...string) (int, string) {
	t.Helper()
	person, program := openTerminal(t)
	input := s.input
	if input == nil {
		input = program
	}
	var shown screen
	var diag bytes.Buffer
	go shown.follow(person)
	if s.early != "" {
		_, _ = io.WriteString(person, s.early)
		// The terminal echoes what it has taken in.
		for !strings.Contains(shown.String(), s.early) {
			time.Sleep(time.Millisecond)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan int, 1)
	go func() { done <- execute(ctx, input, program, &diag, args, defaultDeps()) }()
	deadline := time.After(20 * time.Second)
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()
	asked := false
	for {
		select {
		case code := <-done:
			// The last bytes can still be on their way to the screen.
			const end = "end of output"
			_, _ = program.WriteString(end)
			for !strings.Contains(shown.String(), end) {
				time.Sleep(time.Millisecond)
			}
			text, _, _ := strings.Cut(shown.String(), end)
			if !asked && strings.Contains(text, askedFor) {
				t.Fatal("the command did not wait for the answer", text)
			}
			return code, text + diag.String()
		case <-tick.C:
			if !asked && strings.Contains(shown.String(), askedFor) {
				asked = true
				if s.answer == nil {
					t.Fatal("unexpected question", shown.String())
				}
				s.answer(person, cancel)
			}
		case <-deadline:
			t.Fatalf("%v: no end in sight\n%s", args, shown.String())
		}
	}
}

func typing(text string) func(io.Writer, func()) {
	return func(keyboard io.Writer, _ func()) { _, _ = io.WriteString(keyboard, text) }
}

func TestIsTerminal(t *testing.T) {
	person, program := openTerminal(t)
	if !isTerminal(program) || !isTerminal(person) {
		t.Fatal("a pseudo-terminal is a terminal")
	}
	// JSON typed by hand is refused at once instead of waiting for the end of the input.
	if _, err := readAuthorStdin(program, "input", authorInputLimit); ExitCode(err) != 64 {
		t.Fatal(err)
	}
}
