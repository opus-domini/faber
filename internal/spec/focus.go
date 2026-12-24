package spec

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/pkg/faber"
)

// Focus is a short reading of a record: what it holds and where each part
// stands, or one part with its source and with everything that names it.
type Focus struct {
	ID       string           `json:"id"`
	Path     string           `json:"path"`
	State    string           `json:"state"`
	Digest   string           `json:"digest"`
	Approval *Approval        `json:"approval,omitempty"`
	Issues   []markdown.Issue `json:"diagnostics,omitempty"`
	Items    []Part           `json:"items,omitempty"`
	Item     *PartDetail      `json:"item,omitempty"`
}

// Part is one declaration, plan item, entry, evaluation, finding or criterion.
// State and In say where it stands and which entry or evaluation put it there.
type Part struct {
	ID       string `json:"id"`
	Line     int    `json:"line,omitempty"`
	EndLine  int    `json:"end_line,omitempty"`
	State    string `json:"state,omitempty"`
	In       string `json:"in,omitempty"`
	Severity string `json:"severity,omitempty"`
	Text     string `json:"text"`
}

// PartDetail adds the exact source, the links in both directions and, in an
// execution or a review, every line about the part in the order of the file.
type PartDetail struct {
	Part
	Source     string      `json:"source,omitempty"`
	Links      []Edge      `json:"links"`
	Incoming   []Edge      `json:"incoming"`
	Statements []Statement `json:"statements,omitempty"`
}

// Statement is one line that an entry or an evaluation wrote about a part.
type Statement struct {
	In   string `json:"in"`
	Word string `json:"word"`
	From string `json:"from,omitempty"`
	Text string `json:"text,omitempty"`
	Line int    `json:"line"`
}

// Edge is a link between two declarations of one spec. ID names the other end,
// and Path and Line say where the link is written.
type Edge struct {
	Relation string `json:"relation"`
	ID       string `json:"id"`
	Path     string `json:"path"`
	Line     int    `json:"line"`
	from     string
}

// Relations that no field spells out.
const (
	supports = "Supports"
	cites    = "Cites"
)

var (
	headingID = regexp.MustCompile(`^(?:M[0-9]{2,}|(?:Q|DEC)-[0-9]{2,})\b`)
	// declarationID finds the ID that opens an item, in every family.
	declarationID = regexp.MustCompile(`^- ([A-Z]+-[0-9]{2,}|M[0-9]{2,}\.[A-Z]+[0-9]{2,}|FINAL[0-9]{2,})\b`)
	openerLinks   = regexp.MustCompile(`^(?: \([^()]*\))?: *`)
)

// Focus lists the parts of a record, or reads the one that item names. Only a
// requirements record, a research or a plan still says what it holds while its
// check fails, because the other two are computed from the whole history.
func (r Report) Focus(kind, item string) (Focus, error) {
	d := r.Records[kind]
	f := Focus{ID: r.ID, Path: d.Path, State: d.State, Digest: d.Digest, Issues: d.Issues}
	if d.State == markdown.Absent {
		return f, d.unusable()
	}
	var parts []Part
	switch kind {
	case Execution:
		parts = d.executionParts(r.Records[Plan])
	case Review:
		parts = d.reviewParts()
	default:
		parts = d.parts(kind)
	}
	if kind == Requirements || kind == Plan {
		approval := r.Approval(kind)
		f.Approval = &approval
	}
	if item == "" {
		f.Items = parts
		return f, nil
	}
	at := slices.IndexFunc(parts, func(p Part) bool { return p.ID == item })
	if at < 0 {
		if len(parts) == 0 && len(d.Issues) > 0 {
			return f, d.unusable()
		}
		return f, fmt.Errorf("%w: %s has no %s. `faber %s show %s --index` lists what it has", faber.ErrUsage, d.Path, item, kind, r.ID)
	}
	detail := PartDetail{Part: parts[at], Links: []Edge{}, Incoming: []Edge{}, Statements: d.statements(item)}
	if detail.Line > 0 {
		lines := strings.SplitAfter(string(d.source), "\n")
		detail.Source = strings.TrimRight(strings.Join(lines[detail.Line-1:detail.EndLine], ""), "\r\n")
	}
	if kind != Execution && kind != Review {
		detail.connect(r)
	}
	f.Item = &detail
	return f, nil
}

