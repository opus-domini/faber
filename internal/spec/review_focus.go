package spec

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/pkg/faber"
)

// ReviewFocus is a short reading of review.md: where everything stands, or one
// item with all that the evaluations say about it.
type ReviewFocus struct {
	ID          string           `json:"id"`
	Path        string           `json:"path"`
	State       string           `json:"state"`
	Digest      string           `json:"digest,omitempty"`
	Issues      []markdown.Issue `json:"diagnostics,omitempty"`
	Evaluations []ReviewRound    `json:"evaluations,omitempty"`
	Findings    []ReviewFinding  `json:"findings,omitempty"`
	Criteria    []Judgement      `json:"criteria,omitempty"`
	NextFinding string           `json:"next_finding,omitempty"`
	Item        *ReviewItem      `json:"item,omitempty"`
}

// ReviewRound is an evaluation without its text.
type ReviewRound struct {
	ID       string   `json:"id"`
	Line     int      `json:"line"`
	Title    string   `json:"title"`
	Verdict  string   `json:"verdict"`
	Date     string   `json:"date"`
	Revision string   `json:"revision,omitempty"`
	Limits   []string `json:"limits,omitempty"`
	Open     []string `json:"open_findings"`
}

// ReviewFinding is a finding without its text.
type ReviewFinding struct {
	ID         string `json:"id"`
	Line       int    `json:"line"`
	Severity   string `json:"severity"`
	Title      string `json:"title"`
	Raised     string `json:"raised"`
	Word       string `json:"word"`
	Evaluation string `json:"evaluation"`
}

// ReviewItem is an evaluation, a finding or a criterion. Source is its exact
// Markdown, and Statements are the lines about it, in the order of the file.
type ReviewItem struct {
	ID         string            `json:"id"`
	Line       int               `json:"line,omitempty"`
	EndLine    int               `json:"end_line,omitempty"`
	Source     string            `json:"source,omitempty"`
	Statements []ReviewStatement `json:"statements,omitempty"`
}

// ReviewStatement is one line that an evaluation wrote about an item.
type ReviewStatement struct {
	Evaluation string `json:"evaluation"`
	Word       string `json:"word"`
	From       string `json:"from,omitempty"`
	Text       string `json:"text"`
	Line       int    `json:"line"`
}

// Header leaves out of an evaluation what only its reader needs.
func (e Evaluation) Header() ReviewRound {
	return ReviewRound{ID: e.ID, Line: e.Line, Title: e.Title, Verdict: e.Verdict, Date: e.Date, Revision: e.Revision, Limits: e.Limits, Open: e.Open}
}

// Judgements lists where each criterion stands after the latest evaluation.
func (d *Document) Judgements() []Judgement {
	if d.judged == nil || !d.Valid() {
		return nil
	}
	return d.judged.judgements()
}

// FocusReview reads where the review stands, or one item. A review that does
// not pass its check gives its diagnostics and nothing else.
func (r Report) FocusReview(item string) (ReviewFocus, error) {
	d := r.Records[Review]
	f := ReviewFocus{ID: r.ID, Path: d.Path, State: d.State, Digest: d.Digest, Issues: d.Issues}
	if !d.Valid() && d.State != markdown.Partial {
		if item != "" {
			return f, fmt.Errorf("cannot read one item of %s (%s). Check its structure first", d.Path, d.State)
		}
		return f, nil
	}
	if item != "" {
		focus, err := d.focusItem(item)
		f.Item = focus
		return f, err
	}
	f.NextFinding = d.NextFinding()
	for _, e := range d.Evaluations {
		f.Evaluations = append(f.Evaluations, e.Header())
	}
	for _, x := range d.Findings {
		f.Findings = append(f.Findings, ReviewFinding{ID: x.ID, Line: x.Line, Severity: x.Severity, Title: x.Title, Raised: x.Raised, Word: x.Word, Evaluation: x.Evaluation})
	}
	for _, j := range d.Judgements() {
		j.Text = ""
		f.Criteria = append(f.Criteria, j)
	}
	return f, nil
}

func (d *Document) focusItem(id string) (*ReviewItem, error) {
	item := &ReviewItem{ID: id}
	var end int
	for i, e := range d.Evaluations {
		if e.ID == id {
			item.Line = e.Line
			if i+1 < len(d.Evaluations) {
				end = d.Evaluations[i+1].Line
			}
			d.quote(item, end)
			return item, nil
		}
		item.Statements = append(item.Statements, e.about(id)...)
	}
	if at := slices.IndexFunc(d.Findings, func(f Finding) bool { return f.ID == id }); at >= 0 {
		item.Line, end = d.Findings[at].Line, d.Findings[at].End
		d.quote(item, end)
		return item, nil
	}
	if len(item.Statements) == 0 {
		return nil, fmt.Errorf("%w: %s has no %s. Choose an evaluation, a finding or a criterion that faber review show --index lists", faber.ErrUsage, d.Path, id)
	}
	return item, nil
}

// quote takes the source from the line of the item to end, exclusive, or to the
// end of the file at zero.
func (d *Document) quote(item *ReviewItem, end int) {
	lines := bytes.SplitAfter(d.source, []byte("\n"))
	if end == 0 {
		end = len(lines) + 1
	}
	text := strings.TrimRight(string(bytes.Join(lines[item.Line-1:end-1], nil)), "\r\n")
	item.Source, item.EndLine = text, item.Line+strings.Count(text, "\n")
}

func (e Evaluation) about(id string) (out []ReviewStatement) {
	for _, c := range e.Decisions {
		if slices.Contains(c.IDs, id) {
			out = append(out, ReviewStatement{Evaluation: e.ID, Word: c.Word, Text: c.Text, Line: c.Line})
		}
	}
	for _, r := range e.Results {
		if slices.Contains(r.IDs, id) || slices.Contains(r.Findings, id) {
			out = append(out, ReviewStatement{Evaluation: e.ID, Word: r.Word, From: r.From, Text: r.Text, Line: r.Line})
		}
	}
	return out
}
