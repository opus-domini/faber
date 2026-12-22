package cli

import (
	"os"
	"strings"
	"testing"
)

func TestIsNoTerminal(t *testing.T) {
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = null.Close() }()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = read.Close(), write.Close() }()
	regular, err := os.Create(t.TempDir() + "/file")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = regular.Close() }()
	closed, err := os.Create(t.TempDir() + "/file")
	if err != nil {
		t.Fatal(err)
	}
	_ = closed.Close()
	for _, other := range []any{null, read, write, regular, closed, (*os.File)(nil), strings.NewReader("y\n"), nil} {
		if isTerminal(other) {
			t.Fatalf("%#v is not a terminal", other)
		}
		// A question must stop here, or an answer from before it would count.
		if discardTyped(other) == nil {
			t.Fatalf("%#v has no typed input to discard", other)
		}
	}
}