func (p *PartDetail) connect(r Report) {
	for _, name := range kinds {
		for _, edge := range r.Records[name].edges(name) {
			switch p.ID {
			case edge.from:
				p.Links = append(p.Links, edge)
			case edge.ID:
				edge.ID = edge.from
				p.Incoming = append(p.Incoming, edge)
			}
		}
	}
}

// executionParts lists the plan items with their marks and then the entries.
func (d *Document) executionParts(plan *Document) []Part {
	parts := []Part{}
	if !d.Replays() {
		return parts
	}
	for _, item := range slices.Concat(plan.Items, plan.Final) {
		state := item.Outcome
		if state == "" {
			state = openWord
		}
		parts = append(parts, Part{ID: item.ID, Line: item.Mark, EndLine: item.Mark, State: state, In: item.Entry, Text: item.Text})
	}
	for i, e := range d.Evidence {
		next := 0
		if i+1 < len(d.Evidence) {
			next = d.Evidence[i+1].Line
		}
		parts = append(parts, Part{ID: e.ID, Line: e.Line, EndLine: d.lastLine(next), Text: e.Title})
	}
	return parts
}

// reviewParts lists the evaluations, the findings and the criteria.
func (d *Document) reviewParts() []Part {
	parts := []Part{}
	if !d.Valid() && d.State != markdown.Partial {
		return parts
	}
	for i, e := range d.Evaluations {
		next := 0
		if i+1 < len(d.Evaluations) {
			next = d.Evaluations[i+1].Line
		}
		parts = append(parts, Part{ID: e.ID, Line: e.Line, EndLine: d.lastLine(next), State: e.Verdict, Text: e.Title})
	}
	for _, f := range d.Findings {
		parts = append(parts, Part{ID: f.ID, Line: f.Line, EndLine: d.lastLine(f.End), State: f.Word, In: f.Evaluation, Severity: f.Severity, Text: f.Title})
	}
	for _, j := range d.Judgements() {
		parts = append(parts, Part{ID: j.ID, State: j.Word, In: j.Evaluation, Text: j.Text})
	}
	return parts
}

// lastLine finds the last line with text before next, or before the end of the
// file at zero.
func (d *Document) lastLine(next int) int {
	lines := strings.Split(string(d.source), "\n")
	if next == 0 {
		next = len(lines) + 1
	}
	for next--; next > 1 && strings.TrimSpace(lines[next-1]) == ""; next-- {
	}
	return next
}

// statements lists what the entries or the evaluations say about a part.
func (d *Document) statements(id string) (out []Statement) {
	for _, e := range d.Evidence {
		for _, o := range e.Outcomes {
			if slices.Contains(o.IDs, id) || slices.Contains(o.Entries, id) {
				s := Statement{In: e.ID, Word: o.Word, Text: o.Text, Line: o.Line}
				if len(o.Entries) > 0 && o.Entries[0] != id {
					s.From = o.Entries[0]
				}
				out = append(out, s)
			}
		}
	}
	for _, e := range d.Evaluations {
		for _, c := range e.Decisions {
			if slices.Contains(c.IDs, id) {
				out = append(out, Statement{In: e.ID, Word: c.Word, Text: c.Text, Line: c.Line})
			}
		}
		for _, r := range e.Results {
			if slices.Contains(r.IDs, id) || slices.Contains(r.Findings, id) {
				out = append(out, Statement{In: e.ID, Word: r.Word, From: r.From, Text: r.Text, Line: r.Line})
			}
		}
	}
	return out
}

