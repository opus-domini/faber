package spec

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/pkg/faber"
)

// Change names the exact document and the independently scoped work under inspection.
type Change struct {
	Expected, Phase, Revision string
	Preview                   bool
}

// Edit reports the original digest, the exact appended text and the resulting digest.
type Edit struct {
	Updates  []Update `json:"updates,omitempty"`
	Path     string   `json:"path"`
	Before   string   `json:"before"`
	After    string   `json:"after"`
	Appended string   `json:"appended"`
	DryRun   bool     `json:"dry_run"`
}

func singleLine(s string) bool {
	return !markdown.Empty(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}

func (c Change) validate(d *Document) error {
	if c.Expected == "" || !singleLine(c.Phase) || !singleLine(c.Revision) {
		return fmt.Errorf("%w: supply --expect, --phase and --revision with single-line values", faber.ErrUsage)
	}
	if !d.Valid() {
		return fmt.Errorf("cannot edit %s (%s). Check its structure first", d.Path, d.State)
	}
	if d.Digest != c.Expected {
		return fmt.Errorf("stale digest for %s. Refresh status before retrying", d.Path)
	}
	return nil
}

// Reassess appends a pending evaluation. A person must supply results and verdict.
func (r Report) Reassess(root *os.Root, c Change) (Edit, error) {
	d := r.Records[Review]
	if err := c.validate(d); err != nil {
		return Edit{}, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s## Re-evaluation (%s)\n\n> Phase: %s\n> Revision: %s\n> Verdict: PENDING\n", gap(d.source), time.Now().Format(time.DateOnly), literal(c.Phase), literal(c.Revision))
	writeTrace(&b, r.Records[Requirements].Criteria)
	for _, id := range d.Evaluations[len(d.Evaluations)-1].Open {
		fmt.Fprintf(&b, "\n- %s: OPEN — ...\n", id)
	}
	appended := ending(d.source, b.String())
	data := append(bytes.Clone(d.source), appended...)
	candidate := Document{source: data}
	candidate.analyze(Review, r.Records[Requirements])
	if len(candidate.Evaluations) != len(d.Evaluations)+1 || candidate.State != markdown.Partial {
		return Edit{}, errors.New("cannot append a distinct evaluation. Check the phase, revision and Markdown structure")
	}
	return r.publish(root, d, data, appended, c.Preview)
}

// gap returns the line breaks that leave one blank line between source and a
// heading appended to it.
func gap(source []byte) string {
	breaks := bytes.Count(source[len(bytes.TrimRight(source, "\r\n")):], []byte("\n"))
	return strings.Repeat("\n", max(0, 2-breaks))
}

func ending(source []byte, s string) string {
	if bytes.Contains(source, []byte("\r\n")) {
		return strings.ReplaceAll(s, "\n", "\r\n")
	}
	return s
}

// The CLI holds the project lock for cooperating writers. Re-read the inputs
// just before replacement to catch intervening edits made outside the CLI.
func (r Report) publish(root *os.Root, d *Document, data []byte, appended string, preview bool) (Edit, error) {
	edit := Edit{Path: d.Path, Before: d.Digest, After: manifest.HashContent(data), Appended: appended, DryRun: preview}
	if preview {
		return edit, nil
	}
	info, err := safefs.StatRegularNoSymlink(root, d.Path)
	if err != nil {
		return Edit{}, err
	}
	for _, doc := range []*Document{r.Records[Requirements], d} {
		body, err := safefs.ReadRegularNoSymlink(root, doc.Path)
		if err != nil {
			return Edit{}, err
		}
		if !bytes.Equal(body, doc.source) {
			return Edit{}, fmt.Errorf("concurrent edit to %s. Refresh status", doc.Path)
		}
	}
	return edit, safefs.WriteFileAtomic(root, d.Path, data, info.Mode().Perm())
}
