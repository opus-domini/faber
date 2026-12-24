package markdown_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

func TestVisibilityAcrossBlocks(t *testing.T) {
	for _, hidden := range []string{
		"<div hidden>\n\nOnly a claim.\n\n</div>",
		"<span hidden>First\n\nSecond\n\nThird</span>",
		"<div hidden>\n\n<div>Nested</div>\n\nStill hidden.\n\n</div>",
		"<div aria-hidden='true'>\n\n- First\n- Second\n\n</div>",
		"<div style='display:none'>\n\n~~~\nExample\n~~~\n\n</div>",
		"<div hidden>\r\n\r\n`</div>`\r\n\r\nStill hidden.\r\n\r\n</div>",
	} {
		if r := check(hidden); r.Valid() || len(r.Issues) != 1 || r.Issues[0].Line != 1 {
			t.Errorf("hidden content in %q should leave just the first section empty: %+v", hidden, r)
		}
		if r := check(hidden + "\n\nVisible again."); !r.Valid() {
			t.Errorf("lost visible words after %q: %+v", hidden, r)
		}
	}
	for _, literal := range []string{
		"<!-- <div hidden> -->",
		"`<div hidden>`",
		"~~~\n<div hidden>\n~~~",
		"&lt;div hidden&gt;",
		"\\<div hidden>",
		"<details>\n\n<summary>Evidence</summary>\n\n</details>",
	} {
		if r := check(literal + "\n\nObserved result."); !r.Valid() {
			t.Errorf("literal markup in %q hid subsequent text: %+v", literal, r)
		}
	}
}

func TestVisibleListLabels(t *testing.T) {
	for _, body := range []string{
		"<div hidden>\n\n- **Verdict** approved\n\n</div>",
		"- <span hidden>**Verdict** approved</span>",
		"<!--\n- **Verdict** approved\n-->",
	} {
		lines := markdown.Parse([]byte(body + "\n\n- **Date** 2026-12-19\n- **Phase** local\n"))
		if len(lines) < 2 || lines[len(lines)-2].WithLabels != "Date 2026-12-19" || lines[len(lines)-1].WithLabels != "Phase local" {
			t.Errorf("lost visible labels after %q: %+v", body, lines)
		}
		for _, line := range lines {
			if strings.Contains(line.WithLabels, "Verdict") {
				t.Errorf("hidden verdict in %q was reported as text", body)
			}
		}
	}
}

func TestComments(t *testing.T) {
	const source = "<!-- one -->\n# A\n\n- b\n\n<!-- two\n     lines -->\n\nText <!-- three --> `<!-- code -->`.\n\n```\n<!-- example -->\n```\n\n<details>\n\n> <!-- four -->\n"
	want := []string{"<!-- one -->", "<!-- two\n     lines -->", "<!-- three -->", "<!-- four -->"}
	got := markdown.Comments([]byte(source))
	if len(got) != len(want) {
		t.Fatalf("got %q", got)
	}
	for i := range want {
		if strings.TrimSpace(got[i]) != want[i] {
			t.Errorf("got %q, want %q", got[i], want[i])
		}
	}
}

func TestParseFragmentBoundaries(t *testing.T) {
	for _, hidden := range []string{
		"Summary. <span hidden>", "Summary.\n\n~~~\nEvidence", "## Next section\n\n<!-- not closed",
		"Summary. <i aria-hidden=\"true\">\n\n<i>Nested</i>",
	} {
		if _, ok := markdown.ParseFragment(hidden); ok {
			t.Errorf("fragment hides the following section: %q", hidden)
		}
	}
	for _, body := range []string{
		"", "Already checked.", "Preço em R$.\r\n\r\n## Next section", "Time < 5 ms.",
		"~~~\n<span hidden>\n~~~", "- Sample `<span hidden>`", "See <span hidden>note</span>.",
	} {
		got, ok := markdown.ParseFragment(body)
		if !ok || !reflect.DeepEqual(got, markdown.Parse([]byte(body))) && len(body) > 0 {
			t.Errorf("did not preserve fragment %q: %+v", body, got)
		}
	}
}
