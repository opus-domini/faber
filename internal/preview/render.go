// Package preview publishes a self-contained, disposable view of an inspected spec.
package preview

import (
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/safefs"
	"github.com/opus-domini/faber/internal/spec"
	"github.com/opus-domini/faber/internal/workspace"
)

// Result describes a publication or the predicted path on a dry run.
type Result struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	DryRun bool   `json:"dry_run"`
	URL    string `json:"url,omitempty"`
}

// Render uses the caller's project lock and never reopens a record.
func Render(root *os.Root, report spec.Report, language string, dryRun bool) (Result, error) {
	if err := workspace.RequirePrepared(root); err != nil {
		return Result{}, err
	}
	rel := ".work/tmp/previews/" + report.ID + "/index.html"
	if _, err := safefs.StatRegularNoSymlink(root, rel); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Result{}, err
	}
	if err := safefs.CheckWritable(root, rel); err != nil {
		return Result{}, err
	}
	result := Result{ID: report.ID, Path: rel, DryRun: dryRun}
	if dryRun {
		return result, nil
	}
	data, err := snapshot(report, lang.Template(language), time.Now())
	if err != nil {
		return Result{}, err
	}
	if err = safefs.WriteFileAtomic(root, rel, data, 0o600); err != nil {
		return Result{}, err
	}
	address := url.URL{Scheme: "file", Path: filepath.Join(root.Name(), rel)}
	result.URL = address.String()
	return result, nil
}

//go:embed index.html
var page string

//go:embed style.css
var styles string

//go:embed app.js
var script string

//go:embed plan.js
var planViews string

//go:embed trace.js
var traceViews string

//go:embed records.js
var recordViews string

type record struct {
	markdown.Report
	// JSON encodes bytes as base64, preserving even malformed Markdown verbatim.
	Source      []byte         `json:"source_bytes"`
	InvalidUTF8 bool           `json:"invalid_utf8,omitempty"`
	Title       string         `json:"title,omitempty"`
	HTML        string         `json:"html"`
	Criteria    []spec.Passage `json:"criteria,omitempty"`
	Milestones  []spec.Passage `json:"milestones,omitempty"`
	Items       []spec.Item    `json:"items,omitempty"`
	Final       []spec.Item    `json:"final,omitempty"`
	Events      []spec.Event   `json:"events,omitempty"`
	Sections    []spec.Section `json:"sections,omitempty"`
	Reviews     []evaluation   `json:"reviews,omitempty"`
	Findings    []spec.Finding `json:"findings,omitempty"`
}

type evaluation struct {
	spec.Evaluation
	Results  []spec.Result `json:"results"`
	Complete bool          `json:"complete"`
}

func describe(d *spec.Document) (record, error) {
	r := record{Report: d.Report, Source: []byte(d.Source())}
	if d.State == markdown.Absent {
		return r, nil
	}
	if d.Valid() {
		r.Criteria, r.Milestones, r.Items, r.Final, r.Events = d.Declarations, d.Milestones, d.Items, d.Final, d.Evidence
	}
	r.InvalidUTF8 = !utf8.Valid(r.Source)
	r.Title = d.Title()
	body, err := formatRecord(r.Source, r.Criteria)
	if err != nil {
		return record{}, err
	}
	r.HTML = body
	r.Sections = d.EvidenceSections
	// A draft at the end of a review leaves previous evaluations readable.
	if d.Valid() || d.State == markdown.Partial {
		for _, ev := range d.Evaluations {
			ev.Phase = html.UnescapeString(ev.Phase)
			ev.Revision = html.UnescapeString(ev.Revision)
			r.Reviews = append(r.Reviews, evaluation{ev, ev.Results, ev.Complete})
		}
		r.Findings = d.Findings
	}
	return r, nil
}

func snapshot(report spec.Report, language string, now time.Time) ([]byte, error) {
	records := make(map[string]record, len(report.Records))
	for kind, d := range report.Records {
		r, err := describe(d)
		if err != nil {
			return nil, err
		}
		records[kind] = r
	}
	data, err := json.Marshal(records)
	if err != nil {
		return nil, err
	}
	// Keep quoted commands, markup and script delimiters out of the executable
	// page and the static guard. Only the bundled script has a matching CSP hash.
	js := strings.Join([]string{planViews, traceViews, recordViews, script}, "\n")
	hash := sha256.Sum256([]byte(js))
	replace := strings.NewReplacer("@@LANG@@", language, "@@ID@@", report.ID, "@@TIME@@", now.Format(time.RFC3339),
		"@@DATA@@", base64.StdEncoding.EncodeToString(data), "@@CSS@@", styles, "@@JS@@", js, "@@HASH@@", base64.StdEncoding.EncodeToString(hash[:]))
	return []byte(replace.Replace(page)), nil
}
