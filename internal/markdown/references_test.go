package markdown_test

import (
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

func TestPreservesLinks(t *testing.T) {
	const (
		leading = "Remove [own](old.md).\n\n"
		rest    = "Check [![plan][image]][guide] and [guide][].\n\n[guide]: docs.md \"Guide\"\n[image]: diagram.png\n"
	)
	remove := func(at int) int {
		return at - len(leading)
	}
	for _, tc := range []struct {
		name, before, after string
		want                bool
	}{
		{"shifted nested links", rest, rest, true},
		{"unused definition", rest + "[unused]: elsewhere.md\n", rest, true},
		{"hidden example", "`[example][guide]`\n\n[guide]: a.md\n", "`[example][guide]`\n", true},
		{"image destination", rest, strings.Replace(rest, "diagram.png", "other.png", 1), false},
		{"link title", rest, strings.Replace(rest, "Guide", "Another", 1), false},
		{"newly resolved", "See [guide].", "See [guide].\n\n[guide]: docs.md", false},
		{"missing", rest, strings.Split(rest, "\n\n")[0], false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := markdown.PreservesLinks([]byte(leading+tc.before), []byte(tc.after), remove); got != tc.want {
				t.Fatalf("PreservesLinks returned %t, want %t", got, tc.want)
			}
		})
	}
}
