package spec

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"unicode"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/pkg/faber"
)

// Change names the exact document that an edit starts from and the revision that
// the project holds.
type Change struct {
	Expected, Revision string
	Preview            bool
}

// Edit reports the original digest, the exact appended text and the resulting digest.
type Edit struct {
	Updates  []Update `json:"updates,omitempty"`
	Path     string   `json:"path"`
	Before   string   `json:"before"`
	After    string   `json:"after"`
	Appended string   `json:"appended"`
	DryRun   bool     `json:"dry_run"`
	// Warnings name what the edit leaves behind. None of them refuses it.
	Warnings []string `json:"warnings,omitempty"`
}

func visibleLine(s string) bool {
	return singleLine(s) && !markdown.EmptyInline(s) && !markdown.HasComment(s)
}

func singleLine(s string) bool {
	if markdown.Empty(s) || strings.TrimSpace(s) != s {
		return false
	}
	for _, ch := range s {
		if unicode.IsControl(ch) || unicode.In(ch, unicode.Zl, unicode.Zp) {
			return false
		}
	}
	return true
}

func (c Change) validate(d *Document) error {
	if !d.Valid() && c.Expected != "" {
		return d.unusable()
	}
	return c.expects(d)
}

// unusable says why a record takes no edit: it is not there, or its first problem.
func (d *Document) unusable() error {
	if d.State == markdown.Absent {
		name := strings.TrimSuffix(path.Base(d.Path), ".md")
		return fmt.Errorf("%s does not exist. Create it with `faber %s new`", d.Path, name)
	}
	if len(d.Issues) == 0 {
		return fmt.Errorf("cannot edit %s (%s). Check its structure first", d.Path, d.State)
	}
	return fmt.Errorf("cannot edit %s (%s). L%d: %s", d.Path, d.State, d.Issues[0].Line, d.Issues[0].Message)
}

// broken tells whether a record is there and cannot be read as what it is.
func (d *Document) broken() bool {
	return !d.Valid() && d.State != markdown.Absent && d.State != markdown.Partial
}

func (c Change) expects(d *Document) error {
	if c.Expected == "" {
		return fmt.Errorf("%w: supply --expect with the digest from faber status", faber.ErrUsage)
	}
	if d.State == markdown.Absent {
		return d.unusable()
	}
	if d.Digest != c.Expected {
		return fmt.Errorf("stale digest for %s. Nothing was recorded, because someone else wrote first. Read what changed before retrying", d.Path)
	}
	return nil
}

// Include the selected line's own terminator, leaving any blank line
// before the next passage intact.
func (d *Document) afterLine(end int) int {
	src := d.source
	if end < len(src) && src[end] == '\r' {
		end++
	}
	if end < len(src) && src[end] == '\n' {
		end++
	}
	return end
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
	info, err := safefs.StatForReplacement(root, d.Path)
	if err != nil {
		return Edit{}, err
	}
	if err := safefs.CheckWritable(root, d.Path); err != nil {
		return Edit{}, err
	}
	// Refuse stale content before preparing the replacement. Once it is
	// durable, recheck every input, ending with the destination itself.
	inputs := r.inputsExcept(d)
	if err := checkInputs(root, inputs); err != nil {
		return Edit{}, err
	}
	if err := d.unchanged(root); err != nil {
		return Edit{}, err
	}
	if preview {
		return edit, nil
	}
	err = safefs.WriteFileAtomicIf(root, d.Path, data, info.Mode().Perm(), func() error {
		if err := checkInputs(root, inputs); err != nil {
			return err
		}
		if err := d.unchanged(root); err != nil {
			return err
		}
		current, err := safefs.StatSingleLink(root, d.Path)
		if err != nil {
			return err
		}
		if !safefs.SameFileMetadata(info, current) {
			return conflict(d.Path)
		}
		return nil
	})
	return edit, err
}

func conflict(path string) error {
	return fmt.Errorf("concurrent edit to %s. Refresh status", path)
}

func (d *Document) unchanged(root *os.Root) error {
	if d.State == Unreadable {
		return fmt.Errorf("cannot read %s. Check its permissions", d.Path)
	}
	body, _, err := safefs.ReadSnapshot(root, d.Path, len(d.source))
	if d.Digest == "" && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%w: %w", conflict(d.Path), err)
	}
	if d.Digest == "" || !bytes.Equal(body, d.source) {
		return conflict(d.Path)
	}
	return nil
}

func (r Report) inputsExcept(target *Document) []*Document {
	var inputs []*Document
	for _, kind := range kinds {
		if doc := r.Records[kind]; doc != nil && doc != target {
			inputs = append(inputs, doc)
		}
	}
	return inputs
}

func checkInputs(root *os.Root, inputs []*Document) error {
	for _, doc := range inputs {
		if err := doc.unchanged(root); err != nil {
			return err
		}
	}
	return nil
}