// parts finds every declaration in the order of the file. It reads the source
// alone, so a record that fails its check still says what it holds.
func (d *Document) parts(kind string) []Part {
	parts := []Part{}
	lines := markdown.ParseWithLiteralTags(d.source, outlineParameters(d.source))
	if kind == Research {
		lines = researchParts(lines)
	}
	lineOf := func(offset int) int { return 1 + bytes.Count(d.source[:offset], []byte("\n")) }
	for i, l := range lines {
		if l.Level > 2 {
			id := headingID.FindString(strings.TrimSpace(l.WithLabels))
			// The groups of a milestone open with its ID too.
			if id == "" || id[0] == 'M' && l.Level != 3 {
				continue
			}
			next := i + 1
			for next < len(lines) && (lines[next].Level == 0 || lines[next].Level > l.Level) {
				next++
			}
			end := len(d.source)
			if next < len(lines) {
				end = lines[next].Offset
			}
			end = len(bytes.TrimRight(d.source[:end], " \t\r\n"))
			_, text, titled := strings.Cut(l.Raw, id+": ")
			if !titled && i+1 < len(lines) {
				text = strings.Trim(lines[i+1].Raw, "*")
			}
			parts = append(parts, Part{ID: id, Line: l.Number, EndLine: lineOf(end), Text: text})
			continue
		}
		id := declarationID.FindStringSubmatch(l.Raw)
		if id == nil || l.ItemLines == 0 {
			continue
		}
		text := l.Raw[len(id[0]):]
		text = text[len(openerLinks.FindString(text)):]
		parts = append(parts, Part{ID: id[1], Line: l.Number, EndLine: lineOf(l.ItemEnd), Text: paragraphValue(text, lines[i+1:])})
	}
	return parts
}

// edges lists the links that a record declares, in the order of its lines. One
// that fails its check still says what it cites.
func (d *Document) edges(kind string) []Edge {
	if d.State == markdown.Absent || d.State == markdown.Unrecognized {
		return nil
	}
	var out []Edge
	add := func(from, relation string, line int, targets ...string) {
		for _, id := range targets {
			out = append(out, Edge{Relation: relation, ID: id, Path: d.Path, Line: line, from: from})
		}
	}
	for _, c := range d.Choices {
		for _, l := range c.Links {
			add(c.ID, l.Relation, l.Line, l.ID)
		}
	}
	for _, rec := range d.Recommendations {
		add(rec.ID, "Rests on", rec.Line, rec.Sources...)
	}
	for _, item := range slices.Concat(d.Items, d.Final) {
		add(item.ID, "Addresses", item.Line, item.Impacts...)
		add(item.ID, "Validates", item.Line, item.Criteria...)
	}
	d.scopeEdges(add)
	parts := d.parts(kind)
	for _, l := range d.citations {
		// The narrowest declaration around the line owns the citation.
		owner := ""
		for _, p := range parts {
			if p.Line <= l.Line && l.Line <= p.EndLine {
				owner = p.ID
			}
		}
		add(owner, cites, l.Line, l.ID)
	}
	slices.SortStableFunc(out, func(a, b Edge) int { return a.Line - b.Line })
	return out
}

func (d *Document) scopeEdges(add func(from, relation string, line int, targets ...string)) {
	for _, c := range d.Declarations {
		add(c.ID, "Covers", c.Line, c.Requirements...)
	}
	for id, links := range d.ScopeLinks {
		for _, l := range links {
			if l.Relation == supports {
				add(id, supports, l.Line, l.ID)
			}
		}
	}
	for _, i := range d.Impacts {
		add(i.ID, "Comes from", i.Line, i.Sources...)
	}
	for _, s := range d.Scope {
		for _, response := range s.Responses {
			add(s.ID, response.Kind, response.Line, response.Targets...)
		}
	}
}
