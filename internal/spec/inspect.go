package spec

import (
	"bytes"
	"os"
	"strings"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/safefs"
)

// Report contains observed facts. It carries neither a workflow state nor authorization.
type Report struct {
	ID      string               `json:"id"`
	Records map[string]*Document `json:"records"`
}

// Document is a read-only interpretation of one revision.
type Document struct {
	markdown.Report
	Criteria         []string     `json:"criteria,omitempty"`
	Items            []Item       `json:"items,omitempty"`
	Final            []Item       `json:"final_checks,omitempty"`
	Evaluations      []Evaluation `json:"evaluations,omitempty"`
	Declarations     []Passage    `json:"-"`
	Milestones       []Passage    `json:"-"`
	EvidenceSections []Section    `json:"-"`
	Evidence         []Event      `json:"-"`
	Findings         []Finding    `json:"-"`
	// Purpose is the first paragraph of the summary of the requirements.
	Purpose Section `json:"-"`
	source  []byte
}

// Inspect uses the same interpretation for checks, session recovery and guarded edits.
func Inspect(root *os.Root, e Entry) (Report, error) {
	r := Report{ID: e.ID, Records: map[string]*Document{}}
	for _, kind := range kinds {
		path := (Record{e.ID, kind}).Path()
		d := &Document{Report: markdown.Report{Path: path, State: markdown.Absent}}
		r.Records[kind] = d
		if !e.has(kind) {
			continue
		}
		data, err := safefs.ReadRegularNoSymlink(root, path)
		if err != nil {
			return Report{}, err
		}
		d.Digest = manifest.HashContent(data)
		d.source = data
		d.analyze(kind, r.Records[Requirements])
	}
	return r, nil
}

func (d *Document) analyze(kind string, scope *Document) {
	first, _, _ := bytes.Cut(d.source, []byte("\n"))
	if strings.TrimSuffix(string(first), "\r") != marker(kind) {
		d.State = markdown.Unrecognized
		d.Problem(1, "format", "Unknown format. Read the original Markdown before proceeding.")
		return
	}
	d.State = markdown.Recognized
	lines := markdown.Parse(d.source)
	defer d.Sort()
	switch kind {
	case Requirements:
		d.inspectRequirements(lines)
	case Research:
		d.CheckSections(lines, len(form(kind, false, false).sections))
		d.declarations(lines, map[string]int{"REF": 3})
	case Review:
		d.inspectReview(lines, scope)
	case Plan:
		d.CheckSections(lines, len(form(kind, false, false).sections))
		d.inspectPlan(lines, scope)
	}
}
