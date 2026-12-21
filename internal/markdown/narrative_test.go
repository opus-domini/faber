package markdown_test

import (
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

func TestParagraphsAndLists(t *testing.T) {
	for _, body := range []string{
		"A | B is the label. Use a single ` as the separator.",
		"**Status quo** and *new choice*.\n\nSecond paragraph.",
		"- First choice\n  - One benefit\n  - One cost\n- Last choice",
		"1. Prefer UTC.\r\n2. Compare at read time.",
	} {
		if !markdown.ParagraphsAndLists([]byte(body)) {
			t.Errorf("ordinary prose was refused: %q", body)
		}
	}
	for _, body := range []string{
		"Use `clock()`.",
		"Read https://example.org/time.",
		"See [rule][clock].\n\n[clock]: README.md",
		"| Zone | Offset |\n| --- | --- |\n| UTC | 0 |",
		"- Group\n  - ### Team decision",
		"Before\n\n---\n\nAfter",
		"Before\n\n~~~\n~~~",
	} {
		if markdown.ParagraphsAndLists([]byte(body)) {
			t.Errorf("structured content accepted as ordinary prose: %q", body)
		}
	}
}
