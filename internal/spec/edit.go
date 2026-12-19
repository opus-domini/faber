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
	Index    string   `json:"index,omitempty"`
	Updates  []Update `json:"updates,omitempty"`
	Path     string   `json:"path"`
	Before   string   `json:"before"`
	After    string   `json:"after"`
	Appended string   `json:"appended"`
	DryRun   bool     `json:"dry_run"`
}

func singleLine(s string) bool {
	if markdown.Empty(s) || strings.TrimSpace(s) != s {
		return false
	}
	visible := false
	for _, ch := range s {
		if unicode.IsControl(ch) || unicode.In(ch, unicode.Zl, unicode.Zp) {
			return false
		}
		visible = visible || (!unicode.IsSpace(ch) && !unicode.Is(unicode.Cf, ch))
	}
	return visible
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
	part := roundDraft(d.portugueseReview(), len(d.Evaluations)+1, time.Now().Format(time.DateOnly), c.Phase, c.Revision, r.Records[Requirements].Criteria, d.Evaluations[len(d.Evaluations)-1].Open)
	appended := ending(d.source, gap(d.source)+strings.TrimPrefix(part, "\n"))
	candidate := Document{source: append(bytes.Clone(d.source), appended...)}
	r.analyze(Review, &candidate)
	if len(candidate.Evaluations) != len(d.Evaluations)+1 || candidate.State != markdown.Partial || candidate.index == "" {
		return Edit{}, fmt.Errorf("cannot append a distinct evaluation. Check the phase, revision and Markdown structure")
	}
	edit, err := r.publish(root, d, candidate.indexed(), appended, c.Preview)
	edit.Index = candidate.index
	return edit, err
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
	// Refuse stale content before preparing the replacement. Once it is
	// durable, recheck every input, ending with the destination itself.
	if err := d.unchanged(root); err != nil {
		return Edit{}, err
	}
	err = safefs.WriteFileAtomicIf(root, d.Path, data, info.Mode().Perm(), func() error {
		if err := r.checkOtherInputs(root, d); err != nil {
			return err
		}
		if err := d.unchanged(root); err != nil {
			return err
		}
		current, err := safefs.StatRegularNoSymlink(root, d.Path)
		if err != nil {
			return err
		}
		if !os.SameFile(info, current) || info.Mode() != current.Mode() || info.Size() != current.Size() || !info.ModTime().Equal(current.ModTime()) {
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
	body, err := safefs.ReadRegularNoSymlink(root, d.Path)
	if d.Digest == "" && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if d.original != nil {
		info, err := safefs.StatRegularNoSymlink(root, d.Path)
		if err != nil {
			return err
		}
		if !os.SameFile(info, d.original) || info.Mode() != d.original.Mode() || !info.ModTime().Equal(d.original.ModTime()) {
			return conflict(d.Path)
		}
	}
	if d.Digest == "" || !bytes.Equal(body, d.source) {
		return conflict(d.Path)
	}
	return nil
}

// InspectRequirementsEdit captures the project adoption and document
// identities before interpreting any draft. The caller holds the writer
// lock through publication unless this is a preview.
func InspectRequirementsEdit(root *os.Root, id string) (Report, error) {
	e, err := Resolve(root, id, Requirements)
	if err != nil {
		return Report{}, err
	}
	adoption := &Document{Report: markdown.Report{Path: manifest.FileName}}
	adoption.original, err = safefs.StatRegularNoSymlink(root, manifest.FileName)
	if err != nil {
		return Report{}, err
	}
	adoption.source, err = safefs.ReadRegularNoSymlink(root, manifest.FileName)
	if err != nil {
		return Report{}, err
	}
	if _, err := manifest.Parse(adoption.source); err != nil {
		return Report{}, err
	}
	adoption.Digest = manifest.HashContent(adoption.source)
	origins := map[string]os.FileInfo{}
	for _, path := range e.Files {
		info, err := safefs.StatRegularNoSymlink(root, path)
		if err != nil {
			return Report{}, err
		}
		origins[path] = info
	}
	r, err := Inspect(root, e)
	if err != nil {
		return Report{}, err
	}
	r.adoption = adoption
	for _, doc := range r.Records {
		doc.original = origins[doc.Path]
	}
	return r, nil
}

// PublishRequirements replaces exactly the candidate computed in the
// current guarded inspection. No write is attempted on a preview.
func (r Report) PublishRequirements(root *os.Root, edit RequirementsEdit) error {
	d := r.Records[Requirements]
	if r.adoption == nil || d.original == nil || edit.Before != d.Digest || r.ID != edit.ID || edit.DryRun || edit.data == nil || edit.After != manifest.HashContent(edit.data) {
		return conflict(d.Path)
	}
	_, err := r.publish(root, d, edit.data, "", false)
	return err
}

func (r Report) checkOtherInputs(root *os.Root, d *Document) error {
	if r.adoption != nil {
		if err := r.adoption.unchanged(root); err != nil {
			return err
		}
	}
	for _, kind := range kinds {
		if doc := r.Records[kind]; doc != nil && doc != d {
			if err := doc.unchanged(root); err != nil {
				return err
			}
		}
	}
	return nil
}
